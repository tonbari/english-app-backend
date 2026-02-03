package models

type Achievement struct {
	BaseModel      `gorm:"embedded"`
	Name           string `gorm:"not null" json:"name"`
	Description    string `json:"description"`
	Icon           string `json:"icon"`
	Type           string `gorm:"not null" json:"type"`
	ConditionType  string `gorm:"not null" json:"condition_type"`
	ConditionValue int    `gorm:"not null" json:"condition_value"`
	RewardCoins    int    `gorm:"default:0" json:"reward_coins"`
	RewardXP       int    `gorm:"default:0" json:"reward_xp"`
}
