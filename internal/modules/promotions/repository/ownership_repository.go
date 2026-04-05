package repository

import (
	"context"

	"github.com/robaa12/goorder-backend/internal/modules/promotions/models"
)

func (r *PromotionsRepository) ListCampaignsByOwnership(ctx context.Context, ownerType models.OwnerType, ownerID *string) ([]models.PromotionCampaign, error) {
	q := r.db.WithContext(ctx).Model(&models.PromotionCampaign{}).Where("owner_type = ?", ownerType)
	if ownerID != nil {
		q = q.Where("owner_id = ?", *ownerID)
	}
	var campaigns []models.PromotionCampaign
	if err := q.Order("created_at desc").Find(&campaigns).Error; err != nil {
		return nil, err
	}
	return campaigns, nil
}
