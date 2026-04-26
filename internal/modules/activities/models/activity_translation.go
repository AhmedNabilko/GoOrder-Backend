package models

import (
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

type ActivityTranslation struct {
	commonModels.BaseModel

	ActivityID uuid.UUID `gorm:"type:uuid;not null;index" json:"activity_id"`
	Field      string    `gorm:"type:varchar(100);not null" json:"field"`
	Lang       string    `gorm:"type:varchar(10);not null" json:"lang"`
	Value      string    `gorm:"type:text;not null" json:"value"`
}

func (ActivityTranslation) TableName() string {
	return "activity_translations"
}
