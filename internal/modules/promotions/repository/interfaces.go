package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/promotions/models"
)

type CampaignRepository interface {
	CreateCampaign(ctx context.Context, campaign *models.PromotionCampaign) error
	UpdateCampaign(ctx context.Context, campaign *models.PromotionCampaign) error
	GetCampaignByID(ctx context.Context, id uuid.UUID) (*models.PromotionCampaign, error)
	ListActiveCampaigns(ctx context.Context) ([]models.PromotionCampaign, error)
	ListCampaigns(ctx context.Context, filters map[string]interface{}) ([]models.PromotionCampaign, error)
}

type RuleSetRepository interface {
	CreateRuleSet(ctx context.Context, ruleSet *models.PromotionRuleSet) error
	GetRuleSetByCampaignID(ctx context.Context, campaignID uuid.UUID) (*models.PromotionRuleSet, error)
}

type RedemptionRepository interface {
	CreateRedemptionRecord(ctx context.Context, record *models.RedemptionRecord) error
	GetRedemptionsByCampaignID(ctx context.Context, campaignID uuid.UUID) ([]models.RedemptionRecord, error)
}
