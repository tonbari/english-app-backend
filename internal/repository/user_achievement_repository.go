package repository

import (
	"github.com/tonbari/english-app-backend/internal/models"
	"gorm.io/gorm"
)

type UserAchievementRepository struct {
	db *gorm.DB
}

func NewUserAchievementRepository(db *gorm.DB) *UserAchievementRepository {
	return &UserAchievementRepository{db: db}
}

func (ur *UserAchievementRepository) Create(userAchievement *models.UserAchievement) error {
	return ur.db.Create(userAchievement).Error
}

func (ur *UserAchievementRepository) FindByUserID(userID uint) ([]models.UserAchievement, error) {
	var userAchievements []models.UserAchievement
	err := ur.db.Preload("Achievements").
		Where("user_id = ?", userID).
		Find(&userAchievements).Error
	return userAchievements, err
}

func (ur *UserAchievementRepository) FindByUserAndAchievement(userID, achievementID uint) (*models.UserAchievement, error) {
	var userAchievement models.UserAchievement
	err := ur.db.Preload("Achievements").
		Where("user_id = ? AND achievement_id = ?", userID, achievementID).
		First(&userAchievement).Error
	return &userAchievement, err
}

func (ur *UserAchievementRepository) Update(userAchievement *models.UserAchievement) error {
	return ur.db.Save(userAchievement).Error
}

func (ur *UserAchievementRepository) GetUnlockedCount(userID uint) (int64, error) {
	var count int64
	err := ur.db.Model(&models.UserAchievement{}).Where("user_id = ?", userID).Count(&count).Error
	return count, err
}
