package models

import "github.com/google/uuid"

type StoreOptionalCategory struct {
	ID         uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	StoreID    uuid.UUID `gorm:"type:uuid;not null;index" json:"store_id"`
	CategoryID uuid.UUID `gorm:"type:uuid;not null;index" json:"category_id"`
}

func (StoreOptionalCategory) TableName() string {
	return "store_optional_categories"
}
