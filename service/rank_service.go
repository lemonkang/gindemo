package service

import (
	"demo2/db"
	"demo2/domain"
	"demo2/dto"
	"demo2/repository"
	"errors"
	"fmt"
	"strconv"

	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
)

const RankKey = "student_rank"

var ErrRankMemberNotFound = errors.New("rank member not found")

// 获取排行榜（带降级）
func GetTop10() ([]string, error) {
	res, err := db.ZRevRangeWithScores(RankKey, 0, 9)
	if err == nil && len(res) > 0 {
		var result []string
		for _, v := range res {
			result = append(result, fmt.Sprint(v.Member)+":"+strconv.FormatFloat(v.Score, 'f', 2, 64))
		}
		return result, nil
	}

	// Redis失败，降级MySQL
	students, err := repository.GetTop10FromDB()
	if err != nil {
		return nil, err
	}

	var result []string
	for _, s := range students {
		result = append(result, s.ID+":"+strconv.FormatFloat(s.Score, 'f', 2, 64))
	}
	return result, nil
}

// 更新分数（双写 + 重试）
func UpdateScore(id int64, score float64) error {
	// 1. 写 MySQL
	err := repository.UpdateScore(id, score)
	if err != nil {
		return err
	}

	// 2. 写 Redis（重试）
	member := strconv.FormatInt(id, 10)
	for i := 0; i < 3; i++ {
		err = db.ZAdd(RankKey, score, member)
		if err == nil {
			break
		}
	}
	if err != nil {
		return fmt.Errorf("update redis rank failed after retries: %w", err)
	}
	return nil
}

func CreateStudent(req dto.CreateStudentRequest) (*dto.CreateStudentResponse, error) {
	student := &domain.Student{
		ID:    uuid.New().String(),
		Name:  req.Name,
		Score: req.Score,
	}

	if err := repository.CreateStudent(student); err != nil {
		return nil, err
	}

	member := student.ID
	var err error
	for i := 0; i < 3; i++ {
		err = db.ZAdd(RankKey, req.Score, member)
		if err == nil {
			break
		}
	}
	if err != nil {
		return nil, fmt.Errorf("create student succeeded but sync redis rank failed: %w", err)
	}

	return &dto.CreateStudentResponse{
		ID:    student.ID,
		Name:  student.Name,
		Score: student.Score,
	}, nil
}

// GetRank 获取成员当前排名（从1开始）
func GetRank(member string) (int64, error) {
	rank, err := db.ZRevRank(RankKey, member)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return 0, ErrRankMemberNotFound
		}
		return 0, err
	}

	return rank + 1, nil
}

// 重建缓存
func RebuildCache() error {
	students, err := repository.GetAllStudents()
	if err != nil {
		return err
	}

	if err := db.Del(RankKey); err != nil {
		return err
	}

	for _, s := range students {
		redisKey := s.ID + ":" + s.Name
		if err := db.ZAdd(RankKey, s.Score, redisKey); err != nil {
			return err
		}
	}
	return nil
}
