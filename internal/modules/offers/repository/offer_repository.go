package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/robaa12/goorder-backend/internal/modules/offers/models"
)

type OfferRepository interface {
	Create(ctx context.Context, offer *models.Offer) error
	CreateWithTx(ctx context.Context, tx *gorm.DB, offer *models.Offer) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Offer, error)
	GetByIDWithDetails(ctx context.Context, id uuid.UUID) (*models.Offer, error)
	GetActiveByID(ctx context.Context, id uuid.UUID) (*models.Offer, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status string) error
	Delete(ctx context.Context, id uuid.UUID) error
	FindAll(ctx context.Context, filter OfferFilter) ([]models.Offer, int64, error)
	FindActivePublic(ctx context.Context, filter PublicOfferFilter) ([]models.Offer, int64, error)
	FindActiveDiscountOffersForMenuItems(ctx context.Context, storeID uuid.UUID, menuItemIDs []uuid.UUID) ([]models.Offer, error)
	GetDB() *gorm.DB
}

type OfferFilter struct {
	StoreID      *uuid.UUID
	Type         *string
	DiscountType *string
	Status       *string
	Page         int
	Limit        int
	SortBy       string
	SortDir      string
}

type PublicOfferFilter struct {
	StoreID      *uuid.UUID
	Type         *string
	DiscountType *string
	Page         int
	PageSize     int
	SortBy       string
	SortDir      string
}

type GORMOfferRepository struct {
	db *gorm.DB
}

func NewOfferRepository(db *gorm.DB) OfferRepository {
	return &GORMOfferRepository{db: db}
}

func (r *GORMOfferRepository) GetDB() *gorm.DB {
	return r.db
}

func (r *GORMOfferRepository) Create(ctx context.Context, offer *models.Offer) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return r.CreateWithTx(ctx, tx, offer)
	})
}

func (r *GORMOfferRepository) CreateWithTx(ctx context.Context, tx *gorm.DB, offer *models.Offer) error {
	if err := tx.WithContext(ctx).Create(offer).Error; err != nil {
		return err
	}

	if len(offer.Translations) == 0 {
		return nil
	}

	for i := range offer.Translations {
		offer.Translations[i].OfferID = offer.ID
	}

	return tx.WithContext(ctx).Omit("ID").Create(&offer.Translations).Error
}

func (r *GORMOfferRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Offer, error) {
	var offer models.Offer
	err := r.db.WithContext(ctx).
		Preload("Store").Preload("BundleItems").First(&offer, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	return &offer, nil
}

func (r *GORMOfferRepository) GetByIDWithDetails(ctx context.Context, id uuid.UUID) (*models.Offer, error) {
	var offer models.Offer
	err := r.db.WithContext(ctx).
		Preload("Store").
		Preload("Translations").
		Preload("Store.Translations").
		Preload("BundleItems").
		Preload("DiscountProducts").
		Preload("CupondeCode").
		First(&offer, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	return &offer, nil
}

func (r *GORMOfferRepository) GetActiveByID(ctx context.Context, id uuid.UUID) (*models.Offer, error) {
	now := time.Now().UTC()

	var offer models.Offer
	err := r.db.WithContext(ctx).
		Preload("Store").
		Preload("Translations").
		Preload("Store.Translations").
		Preload("BundleItems").
		Preload("DiscountProducts").
		Preload("CupondeCode").
		Where("id = ?", id).
		Where("status = ?", "active").
		Where("start_at <= ?", now).
		Where("end_at IS NULL OR end_at > ?", now).
		First(&offer).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}

	return &offer, nil
}

func (r *GORMOfferRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	return r.db.WithContext(ctx).
		Model(&models.Offer{}).
		Where("id = ?", id).
		Update("status", status).
		Error
}

func (r *GORMOfferRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.Offer{}, id).Error
}

func (r *GORMOfferRepository) FindAll(ctx context.Context, filter OfferFilter) ([]models.Offer, int64, error) {
	q := r.db.WithContext(ctx).Model(&models.Offer{})

	if filter.StoreID != nil {
		q = q.Where("store_id = ?", *filter.StoreID)
	}
	if filter.Type != nil {
		q = q.Where("type = ?", *filter.Type)
	}
	if filter.DiscountType != nil {
		q = q.Where("discount_type = ?", *filter.DiscountType)
	}
	if filter.Status != nil {
		q = q.Where("status = ?", *filter.Status)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit > 0 {
		offset := (filter.Page - 1) * filter.Limit
		q = q.Offset(offset).Limit(filter.Limit)
	}

	q = q.Preload("CupondeCode")

	q = q.Preload("Translations").Preload("Store.Translations")

	// Apply sorting
	sortField := "created_at"
	sortDir := "DESC"
	if filter.SortBy != "" {
		allowed := map[string]bool{"created_at": true, "type": true, "status": true, "discount_type": true}
		if allowed[filter.SortBy] {
			sortField = filter.SortBy
			if filter.SortDir == "asc" || filter.SortDir == "ASC" {
				sortDir = "ASC"
			}
		}
	}
	q = q.Order(sortField + " " + sortDir)

	var offers []models.Offer
	if err := q.Find(&offers).Error; err != nil {
		return nil, 0, err
	}

	return offers, total, nil
}

func (r *GORMOfferRepository) FindActivePublic(ctx context.Context, filter PublicOfferFilter) ([]models.Offer, int64, error) {
	now := time.Now().UTC()

	q := r.db.WithContext(ctx).Model(&models.Offer{})
	q = q.Where("status = ?", "active").
		Where("start_at <= ?", now).
		Where("end_at IS NULL OR end_at > ?", now)

	if filter.StoreID != nil {
		q = q.Where("store_id = ?", *filter.StoreID)
	}
	if filter.Type != nil {
		q = q.Where("type = ?", *filter.Type)
	}
	if filter.DiscountType != nil {
		q = q.Where("discount_type = ?", *filter.DiscountType)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize > 0 {
		offset := (filter.Page - 1) * filter.PageSize
		q = q.Offset(offset).Limit(filter.PageSize)
	}

	q = q.Preload("CupondeCode").
		Preload("Translations").
		Preload("Store.Translations").
		Preload("BundleItems").
		Preload("DiscountProducts")

	// Apply sorting
	sortField := "created_at"
	sortDir := "DESC"
	if filter.SortBy != "" {
		allowed := map[string]bool{"created_at": true, "type": true, "discount_type": true}
		if allowed[filter.SortBy] {
			sortField = filter.SortBy
			if filter.SortDir == "asc" || filter.SortDir == "ASC" {
				sortDir = "ASC"
			}
		}
	}
	q = q.Order(sortField + " " + sortDir)

	var offers []models.Offer
	if err := q.Find(&offers).Error; err != nil {
		return nil, 0, err
	}

	return offers, total, nil
}

func (r *GORMOfferRepository) FindActiveDiscountOffersForMenuItems(ctx context.Context, storeID uuid.UUID, menuItemIDs []uuid.UUID) ([]models.Offer, error) {
	if len(menuItemIDs) == 0 {
		return []models.Offer{}, nil
	}

	now := time.Now().UTC()
	offers := make([]models.Offer, 0)
	err := r.db.WithContext(ctx).
		Model(&models.Offer{}).
		Where("store_id = ?", storeID).
		Where("type = ?", models.OfferTypeDiscount).
		Where("status = ?", "active").
		Where("start_at <= ?", now).
		Where("end_at IS NULL OR end_at > ?", now).
		Preload("DiscountProducts", "menu_item_id IN ?", menuItemIDs).
		Find(&offers).Error
	if err != nil {
		return nil, err
	}

	filtered := make([]models.Offer, 0, len(offers))
	for i := range offers {
		if len(offers[i].DiscountProducts) > 0 {
			filtered = append(filtered, offers[i])
		}
	}

	return filtered, nil
}
