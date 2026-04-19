package repository

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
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
func (r *postgresCampaignRepository) GetByIDMinimal(ctx context.Context, id uuid.UUID, storeID *uuid.UUID) (*models.Campaign, error) {
	var campaign models.Campaign
	q := r.buildBaseQuery(ctx, storeID).Preload("Translations").Preload("Codes").Where("id = ?", id)

	if err := q.First(&campaign).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	return &campaign, nil
}

func (r *postgresCampaignRepository) ListMinimal(ctx context.Context, storeID *uuid.UUID, filters map[string]interface{}, offset, limit int) ([]*models.Campaign, int64, error) {
	return r.listInternal(ctx, storeID, filters, offset, limit, false)
}

// Full fetches
func (r *postgresCampaignRepository) GetByIDFull(ctx context.Context, id uuid.UUID, storeID *uuid.UUID) (*models.Campaign, error) {
	var campaign models.Campaign
	q := r.buildBaseQuery(ctx, storeID).
		Preload("Translations").
		Preload("Codes").
		Preload("Items").
		Preload("Admin").
		Where("id = ?", id)

	if err := q.First(&campaign).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	return &campaign, nil
}

func (r *postgresCampaignRepository) ListFull(ctx context.Context, storeID *uuid.UUID, filters map[string]interface{}, offset, limit int) ([]*models.Campaign, int64, error) {
	return r.listInternal(ctx, storeID, filters, offset, limit, true)
}

// Internal reusable List engine
func (r *postgresCampaignRepository) listInternal(ctx context.Context, storeID *uuid.UUID, filters map[string]interface{}, offset, limit int, isFull bool) ([]*models.Campaign, int64, error) {
	var campaigns []*models.Campaign
	var total int64

	q := r.buildBaseQuery(ctx, storeID)

	// --- standard filters ---
	if status, ok := filters["status"].(string); ok && status != "" {
		q = q.Where("status = ?", status)
	}
	if name, ok := filters["name"].(string); ok && name != "" {
		searchTerm := "%" + strings.ToLower(name) + "%"
		q = q.Where("id IN (?)", r.db.Model(&models.CampaignTranslation{}).
			Select("DISTINCT campaign_id").
			Where("field = ? AND LOWER(value) LIKE ?", "name", searchTerm))
	}

	// --- date range filters ---
	if startDate, ok := filters["start_date"].(string); ok && startDate != "" {
		q = q.Where("starts_at >= ?", startDate)
	}
	if endDate, ok := filters["end_date"].(string); ok && endDate != "" {
		q = q.Where("ends_at <= ?", endDate)
	}

	// --- promotion type filters ---

	// free_shipping: shipping_discount_value > 0 and item discount_value == 0
	if freeShipping, ok := filters["free_shipping"].(bool); ok && freeShipping {
		q = q.Where("shipping_discount_value > 0 AND discount_value = 0")
	}

	// item_discount: campaigns that apply a discount on items (discount_value > 0)
	if itemDiscount, ok := filters["item_discount"].(bool); ok && itemDiscount {
		q = q.Where("discount_value > 0")
	}

	// is_percentage: whether the discount is percentage-based (applies to whichever type is active)
	if isPercentage, ok := filters["is_percentage"].(bool); ok {
		q = q.Where("is_discount_percentage = ? OR is_shipping_percentage = ?", isPercentage, isPercentage)
	}

	// --- ownership filters ---

	// admin_created: owner_id IS NULL (campaign was created by an admin, not a store owner)
	if adminCreated, ok := filters["admin_created"].(bool); ok && adminCreated {
		q = q.Where("owner_id IS NULL")
	}

	// owner_id: filter campaigns belonging to a specific store owner
	if ownerID, ok := filters["owner_id"].(uuid.UUID); ok && ownerID != uuid.Nil {
		q = q.Where("owner_id = ?", ownerID)
	}

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if limit > 0 {
		q = q.Limit(limit).Offset(offset)
	}

	q = q.Preload("Translations").Preload("Codes")
	if isFull {
		q = q.Preload("Items").Preload("Admin")
	}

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

func (r *postgresCampaignRepository) ListByStoreIDDiscovery(ctx context.Context, storeID uuid.UUID, offset, limit int) ([]*models.Campaign, int64, error) {
	var campaigns []*models.Campaign
	var total int64

	q := r.buildDiscoveryQuery(ctx).Where("store_id = ?", storeID)

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := q.Limit(limit).Offset(offset).
		Preload("Translations").
		Preload("Codes").
		Find(&campaigns).Error; err != nil {
		return nil, 0, err
	}

	return campaigns, total, nil
}

func (r *postgresCampaignRepository) ListByCityIDDiscovery(ctx context.Context, cityID uuid.UUID, offset, limit int) ([]*models.Campaign, int64, error) {
	var campaigns []*models.Campaign
	var total int64

	// Join with stores to filter by city_id
	q := r.buildDiscoveryQuery(ctx).
		Joins("INNER JOIN stores ON campaigns.store_id = stores.id").
		Where("stores.city_id = ?", cityID)

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := q.Limit(limit).Offset(offset).
		Order("campaigns.starts_at DESC").
		Preload("Translations").
		Preload("Codes").
		Find(&campaigns).Error; err != nil {
		return nil, 0, err
	}

	return campaigns, total, nil
}
