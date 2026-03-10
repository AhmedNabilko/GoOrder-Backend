package models

import (
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

type CategoryTranslation struct {
	commonModels.BaseModel
	CategoryID uuid.UUID `gorm:"type:uuid;not null;index"`
	Field      string    `gorm:"type:varchar(100);not null"`
	Lang       string    `gorm:"type:varchar(10);not null"`
	Value      string    `gorm:"type:text;not null"`
}
