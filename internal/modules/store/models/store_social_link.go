package models

import (
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

// StoreSocialLink represents a social media link for a store
type StoreSocialLink struct {
	commonModels.BaseModel

	StoreID    uuid.UUID      `gorm:"type:uuid;not null;index" json:"store_id"`
	Type       SocialLinkType `gorm:"type:varchar(20);not null" json:"type"`
	Value      string         `gorm:"type:text;not null" json:"value"`
	CustomName *string        `gorm:"type:varchar(100)" json:"custom_name,omitempty"`

	Store *Store `gorm:"foreignKey:StoreID" json:"-"`
}

// SocialLinkType represents the type of social link
type SocialLinkType string

const (
	SocialLinkTypeFacebook  SocialLinkType = "facebook"
	SocialLinkTypeInstagram SocialLinkType = "instagram"
	SocialLinkTypeTikTok    SocialLinkType = "tiktok"
	SocialLinkTypePhone     SocialLinkType = "phone"
	SocialLinkTypeCustom    SocialLinkType = "custom"
)

// TableName overrides the default table name.
func (StoreSocialLink) TableName() string {
	return "store_social_links"
}
