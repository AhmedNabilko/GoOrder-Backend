package seed

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	promomodels "github.com/robaa12/goorder-backend/internal/modules/promotions/models"
)

type promotionCampaignSeed struct {
	Key             string
	CampaignType    promomodels.CampaignType
	OwnerType       promomodels.OwnerType
	ScopeType       promomodels.ScopeType
	Name            string
	Description     string
	Priority        int
	IsStackable     bool
	OwnerStorePhone string
}

type offerBenefitSeed struct {
	CampaignKey    string
	BenefitType    promomodels.BenefitType
	BenefitValue   *float64
	MaxDiscountCap *float64
}

type voucherCodeSeed struct {
	CampaignKey string
	Code        string
	CodeType    promomodels.VoucherCodeType
	Status      promomodels.VoucherCodeStatus
}

type bundleDefinitionSeed struct {
	CampaignKey       string
	BundleType        promomodels.BundleType
	PricingMode       promomodels.BundlePricingMode
	PricingValue      float64
	MinSelectionCount *int
	MaxSelectionCount *int
	CategorySlug      string
	Quantity          int
	IsRequired        bool
}

type promotionRuleSeed struct {
	CampaignKey       string
	MinOrderAmount    *float64
	CompatibilityMode promomodels.CompatibilityMode
}

var demoPromotionCampaigns = []promotionCampaignSeed{
	{
		Key:          "welcome-offer",
		CampaignType: promomodels.CampaignTypeOffer,
		OwnerType:    promomodels.OwnerTypeSystemAdmin,
		ScopeType:    promomodels.ScopeTypeApplicationWide,
		Name:         "Welcome 10% Off",
		Description:  "10% off for eligible carts application-wide",
		Priority:     100,
		IsStackable:  true,
	},
	{
		Key:             "nile-freeship-voucher",
		CampaignType:    promomodels.CampaignTypeVoucher,
		OwnerType:       promomodels.OwnerTypeStoreOwner,
		ScopeType:       promomodels.ScopeTypeStoreScoped,
		Name:            "Nile Free Shipping Voucher",
		Description:     "Free shipping voucher for Nile City Mall stores",
		Priority:        90,
		IsStackable:     false,
		OwnerStorePhone: "+20223334444",
	},
	{
		Key:             "pizza-bundle-discount",
		CampaignType:    promomodels.CampaignTypeBundle,
		OwnerType:       promomodels.OwnerTypeStoreOwner,
		ScopeType:       promomodels.ScopeTypeStoreScoped,
		Name:            "Pizza Lovers Bundle",
		Description:     "Fixed discount for pizza bundle selections",
		Priority:        80,
		IsStackable:     false,
		OwnerStorePhone: "+20223334444",
	},
}

var demoOfferBenefits = []offerBenefitSeed{
	{
		CampaignKey:    "welcome-offer",
		BenefitType:    promomodels.BenefitTypePercentageDiscount,
		BenefitValue:   floatPtr(10),
		MaxDiscountCap: floatPtr(60),
	},
	{
		CampaignKey: "nile-freeship-voucher",
		BenefitType: promomodels.BenefitTypeFreeShipping,
	},
}

var demoVoucherCodes = []voucherCodeSeed{
	{
		CampaignKey: "nile-freeship-voucher",
		Code:        "FREESHIPNILE",
		CodeType:    promomodels.VoucherCodeTypeShared,
		Status:      promomodels.VoucherCodeStatusActive,
	},
	{
		CampaignKey: "nile-freeship-voucher",
		Code:        "NILESHIP10",
		CodeType:    promomodels.VoucherCodeTypeShared,
		Status:      promomodels.VoucherCodeStatusActive,
	},
}

var demoBundleDefinitions = []bundleDefinitionSeed{
	{
		CampaignKey:       "pizza-bundle-discount",
		BundleType:        promomodels.BundleTypeMixAndMatch,
		PricingMode:       promomodels.BundlePricingFixedDiscount,
		PricingValue:      15,
		MinSelectionCount: intPtr(2),
		MaxSelectionCount: intPtr(4),
		CategorySlug:      "pizza",
		Quantity:          2,
		IsRequired:        false,
	},
}

var demoPromotionRules = []promotionRuleSeed{
	{
		CampaignKey:       "welcome-offer",
		MinOrderAmount:    floatPtr(100),
		CompatibilityMode: promomodels.CompatibilityModeStackable,
	},
	{
		CampaignKey:       "nile-freeship-voucher",
		MinOrderAmount:    floatPtr(60),
		CompatibilityMode: promomodels.CompatibilityModeExclusive,
	},
	{
		CampaignKey:       "pizza-bundle-discount",
		MinOrderAmount:    floatPtr(120),
		CompatibilityMode: promomodels.CompatibilityModeExclusive,
	},
}

func SeedPromotionCampaigns(db *gorm.DB) (int, error) {
	created := 0

	adminID, err := findUserIDByEmail(db, DemoAdminEmail)
	if err != nil {
		return created, err
	}

	startsAt := time.Now().UTC().Add(-24 * time.Hour).Format(time.RFC3339)
	endsAt := time.Now().UTC().AddDate(0, 3, 0).Format(time.RFC3339)

	for _, campaignData := range demoPromotionCampaigns {
		var existing promomodels.PromotionCampaign
		err := db.Where("name = ?", campaignData.Name).First(&existing).Error
		if err == nil {
			continue
		}
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return created, fmt.Errorf("failed checking promotion campaign %s: %w", campaignData.Name, err)
		}

		var ownerID *uuid.UUID
		if campaignData.OwnerStorePhone != "" {
			storeID, storeErr := findStoreIDByPhone(db, campaignData.OwnerStorePhone)
			if storeErr != nil {
				return created, fmt.Errorf("failed resolving owner store for campaign %s: %w", campaignData.Name, storeErr)
			}
			ownerID = &storeID
		}

		campaign := promomodels.PromotionCampaign{
			CampaignType:     campaignData.CampaignType,
			OwnerType:        campaignData.OwnerType,
			OwnerID:          ownerID,
			ScopeType:        campaignData.ScopeType,
			Name:             campaignData.Name,
			Description:      stringPtr(campaignData.Description),
			Status:           promomodels.CampaignStatusActive,
			StartsAt:         startsAt,
			EndsAt:           endsAt,
			Priority:         campaignData.Priority,
			IsStackable:      campaignData.IsStackable,
			CreatedBy:        adminID,
			UpdatedBy:        adminID,
			IsFirstOrderOnly: false,
		}

		if err := db.Create(&campaign).Error; err != nil {
			return created, fmt.Errorf("failed creating promotion campaign %s: %w", campaignData.Name, err)
		}
		created++
	}

	return created, nil
}

func SeedPromotionConfigurations(db *gorm.DB) (int, error) {
	created := 0

	campaignByKey, err := loadPromotionCampaignIDs(db)
	if err != nil {
		return created, err
	}

	for _, ruleData := range demoPromotionRules {
		campaignID, ok := campaignByKey[ruleData.CampaignKey]
		if !ok {
			continue
		}

		var existing promomodels.PromotionRuleSet
		err := db.Where("campaign_id = ?", campaignID.String()).First(&existing).Error
		if err == nil {
			continue
		}
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return created, fmt.Errorf("failed checking rule set for campaign %s: %w", ruleData.CampaignKey, err)
		}

		ruleSet := promomodels.PromotionRuleSet{
			CampaignID:        campaignID.String(),
			MinOrderAmount:    ruleData.MinOrderAmount,
			CompatibilityMode: ruleData.CompatibilityMode,
		}
		if err := db.Create(&ruleSet).Error; err != nil {
			return created, fmt.Errorf("failed creating rule set for campaign %s: %w", ruleData.CampaignKey, err)
		}
		created++
	}

	for _, benefitData := range demoOfferBenefits {
		campaignID, ok := campaignByKey[benefitData.CampaignKey]
		if !ok {
			continue
		}

		var existing promomodels.OfferBenefit
		err := db.Where("campaign_id = ?", campaignID).First(&existing).Error
		if err == nil {
			continue
		}
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return created, fmt.Errorf("failed checking offer benefit for campaign %s: %w", benefitData.CampaignKey, err)
		}

		benefit := promomodels.OfferBenefit{
			CampaignID:     campaignID,
			BenefitType:    benefitData.BenefitType,
			BenefitValue:   benefitData.BenefitValue,
			MaxDiscountCap: benefitData.MaxDiscountCap,
		}
		if err := db.Create(&benefit).Error; err != nil {
			return created, fmt.Errorf("failed creating offer benefit for campaign %s: %w", benefitData.CampaignKey, err)
		}
		created++
	}

	for _, voucherData := range demoVoucherCodes {
		campaignID, ok := campaignByKey[voucherData.CampaignKey]
		if !ok {
			continue
		}

		normalizedCode := normalizeVoucher(voucherData.Code)
		var existing promomodels.VoucherCode
		err := db.Where("campaign_id = ? AND code_normalized = ?", campaignID, normalizedCode).First(&existing).Error
		if err == nil {
			continue
		}
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return created, fmt.Errorf("failed checking voucher code %s: %w", voucherData.Code, err)
		}

		voucher := promomodels.VoucherCode{
			CampaignID:     campaignID,
			Code:           voucherData.Code,
			CodeNormalized: normalizedCode,
			CodeType:       voucherData.CodeType,
			Status:         voucherData.Status,
		}
		if err := db.Create(&voucher).Error; err != nil {
			return created, fmt.Errorf("failed creating voucher code %s: %w", voucherData.Code, err)
		}
		created++
	}

	for _, bundleData := range demoBundleDefinitions {
		campaignID, ok := campaignByKey[bundleData.CampaignKey]
		if !ok {
			continue
		}

		var bundle promomodels.BundleDefinition
		err := db.Where("campaign_id = ?", campaignID).First(&bundle).Error
		bundleExists := err == nil
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return created, fmt.Errorf("failed checking bundle definition for campaign %s: %w", bundleData.CampaignKey, err)
		}

		if !bundleExists {
			bundle = promomodels.BundleDefinition{
				CampaignID:        campaignID,
				BundleType:        bundleData.BundleType,
				PricingMode:       bundleData.PricingMode,
				PricingValue:      bundleData.PricingValue,
				MinSelectionCount: bundleData.MinSelectionCount,
				MaxSelectionCount: bundleData.MaxSelectionCount,
			}
			if err := db.Create(&bundle).Error; err != nil {
				return created, fmt.Errorf("failed creating bundle definition for campaign %s: %w", bundleData.CampaignKey, err)
			}
			created++
		}

		categoryID, err := findCategoryIDBySlug(db, bundleData.CategorySlug)
		if err != nil {
			return created, fmt.Errorf("failed resolving category %s for bundle %s: %w", bundleData.CategorySlug, bundleData.CampaignKey, err)
		}

		var existingItem promomodels.BundleItem
		err = db.Where("bundle_id = ? AND category_id = ? AND quantity = ?", bundle.ID, categoryID, bundleData.Quantity).First(&existingItem).Error
		if err == nil {
			continue
		}
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return created, fmt.Errorf("failed checking bundle item for campaign %s: %w", bundleData.CampaignKey, err)
		}

		bundleItem := promomodels.BundleItem{
			BundleID:   bundle.ID,
			CategoryID: &categoryID,
			Quantity:   bundleData.Quantity,
			IsRequired: bundleData.IsRequired,
		}
		if err := db.Create(&bundleItem).Error; err != nil {
			return created, fmt.Errorf("failed creating bundle item for campaign %s: %w", bundleData.CampaignKey, err)
		}
		created++
	}

	return created, nil
}

func loadPromotionCampaignIDs(db *gorm.DB) (map[string]uuid.UUID, error) {
	result := make(map[string]uuid.UUID, len(demoPromotionCampaigns))
	for _, campaignData := range demoPromotionCampaigns {
		var campaign promomodels.PromotionCampaign
		if err := db.Where("name = ?", campaignData.Name).First(&campaign).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				continue
			}
			return nil, fmt.Errorf("failed loading campaign %s: %w", campaignData.Name, err)
		}
		result[campaignData.Key] = campaign.ID
	}

	return result, nil
}

func normalizeVoucher(code string) string {
	value := strings.TrimSpace(code)
	value = strings.Join(strings.Fields(value), " ")
	return strings.ToUpper(value)
}

func stringPtr(v string) *string {
	return &v
}
