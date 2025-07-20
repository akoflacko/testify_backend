package repositories

import (
	"errors"
	"server/internal/models"

	"gorm.io/gorm"
)

type ResetPasswordTokenRepository interface {
	Create(token *models.ResetPasswordToken) error
	GetByUserID(userID uint) (*models.ResetPasswordToken, error)
	GetByToken(token string) (*models.ResetPasswordToken, error)
	Delete(token *models.ResetPasswordToken) error
}

type resetPasswordTokenRepository struct {
	db *gorm.DB
}

func NewResetPasswordTokenRepository(db *gorm.DB) ResetPasswordTokenRepository {
	return &resetPasswordTokenRepository{db: db}
}

func (r *resetPasswordTokenRepository) Create(token *models.ResetPasswordToken) error {
	return r.db.Create(token).Error
}

func (r *resetPasswordTokenRepository) GetByUserID(userID uint) (*models.ResetPasswordToken, error) {
	var resetToken models.ResetPasswordToken
	err := r.db.Where("user_id = ?", userID).First(&resetToken).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &resetToken, nil
}

func (r *resetPasswordTokenRepository) GetByToken(token string) (*models.ResetPasswordToken, error) {
	var resetToken models.ResetPasswordToken
	err := r.db.Where("token = ?", token).First(&resetToken).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &resetToken, nil
}

func (r *resetPasswordTokenRepository) Delete(token *models.ResetPasswordToken) error {
	return r.db.Delete(token).Error
}
