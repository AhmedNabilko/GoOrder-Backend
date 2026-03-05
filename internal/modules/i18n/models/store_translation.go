package i18nmodels

import (
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/models"
)

// StoreTranslation stores bilingual (en/ar) values for named fields belonging
// to a store entity. The unique constraint on (store_id, field, lang) makes
// each row an upsertable cell. FK to stores.id will be enforced once the
// stores table is created in a future sprint migration.
type StoreTranslation struct {
	models.BaseModel

	StoreID uuid.UUID `gorm:"not null;index"                    json:"store_id"`
	Field   string    `gorm:"size:100;not null"                  json:"field"`
	Lang    string    `gorm:"size:10;not null"                   json:"lang"`
	Value   string    `gorm:"type:text;not null"                 json:"value"`
	TsvEn   string    `gorm:"column:tsv_en;<-:false"             json:"-"`
	TsvAr   string    `gorm:"column:tsv_ar;<-:false"             json:"-"`
}

// TableName overrides the default GORM table name.
func (StoreTranslation) TableName() string { return "store_translations" }
