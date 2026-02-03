package repository

import (
	"github.com/tonbari/english-app-backend/internal/models"
	"gorm.io/gorm"
)

type AchievementRepository struct {
	db *gorm.DB
}

func NewAchievementRepository(db *gorm.DB) *AchievementRepository {
	return &AchievementRepository{db: db}
}

func (ar *AchievementRepository) FindAll() ([]models.Achievement, error) {
	var achievements []models.Achievement
	err := ar.db.Find(&achievements).Error
	return achievements, err
}

func (ar *AchievementRepository) FindByID(id uint) (*models.Achievement, error) {
	var achievement models.Achievement
	err := ar.db.Where("id = ?", id).First(&achievement).Error
	return &achievement, err
}

func (ar *AchievementRepository) FindByConditionType(conditionType string) ([]models.Achievement, error) {
	var achievements []models.Achievement
	err := ar.db.Where("condition_type = ?", conditionType).Find(&achievements).Error
	return achievements, err
}
