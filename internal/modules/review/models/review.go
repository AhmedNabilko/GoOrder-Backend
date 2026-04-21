package models

import (
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
	userModels "github.com/robaa12/goorder-backend/internal/modules/user/models"
)

// Review stores a rating and optional comment for stores and malls (polymorphic).
type Review struct {
	commonModels.BaseModel

	UserID           uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	Rating           int       `gorm:"type:smallint;not null" json:"rating"`
	Comment          string    `gorm:"type:text" json:"comment,omitempty"`
	ReviewableID     uuid.UUID `gorm:"type:uuid;not null;index" json:"reviewable_id"`
	ReviewableType   string    `gorm:"type:varchar(50);not null;index" json:"reviewable_type"`
	VerifiedPurchase bool      `gorm:"default:false" json:"verified_purchase"`

	// Relationships
	User *userModels.User `gorm:"foreignKey:UserID" json:"-"`
}

func (Review) TableName() string {
	return "reviews"
}
