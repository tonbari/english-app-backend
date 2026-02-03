package models

import "time"

type StudySession struct {
	BaseModel    `gorm:"embedded"`
	UserID       uint      `gorm:"primaryKey" json:"user_id"`
	StartedAt    time.Time `json:"started_at"`
	EndedAt      time.Time `json:"ended_at"`
	ActivityType string    `json:"activity_type"`
	WordsCowered int       `gorm:"default:0" json:"words_cowered"`
}
