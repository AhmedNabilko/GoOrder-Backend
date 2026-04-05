package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/promotions/dto"
	"github.com/robaa12/goorder-backend/internal/modules/promotions/models"
	"github.com/robaa12/goorder-backend/internal/modules/promotions/repository"
)

type RedemptionCommitService interface {
	Commit(ctx context.Context, req *dto.CommitRedemptionRequest) (*dto.CommitRedemptionResponse, error)
}

type redemptionCommitService struct {
	campaignRepo   repository.CampaignRepository
	redemptionRepo repository.RedemptionRepository
	voucherRepo    repository.VoucherRepository
}

func NewRedemptionCommitService(
	campaignRepo repository.CampaignRepository,
	redemptionRepo repository.RedemptionRepository,
	voucherRepo repository.VoucherRepository,
) RedemptionCommitService {
	return &redemptionCommitService{
		campaignRepo:   campaignRepo,
		redemptionRepo: redemptionRepo,
		voucherRepo:    voucherRepo,
	}
}

func (s *redemptionCommitService) Commit(ctx context.Context, req *dto.CommitRedemptionRequest) (*dto.CommitRedemptionResponse, error) {
	if len(req.AppliedCampaignIDs) == 0 {
		return nil, apperrors.BadRequest("No applied campaigns to commit", nil)
	}

	orderID, err := uuid.Parse(req.OrderID)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid order ID", err)
	}
	customerID, err := uuid.Parse(req.CustomerID)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid customer ID", err)
	}
	storeID, err := uuid.Parse(req.StoreID)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid store ID", err)
	}

	committed := 0
	for _, campaignIDStr := range req.AppliedCampaignIDs {
		campaignID, parseErr := uuid.Parse(campaignIDStr)
		if parseErr != nil {
			return nil, apperrors.BadRequest("Invalid campaign ID", parseErr)
		}

		campaign, getErr := s.campaignRepo.GetCampaignByID(ctx, campaignID)
		if getErr != nil {
			return nil, apperrors.NotFound("Campaign not found", getErr)
		}

		if campaign.Status != models.CampaignStatusActive {
			return nil, apperrors.BadRequest("Campaign is not active", nil)
		}

		if err := s.enforceUsageLimits(campaign); err != nil {
			return nil, err
		}

		record := &models.RedemptionRecord{
			CampaignID:      campaignID.String(),
			CampaignVersion: req.CampaignVersionHint,
			OrderID:         orderID.String(),
			CustomerID:      customerID.String(),
			StoreID:         storeID.String(),
			DecisionOutcome: models.DecisionOutcomeApplied,
			DecisionReason:  "redemption_committed",
			IdempotencyKey:  req.IdempotencyKey,
		}

		if record.CampaignVersion == "" {
			record.CampaignVersion = "v1"
		}

		createErr := s.redemptionRepo.CreateRedemptionRecord(ctx, record)
		if createErr != nil {
			if errors.Is(createErr, context.Canceled) || errors.Is(createErr, context.DeadlineExceeded) {
				return nil, apperrors.InternalServerError("Failed to commit redemption", createErr)
			}
			// Assume unique conflict for idempotent replay and continue
			continue
		}

		committed++
	}

	response := &dto.CommitRedemptionResponse{
		CommittedCount: committed,
		OrderID:        req.OrderID,
	}

	LogRedemptionCommit(req.OrderID, committed, req.IdempotencyKey)
	return response, nil
}

func (s *redemptionCommitService) enforceUsageLimits(campaign *models.PromotionCampaign) error {
	if campaign.GlobalUsageLimit != nil && campaign.RedeemedCount >= *campaign.GlobalUsageLimit {
		return apperrors.BadRequest("Campaign global usage limit exceeded", nil)
	}
	return nil
}
