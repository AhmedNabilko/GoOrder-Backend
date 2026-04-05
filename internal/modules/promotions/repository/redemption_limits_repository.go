package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/promotions/models"
	"gorm.io/gorm"
)

func (r *PromotionsRepository) TryConsumeCampaignCap(ctx context.Context, campaignID uuid.UUID) (bool, error) {
	result := r.db.WithContext(ctx).Model(&models.PromotionCampaign{}).
		Where("id = ?", campaignID).
		Where("global_usage_limit IS NULL OR redeemed_count < global_usage_limit").
		UpdateColumn("redeemed_count", gorm.Expr("redeemed_count + ?", 1))
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}
