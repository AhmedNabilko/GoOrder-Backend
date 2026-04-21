package usermodels

import (
	"time"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/models"
)

type UserFCMToken struct {
	models.BaseModel

	UserID       uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	User         User       `gorm:"foreignKey:UserID;references:ID" json:"-"`
	Token        string     `gorm:"type:text;not null" json:"token"`
	Platform     string     `gorm:"type:varchar(20)" json:"platform,omitempty"`
	DeviceName   string     `gorm:"type:varchar(100)" json:"device_name,omitempty"`
	LastActiveAt *time.Time `json:"last_active_at,omitempty"`
}

func (UserFCMToken) TableName() string {
	return "user_fcm_tokens"
}
