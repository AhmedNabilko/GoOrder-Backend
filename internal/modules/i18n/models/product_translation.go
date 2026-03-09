package i18nmodels

import (
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/models"
)

// ProductTranslation stores bilingual (en/ar) values for named fields belonging
// to a product entity. The unique constraint on (product_id, field, lang) makes
// each row an upsertable cell. FK to products.id will be enforced once the
// products table is created in a future sprint migration.
type ProductTranslation struct {
	models.BaseModel

	ProductID uuid.UUID `gorm:"not null;index"                    json:"product_id"`
	Field     string    `gorm:"size:100;not null"                  json:"field"`
	Lang      string    `gorm:"size:10;not null"                   json:"lang"`
	Value     string    `gorm:"type:text;not null"                 json:"value"`
	TsvEn     string    `gorm:"column:tsv_en;<-:false"             json:"-"`
	TsvAr     string    `gorm:"column:tsv_ar;<-:false"             json:"-"`
}

// TableName overrides the default GORM table name.
func (ProductTranslation) TableName() string { return "product_translations" }
