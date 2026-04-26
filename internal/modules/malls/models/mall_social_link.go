package models

import (
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

type SocialLinkType string

const (
	SocialLinkTypeFacebook  SocialLinkType = "facebook"
	SocialLinkTypeInstagram SocialLinkType = "instagram"
	SocialLinkTypeTikTok    SocialLinkType = "tiktok"
	SocialLinkTypePhone     SocialLinkType = "phone"
	SocialLinkTypeCustom    SocialLinkType = "custom"
)

type MallSocialLink struct {
	commonModels.BaseModel

	MallID     uuid.UUID      `gorm:"type:uuid;not null;index" json:"mall_id"`
	Type       SocialLinkType `gorm:"type:varchar(20);not null" json:"type"`
	Value      string         `gorm:"type:text;not null" json:"value"`
	CustomName *string        `gorm:"type:varchar(100)" json:"custom_name,omitempty"`
}

func (MallSocialLink) TableName() string {
	return "mall_social_links"
}
