package models

import "time"

type UserAchievement struct {
	BaseModel     `gorm:"embedded"`
	UserID        uint      `gorm:"not null;index" json:"user_id"`
	AchievementID uint      `gorm:"not null;index" json:"achievement_id"`
	UnlockedAt    time.Time `json:"unlocked_at"`
	ClaimedReward bool      `gorm:"default:false" json:"claimed_reward"`

	Achievement Achievement `gorm:"foreignKey:AchievementID" json:"achievement"`
}
