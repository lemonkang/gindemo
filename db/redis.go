package db

import (
	"context"
	"demo2/config"
	"errors"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

var (
	Rdb *redis.Client
	Ctx = context.Background()
)

func InitRedis() error {
	Rdb = redis.NewClient(&redis.Options{
		Addr:     config.Config.Redis.Addr,     // Redis服务器地址
		Password: config.Config.Redis.Password, // no password set
		DB:       config.Config.Redis.DB,       // use default DB
	})
	_, err := Rdb.Ping(Ctx).Result()
	if err != nil {
		return fmt.Errorf("failed to connect to redis: %w", err)
	}
	return nil
}

func ensureClient() error {
	if Rdb == nil {
		return errors.New("redis client is not initialized")
	}
	return nil
}

func Set(key string, value interface{}, expiration time.Duration) error {
	if err := ensureClient(); err != nil {
		return err
	}
	return Rdb.Set(Ctx, key, value, expiration).Err()
}

// Get 获取键值
func Get(key string) (string, error) {
	if err := ensureClient(); err != nil {
		return "", err
	}
	return Rdb.Get(Ctx, key).Result()
}

// Del 删除键
func Del(key string) error {
	if err := ensureClient(); err != nil {
		return err
	}
	return Rdb.Del(Ctx, key).Err()
}

// Expire 设置键的过期时间
func Expire(key string, expiration time.Duration) error {
	if err := ensureClient(); err != nil {
		return err
	}
	return Rdb.Expire(Ctx, key, expiration).Err()
}

// Exists 判断键是否存在
func Exists(key string) (bool, error) {
	if err := ensureClient(); err != nil {
		return false, err
	}
	count, err := Rdb.Exists(Ctx, key).Result()
	return count > 0, err
}

// ZAdd 向有序集合写入成员及分数
func ZAdd(key string, score float64, member interface{}) error {
	if err := ensureClient(); err != nil {
		return err
	}
	return Rdb.ZAdd(Ctx, key, &redis.Z{Score: score, Member: member}).Err()
}

// ZRevRangeWithScores 按分数从高到低获取区间成员
func ZRevRangeWithScores(key string, start, stop int64) ([]redis.Z, error) {
	if err := ensureClient(); err != nil {
		return nil, err
	}
	return Rdb.ZRevRangeWithScores(Ctx, key, start, stop).Result()
}

// ZRem 从有序集合中删除成员
func ZRem(key string, members ...interface{}) error {
	if err := ensureClient(); err != nil {
		return err
	}
	return Rdb.ZRem(Ctx, key, members...).Err()
}

// ZRevRank 获取成员的倒序排名（分数越高排名越靠前）
func ZRevRank(key string, member string) (int64, error) {
	if err := ensureClient(); err != nil {
		return 0, err
	}
	return Rdb.ZRevRank(Ctx, key, member).Result()
}
