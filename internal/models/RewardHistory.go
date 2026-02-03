package models

type RewardHistory struct {
	BaseModel `gorm:"embedded"`
	UserID    uint   `gorm:"index" json:"user_id"`
	Type      string `gorm:"not null" json:"type"`
	Amount    int    `gorm:"not null" json:"amount"`
	Reason    string `json:"reason"`
}
