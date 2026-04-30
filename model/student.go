package model

type Student struct {
	ID    string  `gorm:"primaryKey"`
	Name  string  `gorm:"size:32;not null;comment:学生姓名"` // 姓名
	Score float64 `gorm:"default:0;comment:分数"`          // 分数
}
