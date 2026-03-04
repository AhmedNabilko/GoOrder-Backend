package i18nmodels

import (
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/models"
)

// EntityTranslation stores bilingual (en/ar) values for named fields belonging
// to polymorphic entities such as stores and products. The unique constraint
// on (entity_id, entity_type, field, lang) makes each row an upsertable cell.
type EntityTranslation struct {
	models.BaseModel

	EntityID   uuid.UUID `gorm:"not null;index"                json:"entity_id"`
	EntityType string    `gorm:"size:50;not null;index"         json:"entity_type"`
	Field      string    `gorm:"size:100;not null"              json:"field"`
	Lang       string    `gorm:"size:10;not null"               json:"lang"`
	Value      string    `gorm:"type:text;not null"             json:"value"`
}

// TableName overrides the default GORM table name.
func (EntityTranslation) TableName() string { return "entity_translations" }
