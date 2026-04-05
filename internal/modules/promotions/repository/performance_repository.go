package repository

import (
	"context"

	"github.com/robaa12/goorder-backend/internal/modules/promotions/models"
)

func (r *PromotionsRepository) ListPerformanceSnapshots(ctx context.Context, campaignID string) ([]models.CampaignPerformanceSnapshot, error) {
	var snapshots []models.CampaignPerformanceSnapshot
	q := r.db.WithContext(ctx).Model(&models.CampaignPerformanceSnapshot{})
	if campaignID != "" {
		q = q.Where("campaign_id = ?", campaignID)
	}
	if err := q.Order("date desc").Find(&snapshots).Error; err != nil {
		return nil, err
	}
	return snapshots, nil
}
