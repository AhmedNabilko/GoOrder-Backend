package service

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	promodto "github.com/robaa12/goorder-backend/internal/modules/promotions/dto"
	promomodels "github.com/robaa12/goorder-backend/internal/modules/promotions/models"
	promorepo "github.com/robaa12/goorder-backend/internal/modules/promotions/repository"
	"gorm.io/gorm"
)

type CartPromotionEvaluation struct {
	AppliedPromotions []promodto.AppliedPromotion
	TotalDiscount     float64
	FreeShipping      bool
}

type CartPromotionService interface {
	EvaluateApplicablePromotions(ctx context.Context, customerID, storeID uuid.UUID, subtotal float64, voucherCodes []string) (*CartPromotionEvaluation, error)
}

type cartPromotionService struct {
	campaignRepo     *promorepo.PromotionsRepository
	ruleSetRepo      *promorepo.PromotionsRepository
	offerBenefitRepo promorepo.OfferBenefitRepository
	bundleRepo       promorepo.BundleRepository
	voucherRepo      promorepo.VoucherRepository
}

func NewCartPromotionService(
	campaignRepo *promorepo.PromotionsRepository,
	ruleSetRepo *promorepo.PromotionsRepository,
	offerBenefitRepo promorepo.OfferBenefitRepository,
	bundleRepo promorepo.BundleRepository,
	voucherRepo promorepo.VoucherRepository,
) CartPromotionService {
	return &cartPromotionService{
		campaignRepo:     campaignRepo,
		ruleSetRepo:      ruleSetRepo,
		offerBenefitRepo: offerBenefitRepo,
		bundleRepo:       bundleRepo,
		voucherRepo:      voucherRepo,
	}
}

func (s *cartPromotionService) EvaluateApplicablePromotions(ctx context.Context, customerID, storeID uuid.UUID, subtotal float64, voucherCodes []string) (*CartPromotionEvaluation, error) {
	activeCampaigns, err := s.campaignRepo.ListActiveCampaigns(ctx)
	if err != nil {
		return nil, err
	}

	normalizedCodes := normalizeVoucherCodes(voucherCodes)
	voucherRequired := len(normalizedCodes) > 0
	voucherMatched := false

	applied := make([]promodto.AppliedPromotion, 0)
	now := time.Now().UTC()

	for _, campaign := range activeCampaigns {
		if !isCampaignInScope(campaign, storeID) {
			continue
		}
		if !isCampaignInWindow(campaign, now) {
			continue
		}

		ruleSet, ruleErr := s.ruleSetRepo.GetRuleSetByCampaignID(ctx, campaign.ID)
		if ruleErr == nil && ruleSet != nil && ruleSet.MinOrderAmount != nil && subtotal < *ruleSet.MinOrderAmount {
			continue
		}

		switch campaign.CampaignType {
		case promomodels.CampaignTypeOffer:
			benefit, benefitErr := s.offerBenefitRepo.GetByCampaignID(ctx, campaign.ID)
			if benefitErr != nil {
				continue
			}
			applied = append(applied, mapCampaignBenefit(campaign, benefit, subtotal))

		case promomodels.CampaignTypeBundle:
			bundle, bundleErr := s.bundleRepo.GetByCampaignIDWithItems(ctx, campaign.ID)
			if bundleErr != nil {
				continue
			}
			discount := calculateBundleDiscount(bundle, subtotal)
			if discount <= 0 {
				continue
			}
			campaignName := campaign.Name
			if campaignName == "" {
				campaignName = "Promotion"
			}
			applied = append(applied, promodto.AppliedPromotion{
				CampaignID:      campaign.ID.String(),
				CampaignType:    string(campaign.CampaignType),
				CampaignName:    campaignName,
				OwnerType:       string(campaign.OwnerType),
				AppliedDiscount: discount,
				DiscountType:    string(promomodels.BundlePricingFixedDiscount),
				IsStackable:     campaign.IsStackable,
				Reason:          "bundle-eligible",
			})

		case promomodels.CampaignTypeVoucher:
			if !voucherRequired {
				continue
			}
			promo, matched, evalErr := s.evaluateVoucherCampaign(ctx, campaign, normalizedCodes, subtotal)
			if evalErr != nil {
				return nil, evalErr
			}
			if matched {
				voucherMatched = true
				applied = append(applied, promo)
			}
		}
	}

	if voucherRequired && !voucherMatched {
		return nil, errInvalidVoucherCode
	}

	resolved := resolvePromotionStacking(applied)
	totalDiscount := 0.0
	freeShipping := false
	for _, promo := range resolved {
		totalDiscount += promo.AppliedDiscount
		if promo.DiscountType == string(promomodels.BenefitTypeFreeShipping) {
			freeShipping = true
		}
	}

	return &CartPromotionEvaluation{
		AppliedPromotions: resolved,
		TotalDiscount:     totalDiscount,
		FreeShipping:      freeShipping,
	}, nil
}

func (s *cartPromotionService) evaluateVoucherCampaign(ctx context.Context, campaign promomodels.PromotionCampaign, normalizedCodes []string, subtotal float64) (promodto.AppliedPromotion, bool, error) {
	for _, code := range normalizedCodes {
		voucher, err := s.voucherRepo.GetByCode(ctx, campaign.ID, code)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				continue
			}
			continue
		}

		if !voucher.IsRedeemable() {
			return promodto.AppliedPromotion{}, false, errVoucherNotRedeemable
		}

		benefit, benefitErr := s.offerBenefitRepo.GetByCampaignID(ctx, campaign.ID)
		if benefitErr != nil {
			if errors.Is(benefitErr, gorm.ErrRecordNotFound) {
				return promodto.AppliedPromotion{}, false, errCampaignBenefitNotConfigured
			}
			return promodto.AppliedPromotion{}, false, benefitErr
		}

		return mapCampaignBenefit(campaign, benefit, subtotal), true, nil
	}

	return promodto.AppliedPromotion{}, false, nil
}

func normalizeVoucherCode(code string) string {
	normalized := strings.TrimSpace(code)
	normalized = strings.Join(strings.Fields(normalized), " ")
	return strings.ToUpper(normalized)
}

func normalizeVoucherCodes(codes []string) []string {
	normalized := make([]string, 0, len(codes))
	seen := make(map[string]struct{}, len(codes))

	for _, code := range codes {
		value := normalizeVoucherCode(code)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		normalized = append(normalized, value)
	}

	return normalized
}

func isCampaignInScope(campaign promomodels.PromotionCampaign, storeID uuid.UUID) bool {
	if campaign.ScopeType == promomodels.ScopeTypeApplicationWide {
		return true
	}
	if campaign.ScopeType == promomodels.ScopeTypeStoreScoped {
		return campaign.OwnerID != nil && *campaign.OwnerID == storeID
	}
	return false
}

func isCampaignInWindow(campaign promomodels.PromotionCampaign, now time.Time) bool {
	startsAt, errStart := time.Parse(time.RFC3339, campaign.StartsAt)
	endsAt, errEnd := time.Parse(time.RFC3339, campaign.EndsAt)
	if errStart != nil || errEnd != nil {
		return false
	}

	return !now.Before(startsAt) && !now.After(endsAt)
}

func mapCampaignBenefit(campaign promomodels.PromotionCampaign, benefit *promomodels.OfferBenefit, subtotal float64) promodto.AppliedPromotion {
	discount := calculateBenefitDiscount(benefit, subtotal)
	campaignName := campaign.Name
	if campaignName == "" {
		campaignName = "Promotion"
	}

	isStackable := campaign.IsStackable
	if benefit.BenefitType == promomodels.BenefitTypeFreeShipping {
		isStackable = false
	}

	return promodto.AppliedPromotion{
		CampaignID:      campaign.ID.String(),
		CampaignType:    string(campaign.CampaignType),
		CampaignName:    campaignName,
		OwnerType:       string(campaign.OwnerType),
		AppliedDiscount: discount,
		DiscountType:    string(benefit.BenefitType),
		IsStackable:     isStackable,
		Reason:          "eligible",
	}
}

func calculateBundleDiscount(bundle *promomodels.BundleDefinition, subtotal float64) float64 {
	switch bundle.PricingMode {
	case promomodels.BundlePricingFixedDiscount:
		if bundle.PricingValue > subtotal {
			return subtotal
		}
		return bundle.PricingValue
	case promomodels.BundlePricingPercentageDiscount:
		discount := subtotal * (bundle.PricingValue / 100)
		if discount > subtotal {
			return subtotal
		}
		return discount
	case promomodels.BundlePricingFixedPrice:
		if subtotal > bundle.PricingValue {
			return subtotal - bundle.PricingValue
		}
		return 0
	default:
		return 0
	}
}

func resolvePromotionStacking(promotions []promodto.AppliedPromotion) []promodto.AppliedPromotion {
	if len(promotions) == 0 {
		return promotions
	}

	nonStackable := make([]promodto.AppliedPromotion, 0)
	stackable := make([]promodto.AppliedPromotion, 0)
	for _, p := range promotions {
		if p.IsStackable {
			stackable = append(stackable, p)
		} else {
			nonStackable = append(nonStackable, p)
		}
	}

	if len(nonStackable) == 0 {
		return sortPromotionsByValue(stackable)
	}

	bestNonStackable := pickBestPromotion(nonStackable)
	stackableTotal := 0.0
	for _, p := range stackable {
		stackableTotal += p.AppliedDiscount
	}

	if len(stackable) > 0 && stackableTotal > bestNonStackable.AppliedDiscount {
		return sortPromotionsByValue(stackable)
	}

	return []promodto.AppliedPromotion{bestNonStackable}
}

func pickBestPromotion(promotions []promodto.AppliedPromotion) promodto.AppliedPromotion {
	best := promotions[0]
	for i := 1; i < len(promotions); i++ {
		candidate := promotions[i]
		if candidate.DiscountType == string(promomodels.BenefitTypeFreeShipping) && best.DiscountType != string(promomodels.BenefitTypeFreeShipping) {
			best = candidate
			continue
		}
		if candidate.AppliedDiscount > best.AppliedDiscount {
			best = candidate
		}
	}

	return best
}

func sortPromotionsByValue(promotions []promodto.AppliedPromotion) []promodto.AppliedPromotion {
	sorted := make([]promodto.AppliedPromotion, len(promotions))
	copy(sorted, promotions)

	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].AppliedDiscount == sorted[j].AppliedDiscount {
			return sorted[i].CampaignID < sorted[j].CampaignID
		}
		return sorted[i].AppliedDiscount > sorted[j].AppliedDiscount
	})

	return sorted
}

func calculateBenefitDiscount(benefit *promomodels.OfferBenefit, subtotal float64) float64 {
	switch benefit.BenefitType {
	case promomodels.BenefitTypePercentageDiscount:
		if benefit.BenefitValue == nil {
			return 0
		}
		discount := subtotal * (*benefit.BenefitValue / 100)
		if benefit.MaxDiscountCap != nil && discount > *benefit.MaxDiscountCap {
			return *benefit.MaxDiscountCap
		}
		return discount
	case promomodels.BenefitTypeFixedDiscount:
		if benefit.BenefitValue == nil {
			return 0
		}
		if *benefit.BenefitValue > subtotal {
			return subtotal
		}
		return *benefit.BenefitValue
	case promomodels.BenefitTypeFreeShipping:
		return 0
	default:
		return 0
	}
}

var (
	errMinimumOrderNotMet           = errors.New("minimum order amount not met")
	errVoucherNotRedeemable         = errors.New("voucher is not valid or already used")
	errVoucherExpired               = errors.New("voucher has expired")
	errInvalidVoucherCode           = errors.New("invalid voucher code")
	errCampaignBenefitNotConfigured = errors.New("campaign benefit not configured")
)
