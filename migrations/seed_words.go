package migrations

import (
	"github.com/tonbari/english-app-backend/internal/models"
	"gorm.io/gorm"
)

func SeedWords(db *gorm.DB) error {
	words := []models.Word{
		{
			English:     "hello",
			Translation: "привет",
			Category:    "greetings",
			Example:     "Hello, how are you?",
		},
		{
			English:     "world",
			Translation: "мир",
			Category:    "general",
			Example:     "Hello world!",
		},
	}

	for _, word := range words {
		if err := db.Create(&word).Error; err != nil {
			return err
		}
	}

	return nil
}
