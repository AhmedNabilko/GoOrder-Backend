# Quickstart: Offers, Bundles, and Vouchers Module

## Goal

Validate end-to-end behavior for campaign lifecycle, checkout evaluation, and redemption commit with both store-scoped and application-wide ownership.

## Prerequisites

- Infrastructure services are running (PostgreSQL and Redis).
- Migrations are applied.
- API server is running locally.
- A system admin account and at least one store owner account exist.

## 1) Create Campaign Drafts

Create three campaigns:

1. Application-wide offer (system admin): first-order free shipping.
2. Store-scoped offer (store owner): fixed discount for minimum order value.
3. Voucher campaign: shared code with per-customer usage limit.

Expected result:

- All campaigns are created in `draft` state with valid ownership and scope constraints.

## 2) Activate Campaigns

Activate each campaign using lifecycle endpoint actions.

Expected result:

- Status transitions are valid and auditable.
- Non-admin users cannot activate or manage application-wide campaigns.

## 3) Evaluate Checkout (Conflict Case)

Run checkout evaluation where customer is eligible for both:

- Application-wide admin offer
- Store-scoped owner offer

Expected result:

- If offers conflict, only the single highest-value eligible offer is applied.
- Response includes transparent pricing breakdown and rejected reason codes where applicable.

## 4) Evaluate Voucher Edge Cases

Test voucher submissions with:

- valid code
- expired code
- ineligible cart
- usage limit exceeded

Expected result:

- Deterministic outcomes with clear reason messages.
- Totals remain unchanged on rejected attempts.

## 5) Commit Redemption Idempotently

Commit promotions for a successful order using an idempotency key; repeat same commit request.

Expected result:

- First call commits redemption records.
- Repeated call does not duplicate redemption finalization.

## 6) Verify Cap and Concurrency Behavior

Simulate concurrent checkout attempts near global usage/budget cap.

Expected result:

- No redemptions exceed caps.
- Excess attempts are rejected with cap-related reason codes.

## 7) Validate Reporting Signals

Review campaign performance metrics for the test period.

Expected result:

- Redemption count, discount spend, attributable revenue, and invalid attempt trends are available for each campaign type.

## Sample API Payloads

### Create campaign (admin application-wide first-order free shipping)

```json
{
  "campaign_type": "offer",
  "owner_type": "system_admin",
  "scope_type": "application_wide",
  "name": "First order free shipping",
  "description": "Global free shipping for first completed order",
  "starts_at": "2026-04-02T00:00:00Z",
  "ends_at": "2026-05-02T00:00:00Z",
  "is_first_order_only": true,
  "is_stackable": false
}
```

### Evaluate checkout

```json
{
  "customer_id": "7e2d9f17-5b77-4efd-a8d6-fc5cd5f2a901",
  "store_id": "0d0c8791-8f55-4c09-b5d7-d7481a33d219",
  "voucher_codes": ["FIRST50"],
  "subtotal": 120,
  "delivery_fee": 15
}
```

### Commit redemption

```json
{
  "order_id": "af1d4b8b-d7df-4d4e-9953-0b6d02315ef3",
  "customer_id": "7e2d9f17-5b77-4efd-a8d6-fc5cd5f2a901",
  "store_id": "0d0c8791-8f55-4c09-b5d7-d7481a33d219",
  "idempotency_key": "checkout-af1d4b8b-1",
  "applied_campaign_ids": ["e0512f24-5474-4ad5-b4b0-71dbd5380f37"]
}
```
