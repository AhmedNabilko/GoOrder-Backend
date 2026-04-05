package service

import (
	"context"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/promotions/models"
	"github.com/robaa12/goorder-backend/internal/modules/promotions/repository"
)

type PromotionsService interface {
	CreateCampaign(ctx context.Context, campaign *models.PromotionCampaign) error
	ActivateCampaign(ctx context.Context, campaignID uuid.UUID) error
	PauseCampaign(ctx context.Context, campaignID uuid.UUID) error
	RetireCampaign(ctx context.Context, campaignID uuid.UUID) error
	GetCampaign(ctx context.Context, campaignID uuid.UUID) (*models.PromotionCampaign, error)
}

type promotionsService struct {
	repo repository.CampaignRepository
}

func NewPromotionsService(repo repository.CampaignRepository) PromotionsService {
	return &promotionsService{repo: repo}
}

func (s *promotionsService) CreateCampaign(ctx context.Context, campaign *models.PromotionCampaign) error {
	if campaign.Name == "" {
		return apperrors.BadRequest("Campaign name is required", nil)
	}
	if campaign.OwnerType == models.OwnerTypeSystemAdmin && campaign.ScopeType != models.ScopeTypeApplicationWide {
		return apperrors.BadRequest("System admin campaigns must be application-wide", nil)
	}
	if campaign.OwnerType == models.OwnerTypeStoreOwner && campaign.ScopeType != models.ScopeTypeStoreScoped {
		return apperrors.BadRequest("Store owner campaigns must be store-scoped", nil)
	}
	return s.repo.CreateCampaign(ctx, campaign)
}

func (s *promotionsService) ActivateCampaign(ctx context.Context, campaignID uuid.UUID) error {
	campaign, err := s.repo.GetCampaignByID(ctx, campaignID)
	if err != nil {
		return apperrors.NotFound("Campaign not found", err)
	}
	if campaign.Status != models.CampaignStatusDraft && campaign.Status != models.CampaignStatusPaused {
		return apperrors.BadRequest("Campaign cannot be activated from current state", nil)
	}
	campaign.Status = models.CampaignStatusActive
	return s.repo.UpdateCampaign(ctx, campaign)
}

func (s *promotionsService) PauseCampaign(ctx context.Context, campaignID uuid.UUID) error {
	campaign, err := s.repo.GetCampaignByID(ctx, campaignID)
	if err != nil {
		return apperrors.NotFound("Campaign not found", err)
	}
	if campaign.Status != models.CampaignStatusActive {
		return apperrors.BadRequest("Only active campaigns can be paused", nil)
	}
	campaign.Status = models.CampaignStatusPaused
	return s.repo.UpdateCampaign(ctx, campaign)
}

func (s *promotionsService) RetireCampaign(ctx context.Context, campaignID uuid.UUID) error {
	campaign, err := s.repo.GetCampaignByID(ctx, campaignID)
	if err != nil {
		return apperrors.NotFound("Campaign not found", err)
	}
	if campaign.Status == models.CampaignStatusRetired {
		return nil
	}
	campaign.Status = models.CampaignStatusRetired
	return s.repo.UpdateCampaign(ctx, campaign)
}

func (s *promotionsService) GetCampaign(ctx context.Context, campaignID uuid.UUID) (*models.PromotionCampaign, error) {
	campaign, err := s.repo.GetCampaignByID(ctx, campaignID)
	if err != nil {
		return nil, apperrors.NotFound("Campaign not found", err)
	}
	return campaign, nil
}
