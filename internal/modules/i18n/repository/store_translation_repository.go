package repository

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	i18nmodels "github.com/robaa12/goorder-backend/internal/modules/i18n/models"
)

// StoreTranslationRepository handles database operations for bilingual store
// field values (e.g. store name, store description).
type StoreTranslationRepository struct {
	db *gorm.DB
}

// NewStoreTranslationRepository creates a new StoreTranslationRepository.
func NewStoreTranslationRepository(db *gorm.DB) *StoreTranslationRepository {
	return &StoreTranslationRepository{db: db}
}

// GetTranslation returns the translation value for a specific store field in the
// given language. Returns ("", nil) when no row exists — the caller should fall
// back to lang="en", and if that also misses, return an empty string.
func (r *StoreTranslationRepository) GetTranslation(storeID uuid.UUID, field, lang string) (string, error) {
	var st i18nmodels.StoreTranslation
	err := r.db.
		Where("store_id = ? AND field = ? AND lang = ?", storeID, field, lang).
		First(&st).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil
		}
		return "", apperrors.InternalServerError("failed to retrieve store translation", err)
	}
	return st.Value, nil
}

// Upsert atomically inserts or updates a single store-field-language translation
// row using Postgres ON CONFLICT DO UPDATE. This avoids the SELECT+INSERT race
// condition of FirstOrCreate under concurrent writes.
func (r *StoreTranslationRepository) Upsert(st *i18nmodels.StoreTranslation) (*i18nmodels.StoreTranslation, error) {
	err := r.db.Raw(`
		INSERT INTO store_translations (id, store_id, field, lang, value, created_at, updated_at)
		VALUES (gen_random_uuid(), ?, ?, ?, ?, NOW(), NOW())
		ON CONFLICT (store_id, field, lang) DO UPDATE
		  SET value = EXCLUDED.value, updated_at = NOW()
		RETURNING *
	`, st.StoreID, st.Field, st.Lang, st.Value).Scan(st).Error

	if err != nil {
		return nil, apperrors.InternalServerError("failed to upsert store translation", err)
	}
	return st, nil
}

// GetWithFallback returns the value for the requested lang, falling back to "en"
// if no row exists for that lang. Returns "" only when neither lang nor "en" has
// a value — callers should treat "" as "translation not yet provided".
func (r *StoreTranslationRepository) GetWithFallback(storeID uuid.UUID, field, lang string) (string, error) {
	v, err := r.GetTranslation(storeID, field, lang)
	if err != nil {
		return "", err
	}
	if v != "" || lang == "en" {
		return v, nil
	}
	return r.GetTranslation(storeID, field, "en")
}

// GetAllForStore returns all translation rows for a store, keyed as
// field → lang → value.
func (r *StoreTranslationRepository) GetAllForStore(storeID uuid.UUID) (map[string]map[string]string, error) {
	var rows []i18nmodels.StoreTranslation
	if err := r.db.Where("store_id = ?", storeID).Find(&rows).Error; err != nil {
		return nil, apperrors.InternalServerError("failed to list store translations", err)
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

// GetTranslationsForIDs fetches one field in one language for a batch of store
// IDs in a single query. Missing IDs are simply absent from the returned map —
// callers should fall back to lang="en" for any storeID not present.
func (r *StoreTranslationRepository) GetTranslationsForIDs(ids []uuid.UUID, field, lang string) (map[uuid.UUID]string, error) {
	if len(ids) == 0 {
		return map[uuid.UUID]string{}, nil
	}

	var rows []i18nmodels.StoreTranslation
	err := r.db.
		Select("store_id, value").
		Where("store_id = ANY(?) AND field = ? AND lang = ? AND deleted_at IS NULL", ids, field, lang).
		Find(&rows).Error
	if err != nil {
		return nil, apperrors.InternalServerError("failed to batch-fetch store translations", err)
	}

	out := make(map[uuid.UUID]string, len(rows))
	for _, row := range rows {
		out[row.StoreID] = row.Value
	}
	return out, nil
}

// SearchByName performs a full-text search over the store name field for the
// given language using the pre-built GIN tsvector index. Returns a slice of
// matching store IDs ordered by relevance (ts_rank descending).
func (r *StoreTranslationRepository) SearchByName(query, lang string) ([]uuid.UUID, error) {
	tsConfig := langToTSConfig(lang)
	tsvCol := langToTSVColumn(lang)

	type result struct {
		StoreID uuid.UUID
	}
	var rows []result

	err := r.db.Raw(`
		SELECT store_id
		FROM store_translations
		WHERE field = 'name'
		  AND `+tsvCol+` @@ plainto_tsquery(?, ?)
		  AND deleted_at IS NULL
		ORDER BY ts_rank(`+tsvCol+`, plainto_tsquery(?, ?)) DESC
	`, tsConfig, query, tsConfig, query).Scan(&rows).Error

	if err != nil {
		return nil, apperrors.InternalServerError("failed to search store translations", err)
	}

	ids := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		ids[i] = row.StoreID
	}
	return ids, nil
}

// DeleteAllForStore removes all translation rows for a store. Should be called
// from the store deletion handler (future sprint).
func (r *StoreTranslationRepository) DeleteAllForStore(storeID uuid.UUID) error {
	if err := r.db.Where("store_id = ?", storeID).Delete(&i18nmodels.StoreTranslation{}).Error; err != nil {
		return apperrors.InternalServerError("failed to delete store translations", err)
	}
	return nil
}

func langToTSConfig(lang string) string {
	if lang == "ar" {
		return "arabic"
	}
	return "english"
}

func langToTSVColumn(lang string) string {
	if lang == "ar" {
		return "tsv_ar"
	}
	return "tsv_en"
}
