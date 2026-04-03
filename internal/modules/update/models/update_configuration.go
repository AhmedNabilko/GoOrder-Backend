package models

import (
	"time"

	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

// UpdateType represents whether an update is optional or required.
type UpdateType string

const (
	UpdateTypeOptional UpdateType = "optional"
	UpdateTypeRequired UpdateType = "required"
)

// UpdateConfiguration stores the active update policy for one application.
type UpdateConfiguration struct {
	commonModels.BaseModel
	AppID         uuid.UUID  `gorm:"type:uuid;not null;uniqueIndex" json:"app_id"`
	AppKey        string     `gorm:"-"                               json:"app_key,omitempty"`
	LatestVersion string     `gorm:"type:varchar(50);not null"       json:"latest_version"`
	UpdateEnabled bool       `gorm:"not null;default:false"           json:"update_enabled"`
	UpdateType    UpdateType `gorm:"type:varchar(20);not null"       json:"update_type"`
	UpdateMessage string     `gorm:"type:text"                       json:"update_message"`
	LastUpdatedAt time.Time  `gorm:"not null;default:now()"          json:"last_updated_at"`
	UpdatedBy     uuid.UUID  `gorm:"type:uuid;not null"              json:"updated_by"`
}

// Application represents a mobile application that can receive update checks.
type Application struct {
	commonModels.BaseModel
	AppKey        string               `gorm:"type:varchar(255);uniqueIndex;not null" json:"app_key"`
	DisplayName   string               `gorm:"type:varchar(255);not null"             json:"display_name"`
	IsActive      bool                 `gorm:"not null;default:true"                  json:"is_active"`
	Configuration *UpdateConfiguration `gorm:"foreignKey:AppID"                       json:"-"`
}
