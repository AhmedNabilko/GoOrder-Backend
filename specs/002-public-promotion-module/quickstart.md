# Quickstart: Public Promotion API

## Prerequisites
- Redis running (`make docker-up`).
- Database migrated and seeded with test campaigns.

## Testing with cURL

### 1. List Campaigns for a Store
```bash
curl -X GET "http://localhost:8080/api/v1/public/stores/{store_id}/campaigns?lang=en"
```

### 2. Validate a Code
```bash
curl -X POST "http://localhost:8080/api/v1/public/campaigns/validate-code" \
     -H "Content-Type: application/json" \
     -d '{"code": "SUMMER50"}'
```

### 3. Verify Offer for Item
```bash
curl -X GET "http://localhost:8080/api/v1/public/items/{item_id}/offer?code=SUMMER50"
```

## Development Notes
- The public endpoints are located at `/api/v1/public/...`.
- All endpoints apply **Strict Public Guardrails**:
  - `status == active`
  - `now` between `starts_at` and `ends_at`
  - `UsedCount < GlobalLimit`
- Caching is managed via Redis with a 5-minute TTL.
