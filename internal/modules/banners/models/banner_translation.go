package models

import (
	"github.com/google/uuid"

	commonmodels "github.com/robaa12/goorder-backend/internal/common/models"
)

type BannerTranslation struct {
	commonmodels.BaseModel
	BannerID uuid.UUID `gorm:"type:uuid;not null;index"`
	Field    string    `gorm:"type:varchar(100);not null"`
	Lang     string    `gorm:"type:varchar(10);not null"`
	Value    string    `gorm:"type:text;not null"`
}

func (BannerTranslation) TableName() string {
	return "banner_translations"
}
