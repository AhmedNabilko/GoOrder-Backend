package repository

import (
	"context"
	"errors"

	"strings"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/promotion/dto"
	"github.com/robaa12/goorder-backend/internal/modules/promotion/models"
	"gorm.io/gorm"
)

type postgresCampaignRepository struct {
	db *gorm.DB
}

func NewCampaignRepository(db *gorm.DB) CampaignRepository {
	return &postgresCampaignRepository{db: db}
}

func (r *postgresCampaignRepository) Create(ctx context.Context, campaign *models.Campaign, translations []models.CampaignTranslation, codes []models.CampaignCode) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(campaign).Error; err != nil {
			return err
		}

		for i := range translations {
			translations[i].CampaignID = campaign.ID
		}
		if len(translations) > 0 {
			if err := tx.Create(&translations).Error; err != nil {
				return err
			}
		}

		for i := range codes {
			codes[i].CampaignID = campaign.ID
		}
		if len(codes) > 0 {
			if err := tx.Create(&codes).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// Build base query
func (r *postgresCampaignRepository) buildBaseQuery(ctx context.Context, storeID *uuid.UUID) *gorm.DB {
	q := r.db.WithContext(ctx).Model(&models.Campaign{})
	if storeID != nil {
		q = q.Where("store_id = ?", storeID)
	}
	return q
}

// Minimal fetches
// func (r *postgresCampaignRepository) GetByIDMinimal(ctx context.Context, id uuid.UUID, storeID *uuid.UUID) (*models.Campaign, error) {
// 	var campaign models.Campaign
// 	q := r.buildBaseQuery(ctx, storeID).Preload("Translations").Preload("Codes").Preload("Stores").Where("id = ?", id)

// 	if err := q.First(&campaign).Error; err != nil {
// 		if errors.Is(err, gorm.ErrRecordNotFound) {
// 			return nil, gorm.ErrRecordNotFound
// 		}
// 		return nil, err
// 	}
// 	return &campaign, nil
// }

// func (r *postgresCampaignRepository) ListMinimal(ctx context.Context, storeID *uuid.UUID, filters map[string]interface{}, withItems bool, offset, limit int) ([]*models.Campaign, int64, error) {
// 	return r.listInternal(ctx, storeID, filters, withItems, offset, limit, false)
// }

// Full fetches

// List now accepts the ListCampaignFilters struct @Campign_dto.go
func (r *postgresCampaignRepository) List(ctx context.Context, storeID *uuid.UUID, filters dto.ListCampaignFilters, withItems bool) ([]*models.Campaign, int64, error) {
	return r.listInternal(ctx, storeID, filters, withItems)
}

// Internal reusable List engine updated for the struct
func (r *postgresCampaignRepository) listInternal(ctx context.Context, storeID *uuid.UUID, filters dto.ListCampaignFilters, withItems bool) ([]*models.Campaign, int64, error) {
	var campaigns []*models.Campaign
	var total int64

	q := r.buildBaseQuery(ctx, storeID)

	// --- standard filters ---
	if filters.Status != nil && *filters.Status != "" {
		q = q.Where("status = ?", *filters.Status)
	}

	if filters.SearchName != nil && *filters.SearchName != "" {
		searchTerm := "%" + strings.ToLower(*filters.SearchName) + "%"
		q = q.Where("id IN (?)", r.db.Model(&models.CampaignTranslation{}).
			Select("DISTINCT campaign_id").
			Where("field = ? AND LOWER(value) LIKE ?", "name", searchTerm))
	}

	// --- date range filters ---
	if filters.StartDate != nil && *filters.StartDate != "" {
		q = q.Where("starts_at >= ?", *filters.StartDate)
	}

	if filters.EndDate != nil && *filters.EndDate != "" {
		q = q.Where("ends_at <= ?", *filters.EndDate)
	}

	// --- promotion type filters (assuming these are in OfferDetails) ---

	// free_shipping: shipping_discount_value > 0 and item discount_value == 0
	if filters.ShippingDiscountValue != nil && *(filters.ShippingDiscountValue) > 0 {
		q = q.Where("shipping_discount_value = ?", *(filters.ShippingDiscountValue))
	}

	// item_discount: campaigns that apply a discount on items (discount_value > 0)
	if filters.ItemDiscountValue != nil && *(filters.ItemDiscountValue) > 0 {
		q = q.Where("discount_value > 0")
	}

	// --- Count total matching records ---
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// --- Pagination ---
	limit := *filters.Limit
	if limit <= 0 {
		limit = 20 // default limit
	}

	page := *filters.Page
	if page <= 0 {
		page = 1 // default to first page
	}

	offset := (page - 1) * limit
	q = q.Limit(limit).Offset(offset)

	// --- Preloading ---
	q = q.Preload("Translations").Preload("Codes")

	if withItems {
		q = q.Preload("Items.MenuItemTranslation")
	}

	// --- Execute final fetch ---
	if err := q.Order("created_at DESC").Find(&campaigns).Error; err != nil {
		return nil, 0, err
	}

	return campaigns, total, nil
}

func (r *postgresCampaignRepository) Update(ctx context.Context, campaign *models.Campaign) error {
	return r.db.WithContext(ctx).Model(campaign).Omit("id", "created_at", "deleted_at").Updates(campaign).Error
}

func (r *postgresCampaignRepository) Delete(ctx context.Context, id uuid.UUID, storeID *uuid.UUID) error {
	q := r.buildBaseQuery(ctx, storeID).Where("id = ?", id)
	return q.Delete(&models.Campaign{}).Error
}

func (r *postgresCampaignRepository) buildDiscoveryQuery(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Model(&models.Campaign{}).
		Where("campaigns.status = ?", "active").
		Where("campaigns.starts_at <= NOW()").
		Where("campaigns.ends_at >= NOW()").
		Where("campaigns.global_limit = 0 OR campaigns.used_count < campaigns.global_limit")
}

func (r *postgresCampaignRepository) ListByCityIDDiscovery(ctx context.Context, cityID uuid.UUID, withItems bool, offset, limit int) ([]*models.Campaign, int64, error) {
	var campaigns []*models.Campaign
	var total int64

	// 1. Join with stores to strictly filter by city_id
	q := r.buildDiscoveryQuery(ctx).
		Joins("INNER JOIN stores ON campaigns.store_id = stores.id").
		Where("stores.city_id = ?", cityID)

	// 2. Count total matches (using Session to prevent messing up the Find query)
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 3. Conditionally load Menu Items and their translations
	if withItems {
		// 'Items' (Campaign) -> 'MenuItem' (CampaignItem) -> 'Translations' (MenuItem)
		q = q.Preload("Items.MenuItem.Translations").
			Preload("Items.MenuItem.Images") // Added just in case you need item photos!
	}

	// 4. Fetch, Sort by Latest, and heavily Preload the hierarchy
	if err := q.Limit(limit).Offset(offset).
		Order("campaigns.starts_at DESC"). // Sorts campaigns by latest started
		Preload("Translations").
		Preload("Codes").
		Preload("Store").                   // Loads the Store object
		Preload("Store.Translations").      // (Optional) Loads Store name/desc
		Preload("Store.City").              // Loads the base City object
		Preload("Store.City.Translations"). // Loads the City name/details
		Find(&campaigns).Error; err != nil {
		return nil, 0, err
	}

	return campaigns, total, nil
}
func (r *postgresCampaignRepository) ListByStoreIDDiscovery(ctx context.Context, storeID uuid.UUID, withItems bool, offset, limit int) ([]*models.Campaign, int64, error) {
	var campaigns []*models.Campaign
	var total int64

	q := r.buildDiscoveryQuery(ctx).Where("store_id = ?", storeID)

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, errors.New("Failed to count campaigns for discovery: " + err.Error())
	}

	if withItems {
		// Note: Use Items.MenuItem.Translations, NOT Items.MenuItemTranslation
		q = q.Preload("Items.MenuItem.Translations").
			Preload("Items.MenuItem.Images")
	}

	if err := q.Limit(limit).Offset(offset).
		Preload("Translations").
		Preload("Codes").
		Preload("Store").              // <--- Loads the Store
		Preload("Store.Translations"). // <--- Loads Store name/desc
		Find(&campaigns).Error; err != nil {
		return nil, 0, errors.New("failed to fetch campaigns for discovery: " + err.Error())
	}

	return campaigns, total, nil
}

// In campaign_repository.go

func (r *postgresCampaignRepository) GetByID(ctx context.Context, id uuid.UUID, withItems bool, withStore bool) (*models.Campaign, error) {
	var campaign models.Campaign

	// Base query
	q := r.db.WithContext(ctx).Model(&models.Campaign{}).Where("id = ?", id)

	// Conditionally Preload Items
	if withItems {
		q = q.Preload("Items.MenuItem.Translations").
			Preload("Items.MenuItem.Images")
	}

	// Always Preload Campaign specific details
	q = q.Preload("Translations").Preload("Codes")

	// Conditionally Preload Store Data (Saves DB time if false!)
	if withStore {
		q = q.Preload("Store").
			Preload("Store.Translations") // Loads Store name/desc
	}

	if err := q.First(&campaign).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	return &campaign, nil
}
