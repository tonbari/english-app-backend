package repository

import (
	"github.com/tonbari/english-app-backend/internal/models"
	"gorm.io/gorm"
)

type ProgressRepository struct {
	db *gorm.DB
}

func NewProgressRepository(db *gorm.DB) *ProgressRepository {
	return &ProgressRepository{db: db}
}

func (p *ProgressRepository) GetUserProgress(id uint) (*models.UserProgress, error) {
	var progress models.UserProgress
	
	err := p.db.Where("user_id = ?", id).First(&progress).Error

	return &progress, err
}

func (p *ProgressRepository) UpdateProgress(progress *models.UserProgress) error {
	return p.db.Save(progress).Error
}

func (p *ProgressRepository) CreateInitialProgress(id uint) error {
	progress := &models.UserProgress{
		UserID:            id,
		TotalWordsLearned: 0,
		TotalQuizzesTaken: 0,
		AverageScore:      0,
		BestScore:         0,
		Coins:             0,
	}

	return p.db.Create(progress).Error
}
