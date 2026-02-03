package models

import "time"

type UserQuest struct {
	BaseModel       `gorm:"embedded"`
	UserID          uint      `gorm:"not null" json:"user_id"`
	QuestID         uint      `gorm:"not null" json:"quest_id"`
	CurrentProgress int       `gorm:"default:0" json:"current_progress"`
	IsCompleted     bool      `gorm:"default:false" json:"is_completed"`
	ClaimedReward   bool      `gorm:"default:false" json:"claimed_reward"`
	StartedAt       time.Time `json:"started_at"`
	CompletedAt     time.Time `json:"completed_at"`
	Quest           *Quest    `gorm:"foreignKey:QuestID" json:"quest"`
}
