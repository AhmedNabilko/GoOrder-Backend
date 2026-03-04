package models

import (
	"time"

	"github.com/google/uuid"
)

// OAuthProvider stores a linked OAuth provider account for a user.
// Soft deletes are intentionally omitted — rows are hard-deleted when a user
// unlinks a provider, keeping the table clean and the unique constraint reliable.
type OAuthProvider struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID         uuid.UUID  `gorm:"type:uuid;not null;index"                        json:"user_id"`
	Provider       string     `gorm:"type:varchar(50);not null;uniqueIndex:idx_provider_user" json:"provider"`
	ProviderUserID string     `gorm:"type:varchar(255);not null;uniqueIndex:idx_provider_user" json:"provider_user_id"`
	AccessToken    *string    `gorm:"type:text"                                       json:"-"`
	RefreshToken   *string    `gorm:"type:text"                                       json:"-"`
	ExpiresAt      *time.Time `json:"expires_at,omitempty"`
	CreatedAt      time.Time  `gorm:"not null;autoCreateTime"                         json:"created_at"`
	UpdatedAt      time.Time  `gorm:"not null;autoUpdateTime"                         json:"updated_at"`
}

func (OAuthProvider) TableName() string {
	return "oauth_providers"
}
