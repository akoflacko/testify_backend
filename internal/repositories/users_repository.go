package repositories

import (
	"errors"
	"server/internal/models"
	"time"

	"gorm.io/gorm"
)

type UsersRepository interface {
	GetByPhone(phone string) (*models.User, error)
	GetByUsername(username string) (*models.User, error)
	GetByPhoneOrUsername(phone, username string) (*models.User, error)
	GetByID(id uint) (*models.User, error)
	Create(user *models.User) error
	Upsert(user *models.User) error
	Confirm(user *models.User) error
	CheckSignUpAvailability(username, phone string) (bool, error)
	UpdatePassword(user *models.User, newPassword string) error
}

type usersRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UsersRepository {
	return &usersRepository{db: db}
}

func (r *usersRepository) GetByPhone(phone string) (*models.User, error) {
	var user models.User
	err := r.db.Where("phone = ?", phone).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *usersRepository) GetByUsername(username string) (*models.User, error) {
	var user models.User
	err := r.db.Where("username = ?", username).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *usersRepository) Create(user *models.User) error {
	return r.db.Create(user).Error
}

func (r *usersRepository) Confirm(user *models.User) error {
	if user.ConfirmedAt != nil {
		return errors.New("user already confirmed")
	}

	now := time.Now()
	user.ConfirmedAt = &now

	return r.db.Model(user).Update("confirmed_at", user.ConfirmedAt).Error
}

func (r *usersRepository) CheckSignUpAvailability(username, phone string) (bool, error) {
	var count int64
	err := r.db.Model(&models.User{}).Where("username = ? OR phone = ?", username, phone).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count == 0, nil
}

func (r *usersRepository) GetByPhoneOrUsername(phone, username string) (*models.User, error) {
	var user models.User
	err := r.db.Where("phone = ? OR username = ?", phone, username).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *usersRepository) Upsert(user *models.User) error {
	// Check if user exists by phone or username
	existingUser, err := r.GetByPhoneOrUsername(user.Phone, user.Username)
	if err != nil {
		return err
	}

	if existingUser != nil {
		// Update existing user
		user.ID = existingUser.ID
		return r.db.Save(user).Error
	}

	// Create new user
	return r.Create(user)
}

func (r *usersRepository) GetByID(id uint) (*models.User, error) {
	var user models.User
	err := r.db.First(&user, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *usersRepository) UpdatePassword(user *models.User, newPassword string) error {
	// Update the password hash
	user.PasswordHash = newPassword

	// Save the updated user
	return r.db.Model(user).Update("password_hash", user.PasswordHash).Error
}
