package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/promotions/models"
	"gorm.io/gorm"
)

// BundleRepository handles database operations for bundles
type BundleRepository interface {
	Create(ctx context.Context, bundle *models.BundleDefinition) error
	GetByCampaignID(ctx context.Context, campaignID uuid.UUID) (*models.BundleDefinition, error)
	GetByCampaignIDWithItems(ctx context.Context, campaignID uuid.UUID) (*models.BundleDefinition, error)
	Update(ctx context.Context, bundle *models.BundleDefinition) error
	Delete(ctx context.Context, id uuid.UUID) error
	CreateItems(ctx context.Context, items []models.BundleItem) error
	GetItemsByBundleID(ctx context.Context, bundleID uuid.UUID) ([]models.BundleItem, error)
	DeleteItemsByBundleID(ctx context.Context, bundleID uuid.UUID) error
}

type bundleRepository struct {
	db *gorm.DB
}

func NewBundleRepository(db *gorm.DB) BundleRepository {
	return &bundleRepository{db: db}
}

func (r *bundleRepository) Create(ctx context.Context, bundle *models.BundleDefinition) error {
	return r.db.WithContext(ctx).Create(bundle).Error
}

func (r *bundleRepository) GetByCampaignID(ctx context.Context, campaignID uuid.UUID) (*models.BundleDefinition, error) {
	var bundle models.BundleDefinition
	err := r.db.WithContext(ctx).
		Where("campaign_id = ?", campaignID).
		Where("deleted_at IS NULL").
		First(&bundle).Error
	if err != nil {
		return nil, err
	}
	return &bundle, nil
}

func (r *bundleRepository) GetByCampaignIDWithItems(ctx context.Context, campaignID uuid.UUID) (*models.BundleDefinition, error) {
	var bundle models.BundleDefinition
	err := r.db.WithContext(ctx).
		Preload("Items", "deleted_at IS NULL").
		Where("campaign_id = ?", campaignID).
		Where("deleted_at IS NULL").
		First(&bundle).Error
	if err != nil {
		return nil, err
	}
	return &bundle, nil
}

func (r *bundleRepository) Update(ctx context.Context, bundle *models.BundleDefinition) error {
	return r.db.WithContext(ctx).Save(bundle).Error
}

func (r *bundleRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.BundleDefinition{}, id).Error
}

func (r *bundleRepository) CreateItems(ctx context.Context, items []models.BundleItem) error {
	if len(items) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&items).Error
}

func (r *bundleRepository) GetItemsByBundleID(ctx context.Context, bundleID uuid.UUID) ([]models.BundleItem, error) {
	var items []models.BundleItem
	err := r.db.WithContext(ctx).
		Where("bundle_id = ?", bundleID).
		Where("deleted_at IS NULL").
		Find(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}

func (r *bundleRepository) DeleteItemsByBundleID(ctx context.Context, bundleID uuid.UUID) error {
	return r.db.WithContext(ctx).
		Where("bundle_id = ?", bundleID).
		Delete(&models.BundleItem{}).Error
}
