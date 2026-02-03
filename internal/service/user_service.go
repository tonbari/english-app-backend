package service

import (
	"errors"

	"github.com/tonbari/english-app-backend/internal/models"
	"github.com/tonbari/english-app-backend/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	userRepository     *repository.UserRepository
	progressRepository *repository.ProgressRepository
}

func NewUserService(userRepository *repository.UserRepository, progressRepository *repository.ProgressRepository) *UserService {
	return &UserService{
		userRepository:     userRepository,
		progressRepository: progressRepository,
	}
}

func (s *UserService) Register(user *models.User) error {
	existUser, _ := s.userRepository.FindByEmail(user.Email)

	if existUser != nil {
		return errors.New("user already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.Password = string(hashedPassword)

	if err := s.userRepository.Create(user); err != nil {
		return err
	}

	return s.progressRepository.CreateInitialProgress(user.ID)
}

func (s *UserService) Login(email, password string) (*models.User, error) {
	user, err := s.userRepository.FindByEmail(email)

	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	return user, nil
}

func (s *UserService) GetUserProfile(userID uint) (*models.User, *models.UserProgress, error) {
	user, err := s.userRepository.FindByID(userID)
	if err != nil {
		return nil, nil, err
	}

	progress, err := s.progressRepository.GetUserProgress(user.ID)
	if err != nil {
		return user, nil, err
	}

	return user, progress, nil
}
