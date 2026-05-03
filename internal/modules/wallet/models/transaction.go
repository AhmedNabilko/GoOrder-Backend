package models

import (
	"github.com/google/uuid"

	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

type WalletTransaction struct {
	commonModels.BaseModel
	WalletID        uuid.UUID  `gorm:"type:uuid;not null;index" json:"wallet_id"`
	TransactionType string     `gorm:"type:varchar(20);not null" json:"transaction_type"` // credit|debit
	Amount          float64    `gorm:"type:decimal(12,2);not null" json:"amount"`
	BalanceAfter    float64    `gorm:"type:decimal(12,2);not null" json:"balance_after"`
	Description     *string    `gorm:"type:text" json:"description"`
	OrderID         *uuid.UUID `gorm:"type:uuid" json:"order_id"`
}
