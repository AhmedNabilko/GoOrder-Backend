# Promotions API Documentation

## Overview

Promotions APIs manage campaign lifecycle and apply promotions during checkout.

Base URL: `http://localhost:8080`

Base path: `/api/v1/promotions`

Authentication: Bearer token required.

Current route middleware in server setup requires admin or store owner role.

## Headers

| Header | Required | Description |
|--------|----------|-------------|
| `Authorization` | Yes | `Bearer <access_token>` |
| `Accept-Language` | No | `en` or `ar` (default `en`) |
| `Content-Type` | For POST | `application/json` |

---

## 1) Create Campaign

**POST** `/api/v1/promotions/campaigns`

Creates a new promotion campaign in `draft` state.

### Request Body

| Field | Type | Required | Validation |
|------|------|----------|-----------|
| `campaign_type` | string | Yes | `offer` \/ `bundle` \/ `voucher` |
| `owner_type` | string | Yes | `system_admin` \/ `store_owner` |
| `owner_id` | string(UUID) | No | Required for store owner campaigns |
| `scope_type` | string | Yes | `application_wide` \/ `store_scoped` |
| `name` | string | Yes | min 3, max 120 |
| `description` | string | No | optional |
| `starts_at` | string | Yes | RFC3339 datetime |
| `ends_at` | string | Yes | RFC3339 datetime, after `starts_at` |
| `is_first_order_only` | boolean | No | default false |
| `is_stackable` | boolean | No | default false |

### Example Request

```json
{
  "campaign_type": "offer",
  "owner_type": "system_admin",
  "scope_type": "application_wide",
  "name": "Spring Campaign",
  "description": "Seasonal discount",
  "starts_at": "2026-04-01T00:00:00Z",
  "ends_at": "2026-04-30T23:59:59Z",
  "is_first_order_only": false,
  "is_stackable": false
}
```

### Success Response (201)

```json
{
  "success": true,
  "message": "Campaign created successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440013",
    "campaign_type": "offer",
    "owner_type": "system_admin",
    "scope_type": "application_wide",
    "status": "draft",
    "name": "Spring Campaign"
  }
}
```

---

## 2) List Campaigns

**GET** `/api/v1/promotions/campaigns`

Returns campaigns, optionally filtered.

### Query Parameters

| Param | Type | Required | Values |
|------|------|----------|--------|
| `status` | string | No | `draft`, `active`, `paused`, `expired`, `retired`, `capped` |
| `owner_type` | string | No | `system_admin`, `store_owner` |
| `scope_type` | string | No | `application_wide`, `store_scoped` |
| `campaign_type` | string | No | `offer`, `bundle`, `voucher` |
| `search` | string | No | partial name search |

### Example

`GET /api/v1/promotions/campaigns?status=active&campaign_type=offer`

---

## 3) Get Campaign by ID

**GET** `/api/v1/promotions/campaigns/{campaignId}`

Returns one campaign.

### Path Parameters

| Param | Type | Required |
|------|------|----------|
| `campaignId` | UUID string | Yes |

### Errors

- `400` invalid campaign UUID
- `404` campaign not found

---

## 4) Update Campaign Status

**POST** `/api/v1/promotions/campaigns/{campaignId}/status`

Supported target statuses:

- `active`
- `paused`
- `retired`

### Request Body

```json
{
  "status": "active",
  "reason": "launch campaign"
}
```

### Notes

- `retired` is terminal in business flow.
- Invalid transition returns `400`.

---

## 5) Evaluate Promotions (Preview)

**POST** `/api/v1/promotions/checkout/evaluate`

Read-only calculation of applicable promotions.

### Request Body

| Field | Type | Required | Validation |
|------|------|----------|-----------|
| `customer_id` | UUID string | Yes | `uuid` |
| `store_id` | UUID string | Yes | `uuid` |
| `voucher_codes` | string[] | No | optional |
| `subtotal` | number | Yes | `>= 0` |
| `delivery_fee` | number | Yes | `>= 0` |

### Example Request

```json
{
  "customer_id": "550e8400-e29b-41d4-a716-446655440010",
  "store_id": "550e8400-e29b-41d4-a716-446655440011",
  "voucher_codes": ["WELCOME10"],
  "subtotal": 250,
  "delivery_fee": 30
}
```

### Success Response (200)

```json
{
  "success": true,
  "message": "Checkout promotions evaluated",
  "data": {
    "applied_promotions": [
      {
        "campaign_id": "550e8400-e29b-41d4-a716-446655440013",
        "campaign_type": "offer",
        "owner_type": "system_admin",
        "applied_discount": 25,
        "reason": "highest-value-eligible-offer"
      }
    ],
    "rejected_promotions": [
      {
        "campaign_id": "550e8400-e29b-41d4-a716-446655440014",
        "reason_code": "offer_conflict",
        "reason_message": "Higher-value offer selected"
      }
    ],
    "total_discount": 25,
    "final_total": 255
  }
}
```

### Behavior Notes

- Evaluates only active campaigns.
- Applies scope and ruleset checks.
- Offers are conflict-resolved by highest discount value.
- Does not persist redemption data.

---

## 6) Commit Redemptions (After Payment)

**POST** `/api/v1/promotions/checkout/commit`

Finalizes redemption records after successful payment.

### Request Body

| Field | Type | Required | Validation |
|------|------|----------|-----------|
| `order_id` | UUID string | Yes | `uuid` |
| `customer_id` | UUID string | Yes | `uuid` |
| `store_id` | UUID string | Yes | `uuid` |
| `idempotency_key` | string | Yes | non-empty |
| `applied_campaign_ids` | string[] | Yes | min length 1 |
| `campaign_version_hint` | string | No | optional |

### Example Request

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

### Success Response (200)

```json
{
  "success": true,
  "message": "Promotion redemption committed",
  "data": {
    "committed_count": 1,
    "order_id": "550e8400-e29b-41d4-a716-446655440012"
  }
}
```

### Behavior Notes

- Call exactly once per successful payment.
- Commit validates campaign is still active.
- Enforces usage limits.
- Uses idempotency to prevent double counting on retries.

---

## 7) List Performance Snapshots

**GET** `/api/v1/promotions/performance`

Returns campaign performance snapshots.

### Query Parameters

| Param | Type | Required | Description |
|------|------|----------|-------------|
| `campaign_id` | UUID string | No | filter by campaign |

### Example

`GET /api/v1/promotions/performance?campaign_id=550e8400-e29b-41d4-a716-446655440013`

---

## Error Patterns

Common responses:

- `400` invalid UUID, invalid transition, invalid payload
- `401` unauthenticated
- `403` insufficient permissions or forbidden scope
- `404` missing campaign
- `500` internal service/repository failures

Example format:

```json
{
  "success": false,
  "error": {
    "code": "BAD_REQUEST",
    "message": "Invalid campaign ID"
  }
}
```

---

## Integration Checklist

1. Create campaign (draft).
2. Activate campaign.
3. Use evaluate endpoint at checkout screen.
4. Commit only after payment success.
5. Reuse same idempotency key for retries of same order.
6. Use performance endpoint for dashboards.
