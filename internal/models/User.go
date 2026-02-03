package models

type User struct {
	BaseModel    `gorm:"embedded"`
	Username     string            `gorm:"uniqueIndex, not null" json:"username"`
	Email        string            `gorm:"uniqueIndex;not null" json:"email"`
	Password     string            `gorm:"not null" json:"password"`
	Progress     UserProgress      `gorm:"foreignKey:UserID" json:"progress"`
	LearnedWords []LearnedWord     `gorm:"foreignKey:UserID" json:"learned_words"`
	QuizResults  []QuizResult      `gorm:"foreignKey:UserID" json:"quiz_results"`
	Achievements []UserAchievement `gorm:"foreignKey:UserID" json:"achievements"`
}
