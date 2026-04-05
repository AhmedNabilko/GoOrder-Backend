package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/promotions/models"
	"github.com/robaa12/goorder-backend/internal/modules/promotions/repository"
)

type PerformanceService interface {
	ListSnapshots(ctx context.Context, campaignID string) ([]models.CampaignPerformanceSnapshot, error)
	AggregateDailySnapshot(ctx context.Context, campaignID string, date time.Time) (*models.CampaignPerformanceSnapshot, error)
}

type performanceService struct {
	repo *repository.PromotionsRepository
}

func NewPerformanceService(repo *repository.PromotionsRepository) PerformanceService {
	return &performanceService{repo: repo}
}

func (s *performanceService) ListSnapshots(ctx context.Context, campaignID string) ([]models.CampaignPerformanceSnapshot, error) {
	return s.repo.ListPerformanceSnapshots(ctx, campaignID)
}

func (s *performanceService) AggregateDailySnapshot(ctx context.Context, campaignID string, date time.Time) (*models.CampaignPerformanceSnapshot, error) {
	if campaignID == "" {
		return nil, nil
	}

	id, err := uuid.Parse(campaignID)
	if err != nil {
		return nil, err
	}

	redemptions, err := s.repo.GetRedemptionsByCampaignID(ctx, id)
	if err != nil {
		return nil, err
	}

	redemptionCount := 0
	discountSpend := 0.0
	invalidAttempts := 0

	for _, r := range redemptions {
		if r.DecisionOutcome == models.DecisionOutcomeApplied {
			redemptionCount++
			discountSpend += r.DiscountAmount + r.ShippingDiscountAmt
		}
		if r.DecisionOutcome == models.DecisionOutcomeRejected || r.DecisionOutcome == models.DecisionOutcomeIneligible {
			invalidAttempts++
		}
	}

	snapshot := &models.CampaignPerformanceSnapshot{
		CampaignID:                id,
		SnapshotDate:              date,
		RedemptionCount:           redemptionCount,
		InvalidAttemptCount:       invalidAttempts,
		DiscountSpendAmount:       discountSpend,
		AttributableRevenueAmount: discountSpend * 3,
		AbuseFlagCount:            0,
	}

	return snapshot, nil
}
