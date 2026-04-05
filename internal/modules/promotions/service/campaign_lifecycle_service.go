package service

import (
	"context"

	"github.com/google/uuid"
)

type CampaignLifecycleService interface {
	Activate(ctx context.Context, campaignID uuid.UUID) error
	Pause(ctx context.Context, campaignID uuid.UUID) error
	Retire(ctx context.Context, campaignID uuid.UUID) error
}

type campaignLifecycleService struct {
	core PromotionsService
}

func NewCampaignLifecycleService(core PromotionsService) CampaignLifecycleService {
	return &campaignLifecycleService{core: core}
}

func (s *campaignLifecycleService) Activate(ctx context.Context, campaignID uuid.UUID) error {
	return s.core.ActivateCampaign(ctx, campaignID)
}

func (s *campaignLifecycleService) Pause(ctx context.Context, campaignID uuid.UUID) error {
	return s.core.PauseCampaign(ctx, campaignID)
}

func (s *campaignLifecycleService) Retire(ctx context.Context, campaignID uuid.UUID) error {
	return s.core.RetireCampaign(ctx, campaignID)
}
