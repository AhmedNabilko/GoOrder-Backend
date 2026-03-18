package usermodels

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// UserSession represents an active login session for a user.
// Each login (web, mobile, OAuth) creates a separate session allowing
// simultaneous multi-device usage.
type UserSession struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID           uuid.UUID `gorm:"type:uuid;not null;index"`
	RefreshTokenHash string    `gorm:"type:varchar(64);not null;uniqueIndex"`
	IPAddress        string    `gorm:"type:varchar(45)"`
	UserAgent        string    `gorm:"type:text"`
	ClientType       string    `gorm:"type:varchar(20)"` // "web", "mobile", "unknown"
	ExpiresAt        time.Time `gorm:"not null;index"`
	LastUsedAt       time.Time `gorm:"not null"`
	CreatedAt        time.Time
}

// TableName specifies the table name for the UserSession model
func (UserSession) TableName() string {
	return "user_sessions"
}

// BeforeCreate generates a UUID before creating the record
func (s *UserSession) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}
