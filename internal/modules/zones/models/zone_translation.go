package models

import (
	"github.com/google/uuid"

	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

// ZoneTranslation stores EAV translations for zone fields (e.g. name) per language.
type ZoneTranslation struct {
	commonModels.BaseModel

	ZoneID uuid.UUID `gorm:"type:uuid;not null;index" json:"zone_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Field  string    `gorm:"type:varchar(100);not null" json:"field" example:"name" enums:"name"`
	Lang   string    `gorm:"type:varchar(10);not null" json:"lang" example:"en" enums:"en,ar"`
	Value  string    `gorm:"type:text;not null" json:"value" example:"Downtown"`

	// Relationship
	Zone *Zone `gorm:"foreignKey:ZoneID" json:"-"`
}

func (ZoneTranslation) TableName() string {
	return "zone_translations"
}
