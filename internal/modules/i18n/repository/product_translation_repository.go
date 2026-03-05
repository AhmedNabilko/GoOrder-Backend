package repository

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	i18nmodels "github.com/robaa12/goorder-backend/internal/modules/i18n/models"
)

// ProductTranslationRepository handles database operations for bilingual product
// field values (e.g. product name, product description).
type ProductTranslationRepository struct {
	db *gorm.DB
}

// NewProductTranslationRepository creates a new ProductTranslationRepository.
func NewProductTranslationRepository(db *gorm.DB) *ProductTranslationRepository {
	return &ProductTranslationRepository{db: db}
}

// GetTranslation returns the translation value for a specific product field in
// the given language. Returns ("", nil) when no row exists — the caller should
// fall back to lang="en", and if that also misses, return an empty string.
func (r *ProductTranslationRepository) GetTranslation(productID uuid.UUID, field, lang string) (string, error) {
	var pt i18nmodels.ProductTranslation
	err := r.db.
		Where("product_id = ? AND field = ? AND lang = ?", productID, field, lang).
		First(&pt).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil
		}
		return "", apperrors.InternalServerError("failed to retrieve product translation", err)
	}
	return pt.Value, nil
}

// Upsert atomically inserts or updates a single product-field-language translation
// row using Postgres ON CONFLICT DO UPDATE. This avoids the SELECT+INSERT race
// condition of FirstOrCreate under concurrent writes.
func (r *ProductTranslationRepository) Upsert(pt *i18nmodels.ProductTranslation) (*i18nmodels.ProductTranslation, error) {
	err := r.db.Raw(`
		INSERT INTO product_translations (id, product_id, field, lang, value, created_at, updated_at)
		VALUES (gen_random_uuid(), ?, ?, ?, ?, NOW(), NOW())
		ON CONFLICT (product_id, field, lang) DO UPDATE
		  SET value = EXCLUDED.value, updated_at = NOW()
		RETURNING *
	`, pt.ProductID, pt.Field, pt.Lang, pt.Value).Scan(pt).Error

	if err != nil {
		return nil, apperrors.InternalServerError("failed to upsert product translation", err)
	}
	return pt, nil
}

// GetWithFallback returns the value for the requested lang, falling back to "en"
// if no row exists for that lang. Returns "" only when neither lang nor "en" has
// a value — callers should treat "" as "translation not yet provided".
func (r *ProductTranslationRepository) GetWithFallback(productID uuid.UUID, field, lang string) (string, error) {
	v, err := r.GetTranslation(productID, field, lang)
	if err != nil {
		return "", err
	}
	if v != "" || lang == "en" {
		return v, nil
	}
	return r.GetTranslation(productID, field, "en")
}

// GetAllForProduct returns all translation rows for a product, keyed as
// field → lang → value.
func (r *ProductTranslationRepository) GetAllForProduct(productID uuid.UUID) (map[string]map[string]string, error) {
	var rows []i18nmodels.ProductTranslation
	if err := r.db.Where("product_id = ?", productID).Find(&rows).Error; err != nil {
		return nil, apperrors.InternalServerError("failed to list product translations", err)
	}

	out := make(map[string]map[string]string)
	for _, row := range rows {
		if out[row.Field] == nil {
			out[row.Field] = make(map[string]string)
		}
		out[row.Field][row.Lang] = row.Value
	}
	return out, nil
}

// GetTranslationsForIDs fetches one field in one language for a batch of product
// IDs in a single query. Missing IDs are simply absent from the returned map —
// callers should fall back to lang="en" for any productID not present.
func (r *ProductTranslationRepository) GetTranslationsForIDs(ids []uuid.UUID, field, lang string) (map[uuid.UUID]string, error) {
	if len(ids) == 0 {
		return map[uuid.UUID]string{}, nil
	}

	var rows []i18nmodels.ProductTranslation
	err := r.db.
		Select("product_id, value").
		Where("product_id = ANY(?) AND field = ? AND lang = ? AND deleted_at IS NULL", ids, field, lang).
		Find(&rows).Error
	if err != nil {
		return nil, apperrors.InternalServerError("failed to batch-fetch product translations", err)
	}

	out := make(map[uuid.UUID]string, len(rows))
	for _, row := range rows {
		out[row.ProductID] = row.Value
	}
	return out, nil
}

// SearchByName performs a full-text search over the product name field for the
// given language using the pre-built GIN tsvector index. Returns a slice of
// matching product IDs ordered by relevance (ts_rank descending).
func (r *ProductTranslationRepository) SearchByName(query, lang string) ([]uuid.UUID, error) {
	tsConfig := langToTSConfig(lang)
	tsvCol := langToTSVColumn(lang)

	type result struct {
		ProductID uuid.UUID
	}
	var rows []result

	err := r.db.Raw(`
		SELECT product_id
		FROM product_translations
		WHERE field = 'name'
		  AND `+tsvCol+` @@ plainto_tsquery(?, ?)
		  AND deleted_at IS NULL
		ORDER BY ts_rank(`+tsvCol+`, plainto_tsquery(?, ?)) DESC
	`, tsConfig, query, tsConfig, query).Scan(&rows).Error

	if err != nil {
		return nil, apperrors.InternalServerError("failed to search product translations", err)
	}

	ids := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		ids[i] = row.ProductID
	}
	return ids, nil
}

// DeleteAllForProduct removes all translation rows for a product. Should be called
// from the product deletion handler (future sprint).
func (r *ProductTranslationRepository) DeleteAllForProduct(productID uuid.UUID) error {
	if err := r.db.Where("product_id = ?", productID).Delete(&i18nmodels.ProductTranslation{}).Error; err != nil {
		return apperrors.InternalServerError("failed to delete product translations", err)
	}
	return nil
}
