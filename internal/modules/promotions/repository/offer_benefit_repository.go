package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/promotions/models"
	"gorm.io/gorm"
)

// OfferBenefitRepository handles database operations for offer benefits
type OfferBenefitRepository interface {
	Create(ctx context.Context, benefit *models.OfferBenefit) error
	GetByCampaignID(ctx context.Context, campaignID uuid.UUID) (*models.OfferBenefit, error)
	Update(ctx context.Context, benefit *models.OfferBenefit) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type offerBenefitRepository struct {
	db *gorm.DB
}

func NewOfferBenefitRepository(db *gorm.DB) OfferBenefitRepository {
	return &offerBenefitRepository{db: db}
}

func (r *offerBenefitRepository) Create(ctx context.Context, benefit *models.OfferBenefit) error {
	return r.db.WithContext(ctx).Create(benefit).Error
}

func (r *offerBenefitRepository) GetByCampaignID(ctx context.Context, campaignID uuid.UUID) (*models.OfferBenefit, error) {
	var benefit models.OfferBenefit
	err := r.db.WithContext(ctx).
		Where("campaign_id = ?", campaignID).
		Where("deleted_at IS NULL").
		First(&benefit).Error
	if err != nil {
		return nil, err
	}
	return &benefit, nil
}

func (r *offerBenefitRepository) Update(ctx context.Context, benefit *models.OfferBenefit) error {
	return r.db.WithContext(ctx).Save(benefit).Error
}

func (r *offerBenefitRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.OfferBenefit{}, id).Error
}
