package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/offers/models"
	"gorm.io/gorm"
)

type BundleItemRepository interface {
	CreateWithTx(ctx context.Context, tx *gorm.DB, item *models.BundleItem) error
	GetByOfferID(ctx context.Context, offerID uuid.UUID) ([]models.BundleItem, error)
}

type GORMBundleItemRepository struct {
	db *gorm.DB
}

func NewBundleItemRepository(db *gorm.DB) BundleItemRepository {
	return &GORMBundleItemRepository{db: db}
}

func (r *GORMBundleItemRepository) CreateWithTx(ctx context.Context, tx *gorm.DB, item *models.BundleItem) error {
	return tx.WithContext(ctx).Create(item).Error
}

func (r *GORMBundleItemRepository) GetByOfferID(ctx context.Context, offerID uuid.UUID) ([]models.BundleItem, error) {
	var items []models.BundleItem
	err := r.db.WithContext(ctx).
		Where("offer_id = ? AND deleted_at IS NULL", offerID).
		Order("created_at ASC").
		Find(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}
