package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/store/models"
	"gorm.io/gorm"
)

// StoreRepository defines the database operations for stores
type StoreRepository interface {
	// Create operations
	Create(ctx context.Context, store *models.Store, translations []models.StoreTranslation, categoryIDs []uuid.UUID) error
	CreateWithTx(ctx context.Context, tx *gorm.DB, store *models.Store, translations []models.StoreTranslation, categoryIDs []uuid.UUID) error

	// Read operations
	GetByID(ctx context.Context, id uuid.UUID) (*models.Store, error)
	GetByOwnerID(ctx context.Context, ownerID uuid.UUID) (*models.Store, error)
	List(ctx context.Context, filter StoreFilter) ([]models.Store, int64, error)
	SearchByLocation(ctx context.Context, lat, lng, radiusKM float64, filter StoreFilter) ([]models.Store, int64, error)

	// Update operations
	Update(ctx context.Context, store *models.Store) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status models.StoreStatus, reason *string) error
	ToggleOpen(ctx context.Context, id uuid.UUID, isOpen bool) error
	UpdateImage(ctx context.Context, id uuid.UUID, imageType string, imageURL string) error
	UpdateRating(ctx context.Context, id uuid.UUID, rating float64, totalReviews int) error
	UpdateTotalOrders(ctx context.Context, id uuid.UUID, totalOrders int) error
	UpdateTotalOrdersWithTx(ctx context.Context, tx *gorm.DB, id uuid.UUID, totalOrders int) error
	IncrementTotalOrders(ctx context.Context, id uuid.UUID, delta int) error
	IncrementTotalOrdersWithTx(ctx context.Context, tx *gorm.DB, id uuid.UUID, delta int) error
	UpsertTranslations(ctx context.Context, translations []models.StoreTranslation) error
	ReplaceCategories(ctx context.Context, storeID uuid.UUID, categoryIDs []uuid.UUID) error

	// Gallery operations
	CreateGalleryImage(ctx context.Context, image *models.StoreGalleryImage) error
	DeleteGalleryImage(ctx context.Context, id uuid.UUID, storeID uuid.UUID) error
	ListGalleryImages(ctx context.Context, storeID uuid.UUID) ([]models.StoreGalleryImage, error)
	CountGalleryImages(ctx context.Context, storeID uuid.UUID) (int64, error)
	UpdateGalleryImageSortOrder(ctx context.Context, id uuid.UUID, storeID uuid.UUID, sortOrder int) error

	// Social links operations
	CreateSocialLink(ctx context.Context, link *models.StoreSocialLink) error
	UpdateSocialLink(ctx context.Context, id uuid.UUID, storeID uuid.UUID, linkType models.SocialLinkType, value string, customName *string) error
	DeleteSocialLink(ctx context.Context, id uuid.UUID, storeID uuid.UUID) error
	ListSocialLinks(ctx context.Context, storeID uuid.UUID) ([]models.StoreSocialLink, error)

	// Delete operations
	Delete(ctx context.Context, id uuid.UUID) error

	// Query operations
	GetTranslations(ctx context.Context, storeID uuid.UUID) ([]models.StoreTranslation, error)
	OwnerHasStore(ctx context.Context, ownerID uuid.UUID) (bool, error)

	// Transaction support
	GetDB() *gorm.DB
}

// StoreFilter defines query parameters for listing stores
type StoreFilter struct {
	CategoryID     *uuid.UUID
	CityID         *uuid.UUID
	MallID         *uuid.UUID
	CityName       *string // Search by city name in city_translations
	ZoneID         *uuid.UUID
	Status         *models.StoreStatus
	IsFeatured     *bool
	IsOpen         *bool
	Query          *string    // Search in store translations
	Lang           string     // Language for translation search
	CreatedFrom    *time.Time // Filter stores created on or after this date
	CreatedTo      *time.Time // Filter stores created before this date (exclusive)
	DeliveryFeeMax *float64   // Max delivery fee filter
	HasImages      *bool      // true = has logo AND cover; false = missing either
	Sort           string     // Sort field: created_at, name (default: created_at)
	Order          string     // Sort direction: asc, desc (default: desc)
	Page           int
	Limit          int
}

// GORMStoreRepository is the GORM implementation of StoreRepository
type GORMStoreRepository struct {
	db *gorm.DB
}

// NewStoreRepository creates a new GORMStoreRepository
func NewStoreRepository(db *gorm.DB) StoreRepository {
	return &GORMStoreRepository{db: db}
}

// GetDB returns the underlying GORM database
func (r *GORMStoreRepository) GetDB() *gorm.DB {
	return r.db
}

// CreateWithTx inserts a new store and its translations using an existing transaction
func (r *GORMStoreRepository) CreateWithTx(ctx context.Context, tx *gorm.DB, store *models.Store, translations []models.StoreTranslation, categoryIDs []uuid.UUID) error {
	if err := tx.Create(store).Error; err != nil {
		return err
	}
	for i := range translations {
		translations[i].StoreID = store.ID
	}
	if len(translations) > 0 {
		if err := tx.Create(&translations).Error; err != nil {
			return err
		}
	}
	if err := r.replaceCategoriesWithTx(tx, store.ID, categoryIDs); err != nil {
		return err
	}
	return nil
}

// Create inserts a new store and its translations within a transaction
func (r *GORMStoreRepository) Create(ctx context.Context, store *models.Store, translations []models.StoreTranslation, categoryIDs []uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return r.CreateWithTx(ctx, tx, store, translations, categoryIDs)
	})
}

func buildStoreQuery(ctx context.Context, db *gorm.DB) *gorm.DB {
	return db.WithContext(ctx).
		Preload("Translations", func(db *gorm.DB) *gorm.DB {
			return db.Select("store_id, field, value, lang")
		}).
		Preload("Categories.Translations", func(db *gorm.DB) *gorm.DB {
			return db.Select("category_id, field, value, lang")
		}).
		Preload("City.Translations", func(db *gorm.DB) *gorm.DB {
			return db.Select("city_id, field, value, lang")
		}).
		Preload("Owner", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, first_name, last_name, email, phone")
		}).
		Preload("GalleryImages", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, created_at DESC")
		}).
		Preload("SocialLinks", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, store_id, type, value, custom_name")
		})
}

// GetByID fetches a store with its translations by ID
func (r *GORMStoreRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Store, error) {
	var store models.Store
	err := buildStoreQuery(ctx, r.db).
		First(&store, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	return &store, nil
}

// GetByOwnerID fetches a store by owner ID
func (r *GORMStoreRepository) GetByOwnerID(ctx context.Context, ownerID uuid.UUID) (*models.Store, error) {
	var store models.Store
	err := buildStoreQuery(ctx, r.db).
		First(&store, "owner_id = ?", ownerID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	return &store, nil
}

// List returns a paginated list of stores with their translations
func (r *GORMStoreRepository) List(ctx context.Context, filter StoreFilter) ([]models.Store, int64, error) {
	q := r.db.WithContext(ctx).Model(&models.Store{})

	// Apply filters
	q = r.applyFilters(q, filter)

	// Count total
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	if filter.Limit > 0 {
		offset := (filter.Page - 1) * filter.Limit
		q = q.Offset(offset).Limit(filter.Limit)
	}

	// Resolve sort field and order
	sortOrder := "DESC"
	if filter.Order == "asc" {
		sortOrder = "ASC"
	}

	var orderClause string
	if filter.Sort == "name" {
		// Sort by translated store name via correlated subquery (safe: lang is validated to en/ar)
		lang := "en"
		if filter.Lang == "ar" {
			lang = "ar"
		}
		orderClause = fmt.Sprintf(
			"(SELECT value FROM store_translations WHERE store_id = stores.id AND field = 'name' AND lang = '%s' LIMIT 1) %s",
			lang, sortOrder,
		)
	} else {
		orderClause = "stores.created_at " + sortOrder
	}

	// Fetch stores with preloads
	var stores []models.Store
	err := q.
		Preload("Translations", func(db *gorm.DB) *gorm.DB {
			return db.Select("store_id, field, value, lang")
		}).
		Preload("Categories.Translations", func(db *gorm.DB) *gorm.DB {
			return db.Select("category_id, field, value, lang")
		}).
		Preload("City.Translations", func(db *gorm.DB) *gorm.DB {
			return db.Select("city_id, field, value, lang")
		}).
		Order(orderClause).
		Find(&stores).Error
	if err != nil {
		return nil, 0, err
	}

	return stores, total, nil
}

// SearchByLocation performs a proximity search using bounding box + Haversine formula
func (r *GORMStoreRepository) SearchByLocation(ctx context.Context, lat, lng, radiusKM float64, filter StoreFilter) ([]models.Store, int64, error) {
	// Calculate bounding box (approximate, 1 degree ≈ 111km at equator)
	latDelta := radiusKM / 111.0
	lngDelta := radiusKM / (111.0 * cosApprox(lat))

	q := r.db.WithContext(ctx).Model(&models.Store{})

	// Apply bounding box filter (only stores with non-null coordinates)
	q = q.Where("latitude IS NOT NULL AND longitude IS NOT NULL")
	q = q.Where("latitude BETWEEN ? AND ?", lat-latDelta, lat+latDelta)
	q = q.Where("longitude BETWEEN ? AND ?", lng-lngDelta, lng+lngDelta)

	// Apply other filters
	q = r.applyFilters(q, filter)

	// Count total (before Haversine filter)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Fetch stores with preloads
	var stores []models.Store
	err := q.
		Preload("Translations", func(db *gorm.DB) *gorm.DB {
			return db.Select("store_id, field, value, lang")
		}).
		Preload("Categories.Translations", func(db *gorm.DB) *gorm.DB {
			return db.Select("category_id, field, value, lang")
		}).
		Preload("City.Translations", func(db *gorm.DB) *gorm.DB {
			return db.Select("city_id, field, value, lang")
		}).
		Order("created_at DESC").
		Find(&stores).Error
	if err != nil {
		return nil, 0, err
	}

	// Filter by exact Haversine distance in application layer
	filteredStores := make([]models.Store, 0)
	for _, store := range stores {
		if store.Latitude == nil || store.Longitude == nil {
			continue
		}
		distance := haversineDistance(lat, lng, *store.Latitude, *store.Longitude)
		if distance <= radiusKM {
			filteredStores = append(filteredStores, store)
		}
	}

	return filteredStores, int64(len(filteredStores)), nil
}

// Update updates a store
func (r *GORMStoreRepository) Update(ctx context.Context, store *models.Store) error {
	return r.db.WithContext(ctx).
		Model(&models.Store{}).
		Where("id = ?", store.ID).
		Select("*").
		Updates(store).Error
}

// UpdateStatus updates the status of a store
func (r *GORMStoreRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status models.StoreStatus, reason *string) error {
	updates := map[string]any{
		"status": status,
	}
	if reason != nil {
		updates["rejection_reason"] = *reason
	} else {
		updates["rejection_reason"] = nil
	}

	return r.db.WithContext(ctx).
		Model(&models.Store{}).
		Where("id = ?", id).
		Updates(updates).Error
}

// ToggleOpen toggles the is_open status of a store
func (r *GORMStoreRepository) ToggleOpen(ctx context.Context, id uuid.UUID, isOpen bool) error {
	return r.db.WithContext(ctx).
		Model(&models.Store{}).
		Where("id = ?", id).
		Update("is_open", isOpen).Error
}

// UpdateImage updates the logo or cover image URL
func (r *GORMStoreRepository) UpdateImage(ctx context.Context, id uuid.UUID, imageType string, imageURL string) error {
	field := "logo_url"
	if imageType == "cover" {
		field = "cover_url"
	}

	return r.db.WithContext(ctx).
		Model(&models.Store{}).
		Where("id = ?", id).
		Update(field, imageURL).Error
}

// UpdateRating updates the store's average rating and total review count
func (r *GORMStoreRepository) UpdateRating(ctx context.Context, id uuid.UUID, rating float64, totalReviews int) error {
	return r.db.WithContext(ctx).
		Model(&models.Store{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"rating":        rating,
			"total_reviews": totalReviews,
		}).Error
}

// UpdateTotalOrders updates the store's total order count
func (r *GORMStoreRepository) UpdateTotalOrders(ctx context.Context, id uuid.UUID, totalOrders int) error {
	return r.UpdateTotalOrdersWithTx(ctx, r.db, id, totalOrders)
}

// UpdateTotalOrdersWithTx updates the store's total order count using a transaction
func (r *GORMStoreRepository) UpdateTotalOrdersWithTx(ctx context.Context, tx *gorm.DB, id uuid.UUID, totalOrders int) error {
	return tx.WithContext(ctx).
		Model(&models.Store{}).
		Where("id = ?", id).
		Update("total_orders", totalOrders).Error
}

// IncrementTotalOrders increments or decrements the store's total order count
func (r *GORMStoreRepository) IncrementTotalOrders(ctx context.Context, id uuid.UUID, delta int) error {
	return r.IncrementTotalOrdersWithTx(ctx, r.db, id, delta)
}

// IncrementTotalOrdersWithTx increments or decrements the store's total order count using a transaction
func (r *GORMStoreRepository) IncrementTotalOrdersWithTx(ctx context.Context, tx *gorm.DB, id uuid.UUID, delta int) error {
	return tx.WithContext(ctx).
		Model(&models.Store{}).
		Where("id = ?", id).
		UpdateColumn("total_orders", gorm.Expr("total_orders + ?", delta)).Error
}

// UpsertTranslations inserts or updates store translations
func (r *GORMStoreRepository) UpsertTranslations(ctx context.Context, translations []models.StoreTranslation) error {
	if len(translations) == 0 {
		return nil
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, trans := range translations {
			result := tx.Where("store_id = ? AND field = ? AND lang = ?", trans.StoreID, trans.Field, trans.Lang).
				Assign(map[string]any{
					"value": trans.Value,
				}).
				FirstOrCreate(&trans)
			if result.Error != nil {
				return result.Error
			}
		}
		return nil
	})
}

func (r *GORMStoreRepository) ReplaceCategories(ctx context.Context, storeID uuid.UUID, categoryIDs []uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return r.replaceCategoriesWithTx(tx, storeID, categoryIDs)
	})
}

func (r *GORMStoreRepository) replaceCategoriesWithTx(tx *gorm.DB, storeID uuid.UUID, categoryIDs []uuid.UUID) error {
	if err := tx.Where("store_id = ?", storeID).Delete(&models.StoreOptionalCategory{}).Error; err != nil {
		return err
	}
	if len(categoryIDs) == 0 {
		return nil
	}
	rows := make([]models.StoreOptionalCategory, 0, len(categoryIDs))
	for _, categoryID := range categoryIDs {
		rows = append(rows, models.StoreOptionalCategory{StoreID: storeID, CategoryID: categoryID})
	}
	return tx.Create(&rows).Error
}

func (r *GORMStoreRepository) CreateGalleryImage(ctx context.Context, image *models.StoreGalleryImage) error {
	return r.db.WithContext(ctx).Create(image).Error
}

func (r *GORMStoreRepository) DeleteGalleryImage(ctx context.Context, id uuid.UUID, storeID uuid.UUID) error {
	return r.db.WithContext(ctx).Where("id = ? AND store_id = ?", id, storeID).Delete(&models.StoreGalleryImage{}).Error
}

func (r *GORMStoreRepository) ListGalleryImages(ctx context.Context, storeID uuid.UUID) ([]models.StoreGalleryImage, error) {
	var images []models.StoreGalleryImage
	err := r.db.WithContext(ctx).
		Where("store_id = ?", storeID).
		Order("sort_order ASC, created_at DESC").
		Find(&images).Error
	return images, err
}

func (r *GORMStoreRepository) CountGalleryImages(ctx context.Context, storeID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.StoreGalleryImage{}).Where("store_id = ?", storeID).Count(&count).Error
	return count, err
}

func (r *GORMStoreRepository) UpdateGalleryImageSortOrder(ctx context.Context, id uuid.UUID, storeID uuid.UUID, sortOrder int) error {
	return r.db.WithContext(ctx).Model(&models.StoreGalleryImage{}).
		Where("id = ? AND store_id = ?", id, storeID).
		Update("sort_order", sortOrder).Error
}

func (r *GORMStoreRepository) CreateSocialLink(ctx context.Context, link *models.StoreSocialLink) error {
	return r.db.WithContext(ctx).Create(link).Error
}

func (r *GORMStoreRepository) UpdateSocialLink(ctx context.Context, id uuid.UUID, storeID uuid.UUID, linkType models.SocialLinkType, value string, customName *string) error {
	return r.db.WithContext(ctx).Model(&models.StoreSocialLink{}).
		Where("id = ? AND store_id = ?", id, storeID).
		Updates(map[string]any{
			"type":        linkType,
			"value":       value,
			"custom_name": customName,
		}).Error
}

func (r *GORMStoreRepository) DeleteSocialLink(ctx context.Context, id uuid.UUID, storeID uuid.UUID) error {
	return r.db.WithContext(ctx).Where("id = ? AND store_id = ?", id, storeID).Delete(&models.StoreSocialLink{}).Error
}

func (r *GORMStoreRepository) ListSocialLinks(ctx context.Context, storeID uuid.UUID) ([]models.StoreSocialLink, error) {
	var links []models.StoreSocialLink
	err := r.db.WithContext(ctx).
		Where("store_id = ?", storeID).
		Order("created_at ASC").
		Find(&links).Error
	return links, err
}

// Delete soft-deletes a store
func (r *GORMStoreRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.Store{}, "id = ?", id).Error
}

// GetTranslations fetches all translations for a store
func (r *GORMStoreRepository) GetTranslations(ctx context.Context, storeID uuid.UUID) ([]models.StoreTranslation, error) {
	var translations []models.StoreTranslation
	err := r.db.WithContext(ctx).
		Where("store_id = ?", storeID).
		Find(&translations).Error
	return translations, err
}

// OwnerHasStore checks if an owner already has a store
func (r *GORMStoreRepository) OwnerHasStore(ctx context.Context, ownerID uuid.UUID) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.Store{}).
		Where("owner_id = ?", ownerID).
		Count(&count).Error
	return count > 0, err
}

// applyFilters is a helper to apply common filters to a query
func (r *GORMStoreRepository) applyFilters(q *gorm.DB, filter StoreFilter) *gorm.DB {
	if filter.CategoryID != nil {
		q = q.Joins("JOIN store_optional_categories soc_filter ON soc_filter.store_id = stores.id").
			Where(`soc_filter.category_id IN (
				WITH RECURSIVE cat_tree AS (
					SELECT id FROM categories WHERE id = ?
					UNION ALL
					SELECT c.id FROM categories c
					INNER JOIN cat_tree ct ON c.parent_id = ct.id
				) SELECT id FROM cat_tree
			)`, *filter.CategoryID).
			Distinct()
	}
	if filter.CityID != nil {
		q = q.Where("stores.city_id = ?", *filter.CityID)
	}
	if filter.MallID != nil {
		q = q.Where("stores.mall_id = ?", *filter.MallID)
	}
	if filter.CityName != nil && *filter.CityName != "" {
		// Search by city name via city_translations (alias ct_city to avoid conflicts)
		q = q.Joins("JOIN city_translations ct_city ON ct_city.city_id = stores.city_id AND ct_city.field = 'name'").
			Where("ct_city.value ILIKE ?", fmt.Sprintf("%%%s%%", *filter.CityName)).
			Distinct()
	}
	if filter.Status != nil {
		q = q.Where("stores.status = ?", *filter.Status)
	}
	// Filter by zone if provided
	if filter.ZoneID != nil {
		q = q.Where("stores.zone_id = ?", *filter.ZoneID)
	}
	if filter.IsFeatured != nil {
		q = q.Where("stores.is_featured = ?", *filter.IsFeatured)
	}
	if filter.IsOpen != nil {
		q = q.Where("stores.is_open = ?", *filter.IsOpen)
	}
	if filter.Query != nil && *filter.Query != "" {
		// Search in store name/description translations (alias st_q to avoid conflicts)
		q = q.Joins("JOIN store_translations st_q ON st_q.store_id = stores.id AND st_q.lang = ? AND st_q.value ILIKE ?",
			filter.Lang, fmt.Sprintf("%%%s%%", *filter.Query)).
			Distinct()
	}
	if filter.CreatedFrom != nil {
		q = q.Where("stores.created_at >= ?", *filter.CreatedFrom)
	}
	if filter.CreatedTo != nil {
		q = q.Where("stores.created_at < ?", *filter.CreatedTo)
	}
	if filter.DeliveryFeeMax != nil {
		q = q.Where("stores.delivery_fee <= ?", *filter.DeliveryFeeMax)
	}
	if filter.HasImages != nil {
		if *filter.HasImages {
			q = q.Where("stores.logo_url IS NOT NULL AND stores.cover_url IS NOT NULL")
		} else {
			q = q.Where("stores.logo_url IS NULL OR stores.cover_url IS NULL")
		}
	}
	return q
}

// haversineDistance calculates the distance between two points in kilometers
func haversineDistance(lat1, lng1, lat2, lng2 float64) float64 {
	const earthRadiusKM = 6371.0

	// Convert to radians
	lat1Rad := lat1 * 3.14159265359 / 180.0
	lng1Rad := lng1 * 3.14159265359 / 180.0
	lat2Rad := lat2 * 3.14159265359 / 180.0
	lng2Rad := lng2 * 3.14159265359 / 180.0

	// Haversine formula
	dLat := lat2Rad - lat1Rad
	dLng := lng2Rad - lng1Rad

	a := sinApprox(dLat/2)*sinApprox(dLat/2) +
		cosApprox(lat1Rad)*cosApprox(lat2Rad)*
			sinApprox(dLng/2)*sinApprox(dLng/2)

	c := 2 * atanApprox(sqrtApprox(a), sqrtApprox(1-a))

	return earthRadiusKM * c
}

// Simple approximations for trigonometric functions (for performance)
func sinApprox(x float64) float64 {
	// Taylor series approximation: sin(x) ≈ x - x³/6 + x⁵/120
	x2 := x * x
	return x * (1.0 - x2*(1.0/6.0-x2/120.0))
}

func cosApprox(x float64) float64 {
	// Taylor series approximation: cos(x) ≈ 1 - x²/2 + x⁴/24
	x2 := x * x
	return 1.0 - x2*(0.5-x2/24.0)
}

func sqrtApprox(x float64) float64 {
	// Use built-in for now (can be optimized later)
	if x < 0 {
		return 0
	}
	// Newton's method
	z := x
	for range 10 {
		z = (z + x/z) / 2
	}
	return z
}

func atanApprox(y, x float64) float64 {
	// Simple atan2 approximation
	if x == 0 {
		if y > 0 {
			return 3.14159265359 / 2
		}
		return -3.14159265359 / 2
	}
	z := y / x
	// Basic atan approximation: atan(z) ≈ z for small z
	if z > -1 && z < 1 {
		return z
	}
	// For larger values, use series or lookup
	return z / (1 + 0.28*z*z)
}
