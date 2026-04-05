package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/promotions/models"
)

// CampaignValidationService handles campaign configuration validation
type CampaignValidationService interface {
	ValidateCampaignConfig(ctx context.Context, campaign *models.PromotionCampaign) error
	ValidateOfferConfig(ctx context.Context, campaign *models.PromotionCampaign, benefit *models.OfferBenefit) error
	ValidateBundleConfig(ctx context.Context, campaign *models.PromotionCampaign, bundle *models.BundleDefinition, items []models.BundleItem) error
	ValidateVoucherConfig(ctx context.Context, campaign *models.PromotionCampaign, codes []models.VoucherCode) error
	ValidateStateTransition(ctx context.Context, from, to models.CampaignStatus) error
}

type campaignValidationService struct{}

func NewCampaignValidationService() CampaignValidationService {
	return &campaignValidationService{}
}

// ValidateCampaignConfig validates the base campaign configuration
func (s *campaignValidationService) ValidateCampaignConfig(ctx context.Context, campaign *models.PromotionCampaign) error {
	if campaign == nil {
		return errors.New("campaign cannot be nil")
	}

	// Validate campaign type
	if campaign.CampaignType != models.CampaignTypeOffer &&
		campaign.CampaignType != models.CampaignTypeBundle &&
		campaign.CampaignType != models.CampaignTypeVoucher {
		return errors.New("invalid campaign type")
	}

	// Validate ownership
	if campaign.OwnerType != models.OwnerTypeSystemAdmin && campaign.OwnerType != models.OwnerTypeStoreOwner {
		return errors.New("invalid owner type")
	}

	// System admin campaigns must be application-wide
	if campaign.OwnerType == models.OwnerTypeSystemAdmin && campaign.ScopeType != models.ScopeTypeApplicationWide {
		return errors.New("system admin campaigns must have application-wide scope")
	}

	// Store owner campaigns must be store-scoped
	if campaign.OwnerType == models.OwnerTypeStoreOwner && campaign.ScopeType != models.ScopeTypeStoreScoped {
		return errors.New("store owner campaigns must have store-scoped scope")
	}

	// Store owner campaigns require owner ID
	if campaign.OwnerType == models.OwnerTypeStoreOwner && (campaign.OwnerID == nil || *campaign.OwnerID == uuid.Nil) {
		return errors.New("store owner campaigns must have an owner ID")
	}

	// Validate name
	if len(campaign.Name) < 3 || len(campaign.Name) > 120 {
		return errors.New("campaign name must be between 3 and 120 characters")
	}

	// Validate dates
	startsAt, err := time.Parse(time.RFC3339, campaign.StartsAt)
	if err != nil {
		return errors.New("invalid starts_at date format")
	}

	endsAt, err := time.Parse(time.RFC3339, campaign.EndsAt)
	if err != nil {
		return errors.New("invalid ends_at date format")
	}

	if !endsAt.After(startsAt) {
		return errors.New("end date must be after start date")
	}

	// Validate limits
	if campaign.GlobalUsageLimit != nil && *campaign.GlobalUsageLimit < 1 {
		return errors.New("global usage limit must be at least 1")
	}

	if campaign.PerCustomerLimit != nil && *campaign.PerCustomerLimit < 1 {
		return errors.New("per customer limit must be at least 1")
	}

	if campaign.PerOrderLimit != nil && *campaign.PerOrderLimit < 1 {
		return errors.New("per order limit must be at least 1")
	}

	if campaign.BudgetCapAmount != nil && *campaign.BudgetCapAmount <= 0 {
		return errors.New("budget cap must be greater than 0")
	}

	return nil
}

// ValidateOfferConfig validates offer-specific configuration
func (s *campaignValidationService) ValidateOfferConfig(ctx context.Context, campaign *models.PromotionCampaign, benefit *models.OfferBenefit) error {
	if campaign.CampaignType != models.CampaignTypeOffer {
		return errors.New("campaign type must be 'offer' for offer configuration")
	}

	if benefit == nil {
		return errors.New("offer benefit is required")
	}

	return benefit.Validate()
}

// ValidateBundleConfig validates bundle-specific configuration
func (s *campaignValidationService) ValidateBundleConfig(ctx context.Context, campaign *models.PromotionCampaign, bundle *models.BundleDefinition, items []models.BundleItem) error {
	if campaign.CampaignType != models.CampaignTypeBundle {
		return errors.New("campaign type must be 'bundle' for bundle configuration")
	}

	if bundle == nil {
		return errors.New("bundle definition is required")
	}

	if err := bundle.Validate(); err != nil {
		return err
	}

	if len(items) == 0 {
		return errors.New("bundle must have at least one item")
	}

	for i, item := range items {
		if err := item.Validate(); err != nil {
			return errors.New("bundle item " + string(rune(i+1)) + ": " + err.Error())
		}
	}

	return nil
}

// ValidateVoucherConfig validates voucher-specific configuration
func (s *campaignValidationService) ValidateVoucherConfig(ctx context.Context, campaign *models.PromotionCampaign, codes []models.VoucherCode) error {
	if campaign.CampaignType != models.CampaignTypeVoucher {
		return errors.New("campaign type must be 'voucher' for voucher configuration")
	}

	if len(codes) == 0 {
		return errors.New("voucher campaign must have at least one code")
	}

	codeMap := make(map[string]bool)
	for i, code := range codes {
		if err := code.Validate(); err != nil {
			return errors.New("voucher code " + string(rune(i+1)) + ": " + err.Error())
		}

		// Check for duplicate codes
		if codeMap[code.CodeNormalized] {
			return errors.New("duplicate voucher code: " + code.Code)
		}
		codeMap[code.CodeNormalized] = true
	}

	return nil
}

// ValidateStateTransition validates if a campaign status transition is allowed
func (s *campaignValidationService) ValidateStateTransition(ctx context.Context, from, to models.CampaignStatus) error {
	validTransitions := map[models.CampaignStatus][]models.CampaignStatus{
		models.CampaignStatusDraft: {
			models.CampaignStatusActive,
		},
		models.CampaignStatusActive: {
			models.CampaignStatusPaused,
			models.CampaignStatusExpired,
			models.CampaignStatusRetired,
			models.CampaignStatusCapped,
		},
		models.CampaignStatusPaused: {
			models.CampaignStatusActive,
			models.CampaignStatusRetired,
		},
		models.CampaignStatusExpired: {},
		models.CampaignStatusRetired: {},
		models.CampaignStatusCapped:  {},
	}

	allowedNext, ok := validTransitions[from]
	if !ok {
		return errors.New("invalid current status")
	}

	for _, allowed := range allowedNext {
		if to == allowed {
			return nil
		}
	}

	return errors.New("invalid status transition from " + string(from) + " to " + string(to))
}
