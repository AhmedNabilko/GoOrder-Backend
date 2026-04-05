# Promotions Module

This module handles offers, bundles, and vouchers.

## Scope

- Campaign lifecycle management
- Promotion eligibility and checkout evaluation
- Redemption audit records and cap enforcement
- Performance and abuse monitoring foundations

## Layering

- `handlers` for HTTP transport
- `service` for business rules
- `repository` for persistence
- `models` for database entities
- `dto` for request/response contracts

## Usage Examples

- Create campaign: `POST /api/v1/promotions/campaigns`
- List campaigns: `GET /api/v1/promotions/campaigns?status=active&campaign_type=offer`
- Get campaign: `GET /api/v1/promotions/campaigns/{campaignId}`
- Activate campaign: `POST /api/v1/promotions/campaigns/{campaignId}/activate`
- Evaluate checkout: `POST /api/v1/promotions/checkout/evaluate`
- Commit redemption: `POST /api/v1/promotions/checkout/commit`
- View performance: `GET /api/v1/promotions/performance?campaign_id={uuid}`
