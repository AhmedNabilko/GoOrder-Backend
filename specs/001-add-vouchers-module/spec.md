# Feature Specification: Add Vouchers Module

**Feature Branch**: `001-add-vouchers-module`  
**Created**: 2026-04-01  
**Status**: Draft  
**Input**: User description: "I want to add vouchers also to the system."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Create and Govern Voucher Campaigns (Priority: P1)

A business manager creates voucher campaigns with code format, discount type, validity period, redemption rules, and lifecycle controls so promotions can be launched safely and predictably.

**Why this priority**: Voucher value starts with reliable campaign setup and governance; without this, redemption and customer experience cannot be trusted.

**Independent Test**: Can be fully tested by creating voucher campaigns with different constraints, moving them through lifecycle states, and verifying only valid active campaigns are redeemable.

**Acceptance Scenarios**:

1. **Given** a manager with voucher permissions, **When** they create a voucher campaign with complete valid rules, **Then** the campaign is saved and available for activation.
2. **Given** an active voucher campaign, **When** the manager pauses or retires it, **Then** new redemptions are blocked immediately while historical redemptions remain visible.
3. **Given** a voucher campaign reaches its end date, **When** a customer attempts redemption, **Then** the system rejects the code with an expired reason.

---

### User Story 2 - Redeem Voucher Codes in Checkout (Priority: P2)

A customer enters a voucher code during cart or checkout and receives immediate confirmation of eligibility, discount impact, and final payable amount.

**Why this priority**: This is the primary customer outcome and directly affects conversion, trust, and perceived fairness.

**Independent Test**: Can be fully tested by submitting valid, invalid, expired, and ineligible voucher codes and verifying decision outcomes and pricing breakdown.

**Acceptance Scenarios**:

1. **Given** a cart that meets voucher rules, **When** the customer enters a valid active code, **Then** the discount is applied and the final total is updated.
2. **Given** a cart that violates voucher rules, **When** the customer enters an otherwise valid code, **Then** the system rejects it with a specific eligibility message.
3. **Given** a successful voucher application, **When** order payment is confirmed, **Then** the redemption is finalized and usage counters are updated.

---

### User Story 3 - Prevent Abuse and Misuse (Priority: P3)

The business enforces per-customer, per-campaign, and global voucher limits, while detecting suspicious redemption patterns to reduce revenue leakage.

**Why this priority**: Production-grade voucher systems must guard against code sharing abuse and accidental overspending.

**Independent Test**: Can be fully tested by simulating repeated redemption attempts across customers, devices, and channels, then validating limits and abuse flags.

**Acceptance Scenarios**:

1. **Given** a voucher with one-use-per-customer rule, **When** the same customer attempts a second redemption, **Then** the system denies redemption with a usage-limit reason.
2. **Given** a campaign with a total redemption cap, **When** concurrent checkouts approach the cap, **Then** only allowed redemptions are finalized and excess attempts are rejected.
3. **Given** abnormal voucher usage concentration, **When** configured abuse thresholds are crossed, **Then** the campaign is flagged for business review.

---

### User Story 4 - Monitor Voucher Performance (Priority: P4)

A manager tracks voucher uptake, discount spend, and attributable revenue so campaigns can be optimized and underperforming vouchers can be retired.

**Why this priority**: Ongoing optimization and financial control are required for long-term business impact.

**Independent Test**: Can be fully tested by running voucher campaigns and verifying that reporting views show accurate usage and impact metrics.

**Acceptance Scenarios**:

1. **Given** active and historical voucher campaigns, **When** the manager views campaign insights, **Then** they see usage, discount cost, and revenue contribution per campaign.
2. **Given** a selected date range, **When** the manager filters voucher analytics, **Then** reported metrics update to that period consistently.

### Edge Cases

- A voucher code is entered with different letter casing or surrounding spaces.
- A voucher is valid at cart stage but becomes invalid after item, address, or channel change before payment.
- A fixed-amount voucher exceeds the eligible line-item value.
- Two customers attempt to redeem the final available voucher allocation at nearly the same time.
- A voucher campaign is deactivated while a checkout session is in progress.
- A redeemed order is cancelled or refunded and voucher usage should be reconciled according to policy.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST allow authorized business users to create, edit, activate, pause, and retire voucher campaigns.
- **FR-002**: System MUST support voucher benefits including percentage discount, fixed amount discount, and free delivery.
- **FR-003**: System MUST support voucher code strategies for both single shared code campaigns and unique per-customer codes.
- **FR-004**: System MUST validate voucher campaign configuration before activation and block invalid setups with clear correction guidance.
- **FR-005**: System MUST allow campaign eligibility rules based on validity dates, order value thresholds, included or excluded items/categories, customer segments, location, and sales channel.
- **FR-006**: System MUST evaluate voucher eligibility consistently at cart and checkout for identical inputs.
- **FR-007**: System MUST support configurable voucher usage limits including per-customer, per-order, per-campaign, and global limits.
- **FR-008**: System MUST enforce voucher budget or redemption caps and stop new redemptions when limits are reached.
- **FR-009**: System MUST provide customers immediate, human-readable feedback for accepted and rejected voucher attempts.
- **FR-010**: System MUST show a transparent price breakdown including subtotal, voucher discount, and final payable total.
- **FR-011**: System MUST finalize voucher redemption only after successful order confirmation and prevent duplicate finalization for the same order.
- **FR-012**: System MUST maintain immutable voucher redemption history including code, campaign, customer context, order reference, discount value, and decision reason.
- **FR-013**: System MUST support configurable compatibility behavior between vouchers and other promotion types (exclusive or stackable).
- **FR-014**: System MUST apply deterministic selection rules when multiple eligible discounts compete so outcomes are predictable and explainable.
- **FR-015**: System MUST detect and flag suspicious voucher usage patterns based on configurable thresholds.
- **FR-016**: System MUST provide voucher performance insights including redemptions, discount spend, attributable revenue, and invalid attempt trends.

### Assumptions

- Voucher management is performed by existing authenticated back-office users with role-based permissions.
- Voucher codes are case-insensitive for customer entry and normalized before validation.
- Voucher redemption policies for cancelled or refunded orders follow existing financial reconciliation standards in the business.
- Voucher behavior coexists with existing offers and bundles module and uses shared promotion governance concepts.

### Key Entities *(include if feature involves data)*

- **Voucher Campaign**: A promotion definition containing voucher type, status, validity, targeting rules, compatibility policy, and usage controls.
- **Voucher Code**: A redeemable token linked to a campaign, with state and optional assignment to a specific customer.
- **Voucher Redemption**: An immutable event recording validation outcome, discount granted, associated order, and audit metadata.
- **Voucher Limit Policy**: Rules defining customer-level and campaign-level redemption ceilings.
- **Voucher Performance Snapshot**: Aggregated campaign metrics for usage, spend, revenue impact, and rejection patterns.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 95% of business users can configure and activate a standard voucher campaign in 5 minutes or less without assistance.
- **SC-002**: 99% of valid voucher redemption attempts are processed with correct discount outcomes on first attempt.
- **SC-003**: 98% of rejected voucher attempts return a clear rejection reason that users can understand immediately.
- **SC-004**: Voucher-related pricing discrepancy incidents remain below 0.1% of voucher-influenced orders per month.
- **SC-005**: 100% of finalized voucher redemptions are traceable to a single order and campaign in audit records.
- **SC-006**: Business users can access prior-day voucher performance metrics for all active campaigns by start of business day.
