package models

type Quest struct {
	BaseModel   `gorm:"embedded"`
	Title       string `gorm:"notnull" json:"title"`
	Description string `json:"description"`
	Type        string `gorm:"notnull" json:"type"`
	TargetValue int    `gorm:"notnull" json:"target_value"`
	RewardCoins int    `gorm:"default:0" json:"reward_coins"`
	RewardXP    int    `gorm:"default:0" json:"reward_xp"`
	IsActive    bool   `gorm:"default:true" json:"is_active"`
}
