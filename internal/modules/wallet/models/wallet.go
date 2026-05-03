package models

import (
	"github.com/google/uuid"

	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

type Wallet struct {
	commonModels.BaseModel
	UserID  uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	Balance float64   `gorm:"type:decimal(12,2);not null;default:0" json:"balance"`
}
