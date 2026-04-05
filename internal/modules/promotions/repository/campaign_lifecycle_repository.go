package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/promotions/models"
)

func (r *PromotionsRepository) UpdateCampaignStatus(ctx context.Context, campaignID uuid.UUID, status models.CampaignStatus) error {
	campaign, err := r.GetCampaignByID(ctx, campaignID)
	if err != nil {
		return err
	}
	campaign.Status = status
	return r.UpdateCampaign(ctx, campaign)
}
