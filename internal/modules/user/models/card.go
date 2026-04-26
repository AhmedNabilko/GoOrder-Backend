package usermodels

import (
	"github.com/google/uuid"

	"github.com/robaa12/goorder-backend/internal/common/models"
)

type Card struct {
	models.BaseModel
	UserID          uuid.UUID `gorm:"not null;index" json:"user_id"`
	CardNumber      string    `gorm:"not null" json:"-"`
	CardHolderName  string    `gorm:"not null" json:"card_holder_name"`
	ExpiryMonth     int       `gorm:"not null" json:"expiry_month"`
	ExpiryYear      int       `gorm:"not null" json:"expiry_year"`
	CVV             string    `gorm:"not null" json:"-"`
	Brand           string    `gorm:"not null" json:"brand"`
	IsDefault       bool      `gorm:"not null;default:false" json:"is_default"`
}

func (Card) TableName() string { return "user_cards" }

func (c *Card) GetLast4() string {
	if len(c.CardNumber) >= 4 {
		return c.CardNumber[len(c.CardNumber)-4:]
	}
	return ""
}
