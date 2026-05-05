package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/offers/models"
	"gorm.io/gorm"
)

type DiscountProductRepository interface {
	CreateWithTx(ctx context.Context, tx *gorm.DB, item *models.DiscountProduct) error
	GetByOfferID(ctx context.Context, offerID uuid.UUID) ([]models.DiscountProduct, error)
}

type GORMDiscountProductRepository struct {
	db *gorm.DB
}

func NewDiscountProductRepository(db *gorm.DB) DiscountProductRepository {
	return &GORMDiscountProductRepository{db: db}
}

func (r *GORMDiscountProductRepository) CreateWithTx(ctx context.Context, tx *gorm.DB, item *models.DiscountProduct) error {
	return tx.WithContext(ctx).Create(item).Error
}

func (r *GORMDiscountProductRepository) GetByOfferID(ctx context.Context, offerID uuid.UUID) ([]models.DiscountProduct, error) {
	var items []models.DiscountProduct
	err := r.db.WithContext(ctx).
		Where("offer_id = ? AND deleted_at IS NULL", offerID).
		Order("created_at ASC").
		Find(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}
