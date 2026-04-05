# Data Model: Production-Grade Offers, Bundles, and Vouchers

## Entity: PromotionCampaign

Represents a configurable campaign for offers, bundles, or vouchers.

### Fields

- `id` (UUID, required, unique)
- `campaign_type` (enum: `offer`, `bundle`, `voucher`; required)
- `owner_type` (enum: `system_admin`, `store_owner`; required)
- `owner_id` (UUID, required for `store_owner`, nullable for `system_admin`)
- `scope_type` (enum: `application_wide`, `store_scoped`; required)
- `name` (string, required, 3-120 chars)
- `description` (string, optional)
- `status` (enum: `draft`, `active`, `paused`, `expired`, `retired`, `capped`; required)
- `starts_at` (timestamp with timezone, required)
- `ends_at` (timestamp with timezone, required, must be greater than `starts_at`)
- `is_first_order_only` (boolean, required)
- `priority` (integer, default 0)
- `is_stackable` (boolean, required)
- `global_usage_limit` (integer, optional)
- `per_customer_limit` (integer, optional)
- `per_order_limit` (integer, optional)
- `budget_cap_amount` (decimal, optional)
- `redeemed_count` (integer, default 0)
- `consumed_budget_amount` (decimal, default 0)
- `created_by` (UUID, required)
- `updated_by` (UUID, required)
- `created_at` (timestamp with timezone, required)
- `updated_at` (timestamp with timezone, required)

### Validation Rules

- Exactly one owner entity model: `owner_type=system_admin` or `owner_type=store_owner`.
- `scope_type=application_wide` allowed only when `owner_type=system_admin`.
- `scope_type=store_scoped` required when `owner_type=store_owner`.
- First-order application-wide free-shipping campaigns require `is_first_order_only=true` and shipping benefit configuration.

### State Transitions

- `draft -> active`
- `active -> paused`
- `paused -> active`
- `active -> expired` (time-driven)
- `active|paused -> retired`
- `active -> capped` (usage or budget cap reached)

## Entity: PromotionRuleSet

Defines campaign eligibility and compatibility constraints.

### Fields

- `id` (UUID, required, unique)
- `campaign_id` (UUID, required, references `PromotionCampaign.id`)
- `min_order_amount` (decimal, optional)
- `eligible_customer_segment` (string, optional)
- `eligible_locations` (list, optional)
- `eligible_channels` (list, optional)
- `included_item_ids` (list of UUID, optional)
- `excluded_item_ids` (list of UUID, optional)
- `included_category_ids` (list of UUID, optional)
- `excluded_category_ids` (list of UUID, optional)
- `compatibility_mode` (enum: `exclusive`, `stackable`; required)
- `created_at` (timestamp with timezone, required)
- `updated_at` (timestamp with timezone, required)

### Validation Rules

- Compatibility rule must be explicitly present for each campaign.
- Inclusion and exclusion sets for same item/category cannot overlap.

## Entity: OfferBenefit

Represents the discount/free-shipping effect for offer campaigns.

### Fields

- `id` (UUID, required, unique)
- `campaign_id` (UUID, required, references `PromotionCampaign.id`)
- `benefit_type` (enum: `percentage_discount`, `fixed_discount`, `free_shipping`; required)
- `benefit_value` (decimal, optional for free shipping)
- `max_discount_cap` (decimal, optional)
- `created_at` (timestamp with timezone, required)
- `updated_at` (timestamp with timezone, required)

### Validation Rules

- `benefit_value` required for percentage and fixed discount.
- `max_discount_cap` must be non-negative when present.

## Entity: BundleDefinition

Defines bundle composition and pricing policy.

### Fields

- `id` (UUID, required, unique)
- `campaign_id` (UUID, required, references `PromotionCampaign.id`)
- `bundle_type` (enum: `fixed_bundle`, `mix_and_match`; required)
- `pricing_mode` (enum: `fixed_price`, `percentage_discount`, `fixed_discount`; required)
- `pricing_value` (decimal, required)
- `min_selection_count` (integer, optional)
- `max_selection_count` (integer, optional)
- `created_at` (timestamp with timezone, required)
- `updated_at` (timestamp with timezone, required)

## Entity: BundleItem

Defines item composition constraints for bundles.

### Fields

- `id` (UUID, required, unique)
- `bundle_id` (UUID, required, references `BundleDefinition.id`)
- `item_id` (UUID, required)
- `category_id` (UUID, optional)
- `quantity` (integer, required, min 1)
- `is_required` (boolean, required)

## Entity: VoucherCode

Represents redeemable code instances for voucher campaigns.

### Fields

- `id` (UUID, required, unique)
- `campaign_id` (UUID, required, references `PromotionCampaign.id`)
- `code` (string, required, unique per campaign after normalization)
- `code_type` (enum: `shared`, `unique`; required)
- `assigned_customer_id` (UUID, optional)
- `status` (enum: `active`, `disabled`, `redeemed`, `expired`; required)
- `redeemed_count` (integer, default 0)
- `created_at` (timestamp with timezone, required)
- `updated_at` (timestamp with timezone, required)

### Validation Rules

- Code comparisons are case-insensitive after normalization.
- `assigned_customer_id` required for unique customer-assigned vouchers.

## Entity: RedemptionRecord

Immutable audit event for promotion eligibility decision and application.

### Fields

- `id` (UUID, required, unique)
- `campaign_id` (UUID, required)
- `campaign_snapshot_version` (string/integer, required)
- `order_id` (UUID, required)
- `customer_id` (UUID, required)
- `store_id` (UUID, required)
- `voucher_code_id` (UUID, optional)
- `decision_outcome` (enum: `applied`, `rejected`, `capped`, `ineligible`; required)
- `decision_reason` (string, required)
- `discount_amount` (decimal, required, default 0)
- `shipping_discount_amount` (decimal, required, default 0)
- `idempotency_key` (string, required)
- `created_at` (timestamp with timezone, required)

### Validation Rules

- One finalized applied record per `(order_id, campaign_id)`.
- `idempotency_key` uniqueness enforced per order checkout flow.

## Entity: CampaignPerformanceSnapshot

Aggregated daily analytics for campaign monitoring.

### Fields

- `id` (UUID, required, unique)
- `campaign_id` (UUID, required)
- `date` (date, required)
- `redemption_count` (integer, required)
- `invalid_attempt_count` (integer, required)
- `discount_spend_amount` (decimal, required)
- `attributable_revenue_amount` (decimal, required)
- `abuse_flag_count` (integer, required)
- `created_at` (timestamp with timezone, required)

## Relationships

- `PromotionCampaign 1:N PromotionRuleSet`
- `PromotionCampaign 1:1 OfferBenefit` (for offer campaigns)
- `PromotionCampaign 1:1 BundleDefinition` (for bundle campaigns)
- `BundleDefinition 1:N BundleItem`
- `PromotionCampaign 1:N VoucherCode` (for voucher campaigns)
- `PromotionCampaign 1:N RedemptionRecord`
- `PromotionCampaign 1:N CampaignPerformanceSnapshot`
