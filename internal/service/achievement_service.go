package service

import (
	"log"
	"time"

	"github.com/tonbari/english-app-backend/internal/models"
	"github.com/tonbari/english-app-backend/internal/repository"
)

type AchievementService struct {
	AchievementRepository     *repository.AchievementRepository
	UserAchievementRepository *repository.UserAchievementRepository
	UserRepository            *repository.UserRepository
	ProgressRepository        *repository.ProgressRepository
}

func NewAchievementService(
	AchievementRepository *repository.AchievementRepository,
	UserAchievementRepository *repository.UserAchievementRepository,
	UserRepository *repository.UserRepository,
	ProgressRepository *repository.ProgressRepository,
) *AchievementService {
	return &AchievementService{
		AchievementRepository:     AchievementRepository,
		UserAchievementRepository: UserAchievementRepository,
		UserRepository:            UserRepository,
		ProgressRepository:        ProgressRepository,
	}
}

func (s *AchievementService) CheckAndUnlockAchievements(userID uint, activityType string, value int) error {
	achievements, err := s.AchievementRepository.FindByConditionType(activityType)
	if err != nil {
		return err
	}

	for _, achievement := range achievements {
		if value >= achievement.ConditionValue {
			existing, err := s.UserAchievementRepository.FindByUserAndAchievement(userID, achievement.ID)

			if err == nil && existing != nil {
				continue
			}

			userAchievement := &models.UserAchievement{
				UserID:        userID,
				AchievementID: achievement.ID,
				UnlockedAt:    time.Now(),
				ClaimedReward: false,
			}

			if err := s.UserAchievementRepository.Create(userAchievement); err != nil {
				log.Printf("Failed to unlock achievement: %v", err)
				continue
			}

			log.Printf("Achievement unlocked %s", achievement.Name)
		}
	}
	return nil
}

func (s *AchievementService) GetUserAchievements(userID uint) ([]models.UserAchievement, error) {
	return s.UserAchievementRepository.FindByUserID(userID)
}

func (s *AchievementService) ClaimAchievementReward(userID, achievementID uint) error {
	userAchievement, err := s.UserAchievementRepository.FindByUserAndAchievement(userID, achievementID)
	if err != nil {
		return err
	}

	if userAchievement.ClaimedReward {
		return nil
	}

	achievement, err := s.AchievementRepository.FindByID(achievementID)
	if err != nil {
		return err
	}

	progress, err := s.ProgressRepository.GetUserProgress(userID)
	if err != nil {
		return err
	}

	progress.Coins += achievement.RewardCoins
	//todo добавить опыт для поднятия уровня пользователя

	if err := s.ProgressRepository.UpdateProgress(progress); err != nil {
		return err
	}

	userAchievement.ClaimedReward = true
	return s.UserAchievementRepository.Update(userAchievement)
}
