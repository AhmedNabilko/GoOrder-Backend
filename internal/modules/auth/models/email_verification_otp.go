package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/models"
)

type UserOTP struct {
	models.BaseModel

	UserID    uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	Purpose   string    `gorm:"not null;size:50;index" json:"purpose"`
	Code      string    `gorm:"not null;size:10" json:"code"`
	Used      bool      `gorm:"not null;default:false" json:"used"`
	ExpiresAt time.Time `gorm:"not null" json:"expires_at"`
}

func (UserOTP) TableName() string {
	return "user_otps"
}
