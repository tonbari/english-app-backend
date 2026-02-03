package repository

import (
	"time"

	"github.com/tonbari/english-app-backend/internal/models"
	"gorm.io/gorm"
)

type UserQuestRepository struct {
	db *gorm.DB
}

func NewUserQuestRepository(db *gorm.DB) *UserQuestRepository {
	return &UserQuestRepository{db: db}
}

func (qr *UserQuestRepository) Create(userQuest *models.UserQuest) error {
	return qr.db.Create(userQuest).Error
}

func (qr *UserQuestRepository) Update(userQuest *models.UserQuest) error {
	return qr.db.Save(userQuest).Error
}

func (qr *UserQuestRepository) FindByUserID(userID uint) ([]models.UserQuest, error) {
	var userQuests []models.UserQuest
	err := qr.db.Preload("Quests").Where("user_id = ?", userID).Find(&userQuests).Error
	return userQuests, err
}

func (qr *UserQuestRepository) FindByUserAndQuest(userID, questID uint) (*models.UserQuest, error) {
	var userQuest models.UserQuest
	err := qr.db.Preload("Quests").Where("user_id = ? AND quest_id = ?", userID, questID).First(&userQuest).Error
	return &userQuest, err
}

func (qr *UserQuestRepository) GetTodayCompletedCount(userID uint) (int64, error) {
	var count int64
	today := time.Now().Truncate(24 * time.Hour)
	err := qr.db.Model(&models.UserQuest{}).
		Where("user_id = ? AND is_completed = ? AND completed_at >= ?", userID, true, today).
		Count(&count).Error
	return count, err
}
