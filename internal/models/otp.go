package models

import (
	"time"

	"gorm.io/gorm"
)

type OTP struct {
	gorm.Model
	ID        uint      `json:"id" gorm:"primaryKey"`
	UserID    uint      `json:"user_id" gorm:"not null"`
	Code      string    `json:"code" gorm:"not null"`
	Purpose   string    `json:"purpose" gorm:"not null default:'signup'"`
	ExpiresAt time.Time `json:"expires_at" gorm:"not null"`
}
