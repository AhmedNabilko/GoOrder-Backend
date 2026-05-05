package models

import (
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

type Category struct {
	commonModels.BaseModel
	ParentID     *uuid.UUID `gorm:"type:uuid;index"`
	Slug         string     `gorm:"type:varchar(255);uniqueIndex;not null" json:"slug"`
	ImageURL     *string    `gorm:"type:text"`
	Href         *string    `gorm:"type:text"`
	Color        *string    `gorm:"type:varchar(50)"`
	IsNew        bool       `gorm:"not null;default:false"`
	IsComingSoon bool       `gorm:"not null;default:false"`
	IsPublished  bool       `gorm:"not null;default:true"`
	SortOrder    int        `gorm:"not null;default:0"`

	// Relationships (not serialized directly)
	Parent       *Category             `gorm:"foreignKey:ParentID"   json:"-"`
	Children     []Category            `gorm:"foreignKey:ParentID"   json:"-"`
	Translations []CategoryTranslation `gorm:"foreignKey:CategoryID" json:"-"`
	Images       []CategoryImage       `gorm:"foreignKey:CategoryID" json:"-"`
}
