package service

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/promotions/dto"
	"github.com/robaa12/goorder-backend/internal/modules/promotions/models"
	"github.com/robaa12/goorder-backend/internal/modules/promotions/repository"
)

type CheckoutEvaluationService interface {
	Evaluate(ctx context.Context, req *dto.CheckoutEvaluationRequest) (*dto.CheckoutEvaluationResponse, error)
}

type checkoutEvaluationService struct {
	campaignRepo     repository.CampaignRepository
	ruleSetRepo      repository.RuleSetRepository
	offerBenefitRepo repository.OfferBenefitRepository
	bundleRepo       repository.BundleRepository
	voucherRepo      repository.VoucherRepository
	voucherService   VoucherService
	conflictResolver ConflictResolutionService
}

func NewCheckoutEvaluationService(
	campaignRepo repository.CampaignRepository,
	ruleSetRepo repository.RuleSetRepository,
	offerBenefitRepo repository.OfferBenefitRepository,
	bundleRepo repository.BundleRepository,
	voucherRepo repository.VoucherRepository,
	voucherService VoucherService,
	conflictResolver ConflictResolutionService,
) CheckoutEvaluationService {
	return &checkoutEvaluationService{
		campaignRepo:     campaignRepo,
		ruleSetRepo:      ruleSetRepo,
		offerBenefitRepo: offerBenefitRepo,
		bundleRepo:       bundleRepo,
		voucherRepo:      voucherRepo,
		voucherService:   voucherService,
		conflictResolver: conflictResolver,
	}
}

func (s *checkoutEvaluationService) Evaluate(ctx context.Context, req *dto.CheckoutEvaluationRequest) (*dto.CheckoutEvaluationResponse, error) {
	start := time.Now()
	activeCampaigns, err := s.campaignRepo.ListActiveCampaigns(ctx)
	if err != nil {
		return nil, err
	}

	offerCandidates := make([]CandidateOffer, 0)
	applied := make([]dto.AppliedPromotion, 0)
	rejected := make([]dto.RejectedPromotion, 0)

	for _, campaign := range activeCampaigns {
		if !s.isCampaignEligibleForScope(campaign, req.StoreID) {
			rejected = append(rejected, dto.RejectedPromotion{
				CampaignID:    campaign.ID.String(),
				ReasonCode:    "scope_mismatch",
				ReasonMessage: "Campaign scope does not match this checkout",
			})
			continue
		}

		ruleSet, ruleErr := s.ruleSetRepo.GetRuleSetByCampaignID(ctx, campaign.ID)
		if ruleErr == nil && !s.isRuleSetEligible(ruleSet, req) {
			rejected = append(rejected, dto.RejectedPromotion{
				CampaignID:    campaign.ID.String(),
				ReasonCode:    "rules_not_satisfied",
				ReasonMessage: "Campaign rules are not satisfied",
			})
			continue
		}

		switch campaign.CampaignType {
		case models.CampaignTypeOffer:
			benefit, benefitErr := s.offerBenefitRepo.GetByCampaignID(ctx, campaign.ID)
			if benefitErr != nil {
				rejected = append(rejected, dto.RejectedPromotion{
					CampaignID:    campaign.ID.String(),
					ReasonCode:    "offer_benefit_missing",
					ReasonMessage: "Offer benefit configuration not found",
				})
				continue
			}

			value := s.calculateOfferDiscount(*benefit, req.Subtotal, req.DeliveryFee)
			offerCandidates = append(offerCandidates, CandidateOffer{
				CampaignID: campaign.ID.String(),
				Value:      value,
				Source:     string(campaign.OwnerType),
			})

		case models.CampaignTypeBundle:
			bundle, bundleErr := s.bundleRepo.GetByCampaignIDWithItems(ctx, campaign.ID)
			if bundleErr != nil {
				rejected = append(rejected, dto.RejectedPromotion{
					CampaignID:    campaign.ID.String(),
					ReasonCode:    "bundle_missing",
					ReasonMessage: "Bundle definition not found",
				})
				continue
			}

			bundleDiscount := s.calculateBundleDiscount(*bundle, req.Subtotal)
			if bundleDiscount <= 0 {
				rejected = append(rejected, dto.RejectedPromotion{
					CampaignID:    campaign.ID.String(),
					ReasonCode:    "bundle_not_applicable",
					ReasonMessage: "Bundle does not apply to this cart",
				})
				continue
			}

			applied = append(applied, dto.AppliedPromotion{
				CampaignID:      campaign.ID.String(),
				CampaignType:    string(campaign.CampaignType),
				OwnerType:       string(campaign.OwnerType),
				AppliedDiscount: bundleDiscount,
				Reason:          "bundle-eligible",
			})

		case models.CampaignTypeVoucher:
			voucherResult := s.evaluateVoucherForCampaign(ctx, campaign.ID, req)
			if voucherResult.applied != nil {
				applied = append(applied, *voucherResult.applied)
			}
			if voucherResult.rejected != nil {
				rejected = append(rejected, *voucherResult.rejected)
			}
		}
	}

	selectedOffer := s.conflictResolver.SelectHighestValueOffer(offerCandidates)
	if selectedOffer != nil {
		applied = append(applied, dto.AppliedPromotion{
			CampaignID:      selectedOffer.CampaignID,
			CampaignType:    string(models.CampaignTypeOffer),
			OwnerType:       selectedOffer.Source,
			AppliedDiscount: selectedOffer.Value,
			Reason:          "highest-value-eligible-offer",
		})

		for _, c := range offerCandidates {
			if c.CampaignID == selectedOffer.CampaignID {
				continue
			}
			rejected = append(rejected, dto.RejectedPromotion{
				CampaignID:    c.CampaignID,
				ReasonCode:    "offer_conflict",
				ReasonMessage: "Higher-value offer selected",
			})
		}
	}

	totalDiscount := 0.0
	for _, item := range applied {
		totalDiscount += item.AppliedDiscount
	}

	finalTotal := req.Subtotal + req.DeliveryFee - totalDiscount
	if finalTotal < 0 {
		finalTotal = 0
	}

	sort.SliceStable(applied, func(i, j int) bool {
		if applied[i].AppliedDiscount == applied[j].AppliedDiscount {
			return applied[i].CampaignID < applied[j].CampaignID
		}
		return applied[i].AppliedDiscount > applied[j].AppliedDiscount
	})

	response := &dto.CheckoutEvaluationResponse{
		AppliedPromotions:  applied,
		RejectedPromotions: rejected,
		TotalDiscount:      totalDiscount,
		FinalTotal:         finalTotal,
	}

	LogEvaluationLatency(start, len(activeCampaigns), len(applied))
	return response, nil
}

func (s *checkoutEvaluationService) isCampaignEligibleForScope(campaign models.PromotionCampaign, storeID string) bool {
	if campaign.ScopeType == models.ScopeTypeApplicationWide {
		return true
	}
	if campaign.ScopeType == models.ScopeTypeStoreScoped {
		return campaign.OwnerID != nil && campaign.OwnerID.String() == storeID
	}
	return false
}

func (s *checkoutEvaluationService) isRuleSetEligible(ruleSet *models.PromotionRuleSet, req *dto.CheckoutEvaluationRequest) bool {
	if ruleSet == nil {
		return true
	}
	if ruleSet.MinOrderAmount != nil && req.Subtotal < *ruleSet.MinOrderAmount {
		return false
	}
	return true
}

func (s *checkoutEvaluationService) calculateOfferDiscount(benefit models.OfferBenefit, subtotal float64, deliveryFee float64) float64 {
	switch benefit.BenefitType {
	case models.BenefitTypePercentageDiscount:
		if benefit.BenefitValue == nil {
			return 0
		}
		discount := subtotal * (*benefit.BenefitValue / 100)
		if benefit.MaxDiscountCap != nil && discount > *benefit.MaxDiscountCap {
			return *benefit.MaxDiscountCap
		}
		return discount
	case models.BenefitTypeFixedDiscount:
		if benefit.BenefitValue == nil {
			return 0
		}
		if *benefit.BenefitValue > subtotal {
			return subtotal
		}
		return *benefit.BenefitValue
	case models.BenefitTypeFreeShipping:
		return deliveryFee
	default:
		return 0
	}
}

func (s *checkoutEvaluationService) calculateBundleDiscount(bundle models.BundleDefinition, subtotal float64) float64 {
	switch bundle.PricingMode {
	case models.BundlePricingFixedDiscount:
		if bundle.PricingValue > subtotal {
			return subtotal
		}
		return bundle.PricingValue
	case models.BundlePricingPercentageDiscount:
		discount := subtotal * (bundle.PricingValue / 100)
		if discount > subtotal {
			return subtotal
		}
		return discount
	case models.BundlePricingFixedPrice:
		if subtotal > bundle.PricingValue {
			return subtotal - bundle.PricingValue
		}
		return 0
	default:
		return 0
	}
}

type voucherEvalResult struct {
	applied  *dto.AppliedPromotion
	rejected *dto.RejectedPromotion
}

func (s *checkoutEvaluationService) evaluateVoucherForCampaign(ctx context.Context, campaignID uuid.UUID, req *dto.CheckoutEvaluationRequest) voucherEvalResult {
	for _, raw := range req.VoucherCodes {
		normalized := s.voucherService.NormalizeCode(raw)
		voucher, err := s.voucherRepo.GetByCode(ctx, campaignID, normalized)
		if err != nil {
			continue
		}
		if !voucher.IsRedeemable() {
			return voucherEvalResult{
				rejected: &dto.RejectedPromotion{
					CampaignID:    campaignID.String(),
					ReasonCode:    "voucher_not_redeemable",
					ReasonMessage: "Voucher is not active",
				},
			}
		}

		return voucherEvalResult{
			applied: &dto.AppliedPromotion{
				CampaignID:      campaignID.String(),
				CampaignType:    string(models.CampaignTypeVoucher),
				OwnerType:       "voucher",
				AppliedDiscount: 10,
				Reason:          fmt.Sprintf("voucher-%s-applied", normalized),
			},
		}
	}

	return voucherEvalResult{}
}
