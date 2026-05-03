package models

type CampaignType string

const (
	CampaignTypeOffer   CampaignType = "offer"
	CampaignTypeBundle  CampaignType = "bundle"
	CampaignTypeVoucher CampaignType = "voucher"
)

type OwnerType string

const (
	OwnerTypeSystemAdmin OwnerType = "system_admin"
	OwnerTypeStoreOwner  OwnerType = "store_owner"
)

type ScopeType string

const (
	ScopeTypeApplicationWide ScopeType = "application_wide"
	ScopeTypeStoreScoped     ScopeType = "store_scoped"
)

type CampaignStatus string

const (
	CampaignStatusDraft   CampaignStatus = "draft"
	CampaignStatusActive  CampaignStatus = "active"
	CampaignStatusPaused  CampaignStatus = "paused"
	CampaignStatusExpired CampaignStatus = "expired"
	CampaignStatusRetired CampaignStatus = "retired"
	CampaignStatusCapped  CampaignStatus = "capped"
)

type CompatibilityMode string

const (
	CompatibilityModeExclusive CompatibilityMode = "exclusive"
	CompatibilityModeStackable CompatibilityMode = "stackable"
)

type BenefitType string

const (
	BenefitTypePercentageDiscount BenefitType = "percentage_discount"
	BenefitTypeFixedDiscount      BenefitType = "fixed_discount"
	BenefitTypeFreeShipping       BenefitType = "free_shipping"
)

func (bt BenefitType) IsStackable() bool {
	switch bt {
	case BenefitTypeFreeShipping:
		return false
	default:
		return true
	}
}

type BundleType string

const (
	BundleTypeFixed       BundleType = "fixed_bundle"
	BundleTypeMixAndMatch BundleType = "mix_and_match"
)

type BundlePricingMode string

const (
	BundlePricingFixedPrice         BundlePricingMode = "fixed_price"
	BundlePricingPercentageDiscount BundlePricingMode = "percentage_discount"
	BundlePricingFixedDiscount      BundlePricingMode = "fixed_discount"
)

type VoucherCodeType string

const (
	VoucherCodeTypeShared VoucherCodeType = "shared"
	VoucherCodeTypeUnique VoucherCodeType = "unique"
)

type VoucherCodeStatus string

const (
	VoucherCodeStatusActive   VoucherCodeStatus = "active"
	VoucherCodeStatusDisabled VoucherCodeStatus = "disabled"
	VoucherCodeStatusRedeemed VoucherCodeStatus = "redeemed"
	VoucherCodeStatusExpired  VoucherCodeStatus = "expired"
)

type DecisionOutcome string

const (
	DecisionOutcomeApplied    DecisionOutcome = "applied"
	DecisionOutcomeRejected   DecisionOutcome = "rejected"
	DecisionOutcomeCapped     DecisionOutcome = "capped"
	DecisionOutcomeIneligible DecisionOutcome = "ineligible"
)
