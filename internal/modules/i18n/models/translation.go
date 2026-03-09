package i18nmodels

import "github.com/robaa12/goorder-backend/internal/common/models"

// TranslationCategory classifies a translation key by its domain.
type TranslationCategory string

const (
	CategoryValidation   TranslationCategory = "validation"
	CategoryError        TranslationCategory = "error"
	CategoryNotification TranslationCategory = "notification"
	CategoryGeneral      TranslationCategory = "general"
	CategoryAuth         TranslationCategory = "auth"
)

// Translation stores a single system-wide message key with its English and
// Arabic values. Rows are managed by admins and loaded into the in-memory
// Translator cache at startup.
type Translation struct {
	models.BaseModel

	Key      string              `gorm:"uniqueIndex;not null;size:255"  json:"key"`
	En       string              `gorm:"not null;type:text"             json:"en"`
	Ar       string              `gorm:"not null;type:text"             json:"ar"`
	Category TranslationCategory `gorm:"type:varchar(50);index"         json:"category"`
}

// TableName overrides the default GORM table name.
func (Translation) TableName() string { return "translations" }
