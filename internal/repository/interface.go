package repository

import "github.com/tonbari/english-app-backend/internal/models"

type UserRepositoryInterface interface {
	Create(user *models.User) error
	FindByID(id uint) (*models.User, error)
	FindByUsername(username string) (*models.User, error)
}
