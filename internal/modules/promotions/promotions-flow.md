# Promotions Module Flow and Usage

## Overview

The promotions module provides campaign management plus checkout-time promotion evaluation and post-payment redemption commit.

Base route group: `/api/v1/promotions`

Available endpoint groups:

- Campaign management (`/campaigns`)
- Checkout promotion engine (`/checkout`)
- Performance analytics (`/performance`)

All routes are currently registered under auth + preferred language + `RequireAdminOrStoreOwner()` middleware in `cmd/api/main.go`, so an authenticated admin or store owner token is required.

---

## Endpoints at a Glance

1. `POST /api/v1/promotions/campaigns`
   - Create campaign in `draft` state.
2. `GET /api/v1/promotions/campaigns`
   - List campaigns with filters.
3. `GET /api/v1/promotions/campaigns/{campaignId}`
   - Get campaign details.
4. `POST /api/v1/promotions/campaigns/{campaignId}/status`
   - Change campaign status (`active`, `paused`, `retired`).
5. `POST /api/v1/promotions/checkout/evaluate`
   - Read-only preview of applicable promotions.
6. `POST /api/v1/promotions/checkout/commit`
   - Persist redemptions after payment (idempotent by key).
7. `GET /api/v1/promotions/performance`
   - Read performance snapshots.

---

## Full Runtime Flow

### Phase 1: Campaign Setup

1. Create campaign using `POST /campaigns`.
2. Campaign is stored as `draft`.
3. Business validation runs in service layer:
   - Type must be `offer | bundle | voucher`
   - Ownership/scope compatibility
   - Date validity (`ends_at` after `starts_at`)
   - Name length and limit values
4. Ownership policy runs (role vs owner_type/scope_type).

Result: campaign exists but is not yet applied at checkout.

### Phase 2: Campaign Activation

1. Call `POST /campaigns/{campaignId}/status` with `{"status":"active"}`.
2. Allowed transitions are enforced (for example `draft -> active`, `active -> paused`, `paused -> active`, and retirement).
3. Only active campaigns are considered by checkout evaluation.

### Phase 3: Checkout Preview (Read-Only)

1. Frontend calls `POST /checkout/evaluate` before payment.
2. Engine loads active campaigns.
3. Per campaign checks run:
   - Scope check (`application_wide` or matching `store_scoped` owner/store)
   - Optional ruleset checks (for example minimum order amount)
   - Type-specific evaluation:
     - Offer: calculate discount from benefit config
     - Bundle: calculate based on bundle pricing mode
     - Voucher: validate provided voucher codes
4. Offer conflict resolution selects the highest-value offer when multiple offers qualify.
5. Response returns:
   - `applied_promotions`
   - `rejected_promotions` with reasons
   - `total_discount`
   - `final_total`

Important: this endpoint does not consume limits and does not persist redemption.

### Phase 4: Payment Success Commit (Write)

1. After payment succeeds, backend calls `POST /checkout/commit` once.
2. Commit service validates IDs and campaign status.
3. Usage limits are enforced.
4. Redemption records are inserted with `idempotency_key`.
5. Duplicate replay (same idempotent context) is treated safely; commit continues without double counting.
6. Response returns committed count.

Important: do not call commit before payment confirmation.

### Phase 5: Reporting

1. Fetch snapshots via `GET /performance`.
2. Optionally filter by `campaign_id`.
3. Use returned metrics to monitor usage and ROI trends.

---

## How to Use from a Client App

Recommended sequence per campaign lifecycle:

1. Create campaign (`POST /campaigns`)
2. Activate campaign (`POST /campaigns/{id}/status`)
3. At checkout page load/update, evaluate (`POST /checkout/evaluate`)
4. On payment success webhook/handler, commit (`POST /checkout/commit`)
5. For dashboards, read performance (`GET /performance`)

---

## Request Shapes (Core)

### Create campaign

```json
{
  "campaign_type": "offer",
  "owner_type": "system_admin",
  "scope_type": "application_wide",
  "name": "Spring Offer",
  "starts_at": "2026-04-01T00:00:00Z",
  "ends_at": "2026-04-30T23:59:59Z",
  "is_first_order_only": false,
  "is_stackable": false
}
```

### Update status

```json
{
  "status": "active",
  "reason": "launch campaign"
}
```

### Evaluate checkout

```json
{
  "customer_id": "550e8400-e29b-41d4-a716-446655440010",
  "store_id": "550e8400-e29b-41d4-a716-446655440011",
  "voucher_codes": ["WELCOME10"],
  "subtotal": 250,
  "delivery_fee": 30
}
```

### Commit redemption

```json
{
  "order_id": "550e8400-e29b-41d4-a716-446655440012",
  "customer_id": "550e8400-e29b-41d4-a716-446655440010",
  "store_id": "550e8400-e29b-41d4-a716-446655440011",
  "idempotency_key": "checkout-550e8400-e29b-41d4-a716-446655440012",
  "applied_campaign_ids": ["550e8400-e29b-41d4-a716-446655440013"],
  "campaign_version_hint": "v1"
}
```

---

## Common Pitfalls

- Calling `commit` before payment success.
- Forgetting to activate a `draft` campaign.
- Passing store-scoped campaign with non-matching store context.
- Reusing a weak/non-unique idempotency key.
- Treating `evaluate` as persistent state (it is preview only).

---

## Source References

- Routes: `internal/modules/promotions/handlers/routes.go`
- Handlers: `internal/modules/promotions/handlers/*.go`
- Core services: `internal/modules/promotions/service/*.go`
- Promotion wiring/middleware: `cmd/api/main.go`
