package database

import (
	"log"

	"github.com/tonbari/english-app-backend/internal/models"
	"gorm.io/gorm"
)

func SeedInitialData(db *gorm.DB) error {
	log.Println("Seeding initial data...")

	var wordCount int64
	db.Model(&models.Word{}).Count(&wordCount)

	if wordCount == 0 {
		if err := seedWords(db); err != nil {
			return err
		}
	}

	var achievementCount int64
	db.Model(&models.Achievement{}).Count(&achievementCount)

	if achievementCount == 0 {
		if err := seedAchievements(db); err != nil {
			return err
		}
	}

	log.Println("✅ Initial data seeded successfully")
	return nil
}

func seedWords(db *gorm.DB) error {
	words := []models.Word{
		{
			English:     "hello",
			Translation: "привет",
			Example:     "Hello, how are you?",
		},
		{
			English:     "world",
			Translation: "мир",
			Example:     "Hello world!",
		},
		{
			English:     "apple",
			Translation: "яблоко",
			Example:     "I eat an apple every day.",
		},
		{
			English:     "book",
			Translation: "книга",
			Example:     "I'm reading an interesting book.",
		},
		{
			English:     "computer",
			Translation: "компьютер",
			Example:     "I work on my computer.",
		},
		{
			English:     "beautiful",
			Translation: "красивый",
			Example:     "She has a beautiful voice.",
		},
		{
			English:     "opportunity",
			Translation: "возможность",
			Example:     "This is a great opportunity for you.",
		},
		{
			English:     "environment",
			Translation: "окружающая среда",
			Example:     "We must protect our environment.",
		},
	}

	for i := range words {
		if err := db.Create(&words[i]).Error; err != nil {
			return err
		}
	}

	log.Printf("✅ Seeded %d words", len(words))
	return nil
}

func seedAchievements(db *gorm.DB) error {
	achievements := []models.Achievement{
		{
			Name:           "First Steps",
			Description:    "Learn your first 10 words",
			ConditionType:  "words_learned",
			ConditionValue: 10,
			RewardCoins:    50,
			RewardXP:       100,
		},
		{
			Name:           "Consistent Learner",
			Description:    "Maintain a 7-day streak",
			ConditionType:  "streak",
			ConditionValue: 7,
			RewardCoins:    100,
			RewardXP:       200,
		},
		{
			Name:           "Quiz Master",
			Description:    "Complete 20 quizzes",
			ConditionType:  "quizzes_completed",
			ConditionValue: 20,
			RewardCoins:    150,
			RewardXP:       300,
		},
		{
			Name:           "Word Collector",
			Description:    "Learn 100 words",
			ConditionType:  "words_learned",
			ConditionValue: 100,
			RewardCoins:    500,
			RewardXP:       1000,
		},
	}

	for i := range achievements {
		if err := db.Create(&achievements[i]).Error; err != nil {
			return err
		}
	}

	log.Printf("Seeded %d achievements", len(achievements))
	return nil
}
