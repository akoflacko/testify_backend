package services

import (
	"errors"
	"server/internal/models"
	"server/internal/repositories"
	"server/internal/utils"
)

type UsersService struct {
	userRepo repositories.UsersRepository
}

func NewUserService(userRepo repositories.UsersRepository) *UsersService {
	return &UsersService{userRepo: userRepo}
}

func (s *UsersService) Register(phone, password string) (*models.User, error) {
	hash, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Phone:        phone,
		PasswordHash: hash,
	}

	err = s.userRepo.Create(user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UsersService) Authenticate(phone, password string) (*models.User, error) {
	user, err := s.userRepo.GetByPhone(phone)
	if err != nil {
		return nil, err
	}

	if !utils.CheckPasswordHash(password, user.PasswordHash) {
		return nil, errors.New("invalid credentials")
	}

	return user, nil
}
