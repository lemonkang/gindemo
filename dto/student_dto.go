package dto

type CreateStudentRequest struct {
	Name  string  `json:"name" binding:"required"`
	Score float64 `json:"score"`
}

type CreateStudentResponse struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Score float64 `json:"score"`
}
