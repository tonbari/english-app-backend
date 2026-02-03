package service

import (
	"log"
	"time"

	"github.com/tonbari/english-app-backend/internal/models"
	"github.com/tonbari/english-app-backend/internal/repository"
)

type QuestService struct {
	UserQuestRepository *repository.UserQuestRepository
	QuestRepository     *repository.QuestRepository
	ProgressRepository  *repository.ProgressRepository
}

func NewQuestService(
	UserQuestRepository *repository.UserQuestRepository,
	questRepository *repository.QuestRepository,
	progressRepository *repository.ProgressRepository) *QuestService {
	return &QuestService{
		UserQuestRepository: UserQuestRepository,
		QuestRepository:     questRepository,
		ProgressRepository:  progressRepository,
	}
}

func (s *QuestService) GenerateDailyQuests(userID uint) error {
	dailyQuests, err := s.QuestRepository.FindDailyQuest()
	if err != nil {
		return err
	}

	for _, quest := range dailyQuests {
		existing, err := s.UserQuestRepository.FindByUserAndQuest(userID, quest.ID)
		if err == nil && existing != nil {
			continue
		}

		userQuest := &models.UserQuest{
			UserID:          userID,
			QuestID:         quest.ID,
			CurrentProgress: 0,
			IsCompleted:     false,
			ClaimedReward:   false,
			CompletedAt:     time.Now(),
		}

		if err := s.UserQuestRepository.Create(userQuest); err != nil {
			log.Printf("Failed to create user quest: %v", err)
		}
	}
	return nil
}

func (s *QuestService) UpdateQuestProgress(userID uint, progressDelta int) error {
	userQuests, err := s.UserQuestRepository.FindByUserID(userID)
	if err != nil {
		return err
	}

	for _, userQuest := range userQuests {
		if userQuest.IsCompleted || userQuest.ClaimedReward {
			continue
		}

		userQuest.CurrentProgress += progressDelta

		if userQuest.CurrentProgress >= userQuest.Quest.TargetValue {
			userQuest.IsCompleted = true
			userQuest.CompletedAt = time.Now()
		}

		if err := s.UserQuestRepository.Update(&userQuest); err != nil {
			log.Printf("Failed to update quest: %v", err)
			continue
		}
	}

	return nil
}

func (s *QuestService) GetUserQuests(userID uint) ([]models.UserQuest, error) {
	return s.UserQuestRepository.FindByUserID(userID)
}

func (s *QuestService) ClaimQuestReward(userID, questID uint) error {
	userQuest, err := s.UserQuestRepository.FindByUserAndQuest(userID, questID)
	if err != nil {
		return err
	}

	if !userQuest.IsCompleted || userQuest.ClaimedReward {
		return nil
	}

	progress, err := s.ProgressRepository.GetUserProgress(userID)
	if err != nil {
		return err
	}

	progress.Coins += userQuest.Quest.RewardCoins
	// TODO: Добавить опыт

	if err := s.ProgressRepository.UpdateProgress(progress); err != nil {
		return err
	}

	userQuest.ClaimedReward = true
	return s.UserQuestRepository.Update(userQuest)
}
