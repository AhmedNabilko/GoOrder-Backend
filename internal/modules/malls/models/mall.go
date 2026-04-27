package models

import (
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
	categoryModels "github.com/robaa12/goorder-backend/internal/modules/categories/models"
	cityModels "github.com/robaa12/goorder-backend/internal/modules/cities/models"
	"gorm.io/datatypes"
)

type Mall struct {
	commonModels.BaseModel

	Description  *string        `gorm:"type:text" json:"description,omitempty"`
	MapURL       *string        `gorm:"type:text" json:"map_url,omitempty"`
	CityID       uuid.UUID      `gorm:"type:uuid;not null;index" json:"city_id"`
	Address      string         `gorm:"type:text;not null" json:"address"`
	OpeningHours datatypes.JSON `gorm:"type:jsonb" json:"opening_hours,omitempty"`

	City         cityModels.City               `gorm:"foreignKey:CityID" json:"-"`
	Images       []MallImage               `gorm:"foreignKey:MallID" json:"images,omitempty"`
	SocialLinks  []MallSocialLink          `gorm:"foreignKey:MallID" json:"social_links,omitempty"`
	Categories   []categoryModels.Category `gorm:"many2many:mall_categories;" json:"-"`
	Translations []MallTranslation         `gorm:"foreignKey:MallID" json:"-"`
}

func (Mall) TableName() string {
	return "malls"
}
