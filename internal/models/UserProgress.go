package models

type UserProgress struct {
	BaseModel         `gorm:"embedded"`
	UserID            uint    `gorm:"uniqueIndex, not null" json:"user_id"`
	TotalWordsLearned int     `gorm:"default:0" json:"total_words_learned"`
	TotalQuizzesTaken int     `gorm:"default:0" json:"total_quizzes_taken"`
	AverageScore      int     `gorm:"default:0" json:"average_score"`
	BestScore         float32 `gorm:"default:0" json:"best_score"`
	Coins             int     `gorm:"default:0" json:"coins"`

	//User User `gorm:"foreignKey:UserID" json:"user"`
}
