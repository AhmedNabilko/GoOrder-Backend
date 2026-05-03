package models

import (
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

type FavoriteType string

const (
	FavoriteTypeMall  FavoriteType = "mall"
	FavoriteTypeStore FavoriteType = "store"
)

type Favorite struct {
	commonModels.BaseModel

	UserID      uuid.UUID    `gorm:"type:uuid;not null;index" json:"user_id"`
	EntityID    uuid.UUID    `gorm:"type:uuid;not null" json:"entity_id"`
	EntityType  FavoriteType `gorm:"type:varchar(10);not null" json:"entity_type"`
	EntityName  string       `gorm:"type:varchar(255);not null" json:"entity_name"`
	EntityImage *string      `gorm:"type:text" json:"entity_image,omitempty"`
}

func (Favorite) TableName() string {
	return "favorites"
}
