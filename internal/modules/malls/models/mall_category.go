package models

import "github.com/google/uuid"

type MallCategory struct {
	ID         uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	MallID     uuid.UUID `gorm:"type:uuid;not null;index" json:"mall_id"`
	CategoryID uuid.UUID `gorm:"type:uuid;not null;index" json:"category_id"`
}

func (MallCategory) TableName() string {
	return "mall_categories"
}
