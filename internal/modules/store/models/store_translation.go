package models

import (
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

type StoreTranslation struct {
	commonModels.BaseModel

	StoreID uuid.UUID `gorm:"type:uuid;not null;index" json:"store_id"`
	Field   string    `gorm:"type:varchar(100);not null" json:"field"` // "name" or "description"
	Lang    string    `gorm:"type:varchar(10);not null" json:"lang"`   // "en" or "ar"
	Value   string    `gorm:"type:text;not null" json:"value"`

	// Relationship
	Store *Store `gorm:"foreignKey:StoreID" json:"-"`
}

func (StoreTranslation) TableName() string {
	return "store_translations"
}
