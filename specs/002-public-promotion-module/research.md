# Research: Public Promotion API

## Objectives
- Integrate public-facing promotion endpoints with high-concurrency support.
- Implement strict guardrails for status, timing, and global limits.
- utilize cache-aside strategy for performance.

## Findings

### Existing Infrastructure
- **Module**: `internal/modules/promotion`
- **Models**: `Campaign`, `CampaignTranslation`, `CampaignCode`, `CampaignItem`.
- **Service**: Base logic is in `service/campaign_service.go`. Admin and StoreOwner have their own sub-packages.
- **Repository**: Repositories for Campaigns, Codes, and Items are well-isolated.
- **Cache**: A `RedisClient` is available in `internal/pkg/cache`.

### Guardrails Implementation
The **Strict Public Guardrails** should be implemented as a helper function:
```go
func IsCampaignActivePublic(c *models.Campaign) bool {
    now := time.Now()
    return c.Status == "active" &&
        !c.StartsAt.After(now) &&
        !c.EndsAt.Before(now) &&
        (c.GlobalLimit == 0 || c.UsedCount < c.GlobalLimit)
}
```

### Caching Strategy
- `GetCampaignByID` in `campaign_service.go` already implements cache-aside.
- We will extend this to public responses, possibly with a separate cache key prefix `campaign:public:`.

### Endpoint Refinement
1. **GET /public/stores/{store_id}/campaigns**:
   - Reuse `CampaignRepository.ListFull` with `status=active`.
   - Filter results in service based on time and global limit.
2. **GET /public/campaigns/{id}**:
   - Reuse `GetCampaignByID` but adapt for `PublicCampaignResponse`.
3. **POST /public/campaigns/validate-code**:
   - Use `CodeRepository.GetCampaignByCode`.
   - Apply guardrails.
4. **GET /public/items/{item_id}/campaigns**:
   - Add `GetCampaignsByItemID` to `ItemRepository`.
5. **GET /public/items/{item_id}/offer**:
   - Combine code lookup or ID lookup with `CampaignItem` mapping check.

## Decision Summary
- **Package Structure**: New `internal/modules/promotion/service/public` and `internal/modules/promotion/handlers/public`.
- **DTOs**: Expand `internal/modules/promotion/dto/campaign_dto.go`.
- **Repository**: Add 1 method to `ItemRepository`.
