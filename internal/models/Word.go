package models

type Word struct {
	BaseModel   `gorm:"embedded"`
	English     string `gorm:"not null" json:"english"`
	Translation string `gorm:"not null" json:"translation"`
	Category    string `gorm:"index" json:"category"`
	Example     string `json:"example"`
	ImageURL    string `json:"image_url"`
}
