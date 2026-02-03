package database

import (
	"fmt"
	"log"

	"github.com/tonbari/english-app-backend/internal/config"
	"github.com/tonbari/english-app-backend/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type DB struct {
	*gorm.DB
}

func NewDB(config config.Config) (*DB, error) {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		config.DBHost, config.DBUser, config.DBPassword, config.DBName, config.DBPort,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})

	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Println("Successfully connected to database")
	return &DB{db}, nil
}

func (db *DB) Migrations() error {
	migrations := []interface{}{
		&models.User{},
		&models.Achievement{},
		&models.UserProgress{},
		&models.Quest{},
		&models.LearnedWord{},
		&models.QuizResult{},
		&models.RewardHistory{},
		&models.StudySession{},
		&models.UserQuest{},
		&models.Word{},
	}

	if err := db.DB.AutoMigrate(migrations...); err != nil {
		return fmt.Errorf("migration failed: %w", err)
	}

	if err := SeedInitialData(db.DB); err != nil {
		return fmt.Errorf("seeding failed: %w", err)
	}

	return nil
}

func (db *DB) Close() error {
	sqlDB, err := db.DB.DB()
	if err != nil {
		return err
	}

	return sqlDB.Close()
}
