package models

import "time"

type QuizResult struct {
	BaseModel      `gorm:"embedded"`
	UserID         uint      `gorm:"not null;index" json:"user_id"`
	QuizType       string    `gorm:"not null" json:"quiz_type"`
	Score          float64   `gorm:"not null" json:"score"`
	TotalQuestions int       `gorm:"not null" json:"total_questions"`
	CorrectAnswers int       `gorm:"not null" json:"correct_answers"`
	CompletedAt    time.Time `json:"completed_at"`
}
