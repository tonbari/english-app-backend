package repository

import (
	"github.com/tonbari/english-app-backend/internal/models"
	"gorm.io/gorm"
)

type QuestRepository struct {
	db *gorm.DB
}

func NewQuestRepository(db *gorm.DB) *QuestRepository {
	return &QuestRepository{db: db}
}

func (q *QuestRepository) FindActive() ([]models.Quest, error) {
	var quests []models.Quest
	err := q.db.Where("is_active = ?", true).Find(&quests).Error
	return quests, err
}

func (q *QuestRepository) FindByID(id uint) (*models.Quest, error) {
	var quest models.Quest
	err := q.db.Where("id = ?", id).First(&quest).Error
	return &quest, err
}

func (q *QuestRepository) FindDailyQuest() ([]models.Quest, error) {
	var quests []models.Quest
	err := q.db.Where("is_active = ? AND type = ?", true, "daily").Find(&quests).Error
	return quests, err
}
