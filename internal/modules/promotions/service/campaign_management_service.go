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

type CampaignManagementService interface {
	Create(ctx context.Context, req *dto.CampaignCreateRequest, actorID string) (*models.PromotionCampaign, error)
	CreateOfferCampaign(ctx context.Context, req *dto.CampaignCreateRequest, benefitReq *dto.CreateOfferBenefitRequest, actorID string) (*models.PromotionCampaign, error)
	CreateBundleCampaign(ctx context.Context, req *dto.CampaignCreateRequest, bundleReq *dto.CreateBundleRequest, actorID string) (*models.PromotionCampaign, error)
	CreateVoucherCampaign(ctx context.Context, req *dto.CampaignCreateRequest, codesReq *dto.CreateVoucherCodesRequest, actorID string) (*models.PromotionCampaign, error)
	List(ctx context.Context, filters map[string]interface{}) ([]models.PromotionCampaign, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.PromotionCampaign, error)
}

type campaignManagementService struct {
	core             PromotionsService
	campaignRepo     repository.CampaignRepository
	validation       CampaignValidationService
	offerBenefitRepo repository.OfferBenefitRepository
	bundleRepo       repository.BundleRepository
	voucherRepo      repository.VoucherRepository
	ownershipPolicy  OwnershipPolicyService
}

func NewCampaignManagementService(
	core PromotionsService,
	campaignRepo repository.CampaignRepository,
	offerBenefitRepo repository.OfferBenefitRepository,
	bundleRepo repository.BundleRepository,
	voucherRepo repository.VoucherRepository,
	ownershipPolicy OwnershipPolicyService,
) CampaignManagementService {
	return &campaignManagementService{
		core:             core,
		campaignRepo:     campaignRepo,
		validation:       NewCampaignValidationService(),
		offerBenefitRepo: offerBenefitRepo,
		bundleRepo:       bundleRepo,
		voucherRepo:      voucherRepo,
		ownershipPolicy:  ownershipPolicy,
	}
}

func (s *campaignManagementService) Create(ctx context.Context, req *dto.CampaignCreateRequest, actorID string) (*models.PromotionCampaign, error) {
	actorUUID, err := uuid.Parse(actorID)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid actor ID", err)
	}

	campaign := &models.PromotionCampaign{
		CampaignType:     models.CampaignType(req.CampaignType),
		OwnerType:        models.OwnerType(req.OwnerType),
		ScopeType:        models.ScopeType(req.ScopeType),
		Name:             req.Name,
		Description:      req.Description,
		StartsAt:         req.StartsAt,
		EndsAt:           req.EndsAt,
		IsFirstOrderOnly: req.IsFirstOrderOnly,
		IsStackable:      req.IsStackable,
		Status:           models.CampaignStatusDraft,
		CreatedBy:        actorUUID,
		UpdatedBy:        actorUUID,
	}

	// Set owner ID if provided
	if req.OwnerID != nil {
		ownerUUID, err := uuid.Parse(*req.OwnerID)
		if err != nil {
			return nil, apperrors.BadRequest("Invalid owner ID", err)
		}
		campaign.OwnerID = &ownerUUID
	}

	// Validate campaign configuration
	if err := s.validation.ValidateCampaignConfig(ctx, campaign); err != nil {
		return nil, apperrors.BadRequest("Invalid campaign configuration", err)
	}

	if role, ok := ctx.Value("role").(string); ok && role != "" && s.ownershipPolicy != nil {
		if err := s.ownershipPolicy.ValidateCampaignOwnership(role, campaign.OwnerType, campaign.ScopeType); err != nil {
			return nil, err
		}
	}

	if err := s.core.CreateCampaign(ctx, campaign); err != nil {
		return nil, err
	}

	return campaign, nil
}

// CreateOfferCampaign creates a complete offer campaign with benefit configuration
func (s *campaignManagementService) CreateOfferCampaign(ctx context.Context, req *dto.CampaignCreateRequest, benefitReq *dto.CreateOfferBenefitRequest, actorID string) (*models.PromotionCampaign, error) {
	// Validate campaign type
	if req.CampaignType != string(models.CampaignTypeOffer) {
		return nil, apperrors.BadRequest("Campaign type must be 'offer'", nil)
	}

	// Create base campaign
	campaign, err := s.Create(ctx, req, actorID)
	if err != nil {
		return nil, err
	}

	// Create offer benefit
	benefit := &models.OfferBenefit{
		CampaignID:     campaign.ID,
		BenefitType:    models.BenefitType(benefitReq.BenefitType),
		BenefitValue:   benefitReq.BenefitValue,
		MaxDiscountCap: benefitReq.MaxDiscountCap,
	}

	// Validate offer configuration
	if err := s.validation.ValidateOfferConfig(ctx, campaign, benefit); err != nil {
		return nil, apperrors.BadRequest("Invalid offer configuration", err)
	}

	// Save benefit
	if err := s.offerBenefitRepo.Create(ctx, benefit); err != nil {
		return nil, apperrors.InternalServerError("Failed to create offer benefit", err)
	}

	return campaign, nil
}

// CreateBundleCampaign creates a complete bundle campaign with definition and items
func (s *campaignManagementService) CreateBundleCampaign(ctx context.Context, req *dto.CampaignCreateRequest, bundleReq *dto.CreateBundleRequest, actorID string) (*models.PromotionCampaign, error) {
	// Validate campaign type
	if req.CampaignType != string(models.CampaignTypeBundle) {
		return nil, apperrors.BadRequest("Campaign type must be 'bundle'", nil)
	}

	// Create base campaign
	campaign, err := s.Create(ctx, req, actorID)
	if err != nil {
		return nil, err
	}

	// Create bundle definition
	bundle := &models.BundleDefinition{
		CampaignID:        campaign.ID,
		BundleType:        models.BundleType(bundleReq.BundleType),
		PricingMode:       models.BundlePricingMode(bundleReq.PricingMode),
		PricingValue:      bundleReq.PricingValue,
		MinSelectionCount: bundleReq.MinSelectionCount,
		MaxSelectionCount: bundleReq.MaxSelectionCount,
	}

	// Create bundle items
	items := make([]models.BundleItem, len(bundleReq.Items))
	for i, itemReq := range bundleReq.Items {
		var itemID, categoryID *uuid.UUID

		if itemReq.ItemID != nil {
			parsed, err := uuid.Parse(*itemReq.ItemID)
			if err != nil {
				return nil, apperrors.BadRequest("Invalid item ID", err)
			}
			itemID = &parsed
		}

		if itemReq.CategoryID != nil {
			parsed, err := uuid.Parse(*itemReq.CategoryID)
			if err != nil {
				return nil, apperrors.BadRequest("Invalid category ID", err)
			}
			categoryID = &parsed
		}

		items[i] = models.BundleItem{
			ItemID:     itemID,
			CategoryID: categoryID,
			Quantity:   itemReq.Quantity,
			IsRequired: itemReq.IsRequired,
		}
	}

	// Validate bundle configuration
	if err := s.validation.ValidateBundleConfig(ctx, campaign, bundle, items); err != nil {
		return nil, apperrors.BadRequest("Invalid bundle configuration", err)
	}

	// Save bundle definition
	if err := s.bundleRepo.Create(ctx, bundle); err != nil {
		return nil, apperrors.InternalServerError("Failed to create bundle definition", err)
	}

	// Update items with bundle ID
	for i := range items {
		items[i].BundleID = bundle.ID
	}

	// Save bundle items
	if err := s.bundleRepo.CreateItems(ctx, items); err != nil {
		return nil, apperrors.InternalServerError("Failed to create bundle items", err)
	}

	return campaign, nil
}

// CreateVoucherCampaign creates a complete voucher campaign with code generation
func (s *campaignManagementService) CreateVoucherCampaign(ctx context.Context, req *dto.CampaignCreateRequest, codesReq *dto.CreateVoucherCodesRequest, actorID string) (*models.PromotionCampaign, error) {
	// Validate campaign type
	if req.CampaignType != string(models.CampaignTypeVoucher) {
		return nil, apperrors.BadRequest("Campaign type must be 'voucher'", nil)
	}

	// Create base campaign
	campaign, err := s.Create(ctx, req, actorID)
	if err != nil {
		return nil, err
	}

	// Create voucher codes
	codes := make([]models.VoucherCode, len(codesReq.Codes))
	for i, codeReq := range codesReq.Codes {
		var customerID *uuid.UUID
		if codeReq.AssignedCustomerID != nil {
			parsed, err := uuid.Parse(*codeReq.AssignedCustomerID)
			if err != nil {
				return nil, apperrors.BadRequest("Invalid customer ID", err)
			}
			customerID = &parsed
		}

		code := models.VoucherCode{
			CampaignID:         campaign.ID,
			Code:               codeReq.Code,
			CodeType:           models.VoucherCodeType(codeReq.CodeType),
			AssignedCustomerID: customerID,
			Status:             models.VoucherCodeStatusActive,
		}

		// Normalize the code
		code.NormalizeCode()

		codes[i] = code
	}

	// Validate voucher configuration
	if err := s.validation.ValidateVoucherConfig(ctx, campaign, codes); err != nil {
		return nil, apperrors.BadRequest("Invalid voucher configuration", err)
	}

	// Save voucher codes
	if err := s.voucherRepo.CreateBatch(ctx, codes); err != nil {
		return nil, apperrors.InternalServerError("Failed to create voucher codes", err)
	}

	return campaign, nil
}

// List retrieves campaigns with optional filters
func (s *campaignManagementService) List(ctx context.Context, filters map[string]interface{}) ([]models.PromotionCampaign, error) {
	if s.campaignRepo == nil {
		return nil, errors.New("campaign repository is not configured")
	}
	return s.campaignRepo.ListCampaigns(ctx, filters)
}

// GetByID retrieves a campaign by ID
func (s *campaignManagementService) GetByID(ctx context.Context, id uuid.UUID) (*models.PromotionCampaign, error) {
	return s.core.GetCampaign(ctx, id)
}
