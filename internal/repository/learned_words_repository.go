package repository

import (
	"time"

	"github.com/tonbari/english-app-backend/internal/models"
	"gorm.io/gorm"
)

type LearnedWordsRepository struct {
	db *gorm.DB
}

func NewLearnedWordsRepository(db *gorm.DB) *LearnedWordsRepository {
	return &LearnedWordsRepository{db: db}
}

func (l *LearnedWordsRepository) CreateOrUpdate(learnedWord *models.LearnedWord) error {
	return l.db.Save(learnedWord).Error
}

func (l *LearnedWordsRepository) FindByUserAndWord(userId uint, wordId uint) (*models.LearnedWord, error) {
	var learnedWord models.LearnedWord
	err := l.db.Where("id = ? AND user_id = ?", wordId, userId).First(&learnedWord).Error
	return &learnedWord, err
}

func (l *LearnedWordsRepository) GetLearnedWordsCount(userId uint) (int64, error) {
	var count int64
	err := l.db.Model(&models.LearnedWord{}).Where("user_id = ?", userId).Count(&count).Error
	return count, err
}

func (l *LearnedWordsRepository) GetDueWordsCount(userID uint) (int64, error) {
	var count int64
	err := l.db.Model(&models.LearnedWord{}).
		Where("user_id = ? AND next_review_date <= ?", userID, time.Now()).
		Count(&count).Error
	return count, err
}
