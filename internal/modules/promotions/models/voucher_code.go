package models

import (
	"errors"
	"strings"

	"github.com/google/uuid"
	commonmodels "github.com/robaa12/goorder-backend/internal/common/models"
)

type VoucherCode struct {
	commonmodels.BaseModel
	CampaignID         uuid.UUID         `gorm:"type:uuid;not null;index"`
	Code               string            `gorm:"type:varchar(100);not null"`
	CodeNormalized     string            `gorm:"type:varchar(100);not null"`
	CodeType           VoucherCodeType   `gorm:"type:varchar(20);not null"`
	AssignedCustomerID *uuid.UUID        `gorm:"type:uuid"`
	Status             VoucherCodeStatus `gorm:"type:varchar(20);not null;default:'active'"`
	RedeemedCount      int               `gorm:"not null;default:0"`
}

// TableName specifies the table name for the VoucherCode model
func (VoucherCode) TableName() string {
	return "voucher_codes"
}

// Validate ensures the voucher code has valid configuration
func (v *VoucherCode) Validate() error {
	if v.CampaignID == uuid.Nil {
		return errors.New("campaign ID is required")
	}

	if strings.TrimSpace(v.Code) == "" {
		return errors.New("voucher code cannot be empty")
	}

	if len(v.Code) < 3 || len(v.Code) > 100 {
		return errors.New("voucher code must be between 3 and 100 characters")
	}

	if v.CodeType != VoucherCodeTypeShared && v.CodeType != VoucherCodeTypeUnique {
		return errors.New("invalid code type")
	}

	// Unique vouchers must have an assigned customer
	if v.CodeType == VoucherCodeTypeUnique && v.AssignedCustomerID == nil {
		return errors.New("unique voucher codes must have an assigned customer")
	}

	// Shared vouchers should not have an assigned customer
	if v.CodeType == VoucherCodeTypeShared && v.AssignedCustomerID != nil {
		return errors.New("shared voucher codes cannot have an assigned customer")
	}

	return nil
}

// NormalizeCode normalizes the voucher code (trim spaces, uppercase)
func (v *VoucherCode) NormalizeCode() {
	normalized := strings.ToUpper(strings.TrimSpace(v.Code))
	v.CodeNormalized = normalized
}

// IsRedeemable checks if the voucher code can be redeemed
func (v *VoucherCode) IsRedeemable() bool {
	return v.Status == VoucherCodeStatusActive
}
