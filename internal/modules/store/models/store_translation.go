package models

import (
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

type StoreTranslation struct {
	commonModels.BaseModel

	StoreID uuid.UUID `gorm:"type:uuid;not null;index" json:"store_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Field   string    `gorm:"type:varchar(100);not null" json:"field" example:"name" enums:"name,description"`
	Lang    string    `gorm:"type:varchar(10);not null" json:"lang" example:"en" enums:"en,ar"`
	Value   string    `gorm:"type:text;not null" json:"value" example:"Ahmed's Restaurant"`

	// Relationship
	Store *Store `gorm:"foreignKey:StoreID" json:"-"`
}

func (StoreTranslation) TableName() string {
	return "store_translations"
}
