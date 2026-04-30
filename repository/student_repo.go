package repository

import (
	"demo2/db"
	"demo2/domain"
	"demo2/model"
)

func CreateStudent(student *domain.Student) error {
	data := &model.Student{
		ID:    student.ID,
		Name:  student.Name,
		Score: student.Score,
	}

	if err := db.DB.Create(data).Error; err != nil {
		return err
	}

	return nil
}

func GetTop10FromDB() ([]model.Student, error) {
	var students []model.Student
	err := db.DB.Order("score desc").Limit(10).Find(&students).Error
	return students, err
}

func GetAllStudents() ([]model.Student, error) {
	var students []model.Student
	err := db.DB.Find(&students).Error
	return students, err
}

func UpdateScore(id int64, score float64) error {
	return db.DB.Model(&model.Student{}).Where("id = ?", id).Update("score", score).Error
}
