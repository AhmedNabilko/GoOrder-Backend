package i18nmodels

import (
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/models"
)

// UserPreference stores per-user locale settings. One record per user, created
// on the first PUT /users/preferences call. language is the authoritative source
// for language resolution; the legacy users.language column is kept for backward
// compatibility only.
type UserPreference struct {
	models.BaseModel

	UserID   uuid.UUID `gorm:"uniqueIndex;not null"            json:"user_id"`
	Language string    `gorm:"size:10;not null;default:'en'"   json:"language"`
	Timezone string    `gorm:"size:50;not null;default:'UTC'"  json:"timezone"`
	Currency string    `gorm:"size:10;not null;default:'USD'"  json:"currency"`
}

// TableName overrides the default GORM table name.
func (UserPreference) TableName() string { return "user_preferences" }
