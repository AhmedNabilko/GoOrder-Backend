package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/robaa12/goorder-backend/internal/modules/offers/models"
)

type OfferUsageRepository interface {
	CountByOfferID(ctx context.Context, offerID uuid.UUID) (int64, error)
	CreateWithTx(ctx context.Context, tx *gorm.DB, usage *models.OfferUsage) error
}

type GORMOfferUsageRepository struct {
	db *gorm.DB
}

func NewOfferUsageRepository(db *gorm.DB) OfferUsageRepository {
	return &GORMOfferUsageRepository{db: db}
}

func (r *GORMOfferUsageRepository) CountByOfferID(ctx context.Context, offerID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.OfferUsage{}).
		Where("offer_id = ? AND deleted_at IS NULL", offerID).
		Count(&count).
		Error
	return count, err
}

func (r *GORMOfferUsageRepository) CreateWithTx(ctx context.Context, tx *gorm.DB, usage *models.OfferUsage) error {
	return tx.WithContext(ctx).Create(usage).Error
}
