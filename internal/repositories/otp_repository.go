package repositories

import (
	"server/internal/models"

	"gorm.io/gorm"
)

type OtpRepository interface {
	Create(otp *models.OTP) error
	GetByUserAndPurpose(userID uint, purpose string) (*models.OTP, error)
	Delete(otp *models.OTP) error
}

type otpRepository struct {
	db *gorm.DB
}

func NewOtpRepository(db *gorm.DB) OtpRepository {
	return &otpRepository{db: db}
}

func (r *otpRepository) Create(otp *models.OTP) error {
	return r.db.Create(otp).Error
}

func (r *otpRepository) GetByUserAndPurpose(userID uint, purpose string) (*models.OTP, error) {
	var otp models.OTP
	err := r.db.Where("user_id = ? AND purpose = ?", userID, purpose).First(&otp).Error
	if err != nil {
		return nil, err
	}
	return &otp, nil
}

func (r *otpRepository) Delete(otp *models.OTP) error {
	return r.db.Delete(otp).Error
}
