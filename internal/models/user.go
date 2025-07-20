package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	ID           uint       `json:"id" gorm:"primaryKey"`
	Username     string     `json:"username" gorm:"unique;not null"`
	Phone        string     `json:"phone" gorm:"unique;not null"`
	PasswordHash string     `json:"password_hash" gorm:"not null"`
	ConfirmedAt  *time.Time `json:"confirmed_at" gorm:"default:null"`
}
