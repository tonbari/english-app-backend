package models

import "time"

type LearnedWord struct {
	BaseModel       `gorm:"embedded"`
	UserID          uint      `gorm:"primaryKey" json:"user_id"`
	WordID          uint      `gorm:"primaryKey" json:"word_id"`
	Repetition      int       `gorm:"default:0" json:"repetition"`
	TimesReviewed   int       `gorm:"default:0" json:"times_reviewed"`
	CorrectAnswers  int       `gorm:"default:0" json:"correct_answers"`
	MasteryLevel    float64   `gorm:"default:0" json:"mastery_level"`
	NextReviewDate  time.Time `json:"next_review_date"`
	FirstLearnedAt  time.Time `json:"first_learned_at"`
	LastReviewDate  time.Time `json:"last_review_date"`
	CurrentInterval int       `gorm:"default:0" json:"current_interval"`

	//фактор легкости от 1.3 до 2.5
	EFactor float64 `gorm:"default:2.5" json:"e_factor"`
	Word    *Word   `gorm:"foreignKey:WordID" json:"word"`
}
