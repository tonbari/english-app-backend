package repository

import (
	"time"

	"github.com/tonbari/english-app-backend/internal/models"
	"gorm.io/gorm"
)

type WordRepository struct {
	db *gorm.DB
}

func NewWordRepository(db *gorm.DB) *WordRepository {
	return &WordRepository{db: db}
}

func (r *WordRepository) FindByID(id uint) (*models.Word, error) {
	var word models.Word
	err := r.db.First(&word, id).Error
	return &word, err
}

func (r *WordRepository) FindNewWords(userID uint, limit int) ([]models.Word, error) {
	var words []models.Word
	err := r.db.Raw(`
        SELECT w.* FROM words w
        WHERE NOT EXISTS (
            SELECT 1 FROM learned_words lw 
            WHERE lw.word_id = w.id AND lw.user_id = ?
        )
        ORDER BY RANDOM()
        LIMIT ?
    `, userID, limit).Scan(&words).Error

	return words, err
}

func (r *WordRepository) FindWordsForReview(userID uint, limit int) ([]models.LearnedWord, error) {
	var learnedWords []models.LearnedWord

	err := r.db.Preload("Word").
		Where("user_id = ? AND next_review_date <= ?", userID, time.Now()).
		Limit(limit).
		Order("next_review_date ASC").
		Find(&learnedWords).Error

	return learnedWords, err
}

func (r *WordRepository) FindWordsByCategory(category string, limit int) ([]models.Word, error) {
	var words []models.Word
	err := r.db.Where("category = ?", category).Limit(limit).Find(&words).Error
	return words, err
}

func (r *WordRepository) Create(word *models.Word) error {
	return r.db.Create(word).Error
}

func (r *WordRepository) GetRandomWords(limit int) ([]models.Word, error) {
	var words []models.Word
	err := r.db.Order("random()").Limit(limit).Find(&words).Error
	return words, err
}
