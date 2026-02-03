package repository

import (
	"github.com/tonbari/english-app-backend/internal/models"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (u *UserRepository) Create(user *models.User) error {
	return u.db.Create(user).Error
}

func (u *UserRepository) FindByID(id uint) (*models.User, error) {
	var user models.User
	
	err := u.db.Where("id = ?", id).First(&user).Error

	return &user, err
}

func (u *UserRepository) FindByEmail(email string) (*models.User, error) {
	var user models.User
	if err := u.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}
