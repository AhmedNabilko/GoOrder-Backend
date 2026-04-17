# Implementation Plan: Public Promotion API

This plan details the implementation of a high-performance, public-facing API for the Promotion module in the GoOrder backend.

## User Review Required

> [!IMPORTANT]
> The `/public` endpoints will be completely unauthenticated to support high-traffic browsing. Caching is critical to protect the database.

## Technical Context

- **Tech Stack**: Go 1.25.0, Fiber v2, GORM, Redis.
- **Guardrails**: Status check (`active`), Time check (`StartsAt` to `EndsAt`), and Global Limit check (`UsedCount < GlobalLimit`).
- **Caching**: Cache-aside with Redis (5-minute TTL). Keys prefixed with `promotion:public:`.

## Proposed Changes

### DTOs
#### [MODIFY] [campaign_dto.go](file:///d:/PC/Project/Go-Orders/GoOrder-Backend/internal/modules/promotion/dto/campaign_dto.go)
- Add `OfferDetails` struct.
- Add `PublicCampaignResponse` struct.
- Add `ValidateCodeRequest` struct.

### Repositories
#### [MODIFY] [interface.go](file:///d:/PC/Project/Go-Orders/GoOrder-Backend/internal/modules/promotion/repository/interface.go)
- Add `GetCampaignsByItemID(ctx context.Context, itemID uuid.UUID) ([]*models.Campaign, error)` to `ItemRepository`.
#### [MODIFY] [item_repository.go](file:///d:/PC/Project/Go-Orders/GoOrder-Backend/internal/modules/promotion/repository/item_repository.go)
- Implement `GetCampaignsByItemID`.

### Service Layer
#### [NEW] [public_service.go](file:///d:/PC/Project/Go-Orders/GoOrder-Backend/internal/modules/promotion/service/public/campaign_service.go)
- Implement `PublicCampaignService` with the following methods:
  - `ListStoreCampaigns`
  - `GetCampaign` (Cache-aside)
  - `ValidateCode`
  - `GetItemCampaigns`
  - `VerifyItemOffer`
- Include a helper `ensureActivePublic(campaign *models.Campaign) error`.

### Handler Layer
#### [NEW] [public_handler.go](file:///d:/PC/Project/Go-Orders/GoOrder-Backend/internal/modules/promotion/handlers/public/campaign_handler.go)
- Implement HTTP handlers for the public endpoints.
- Register routes under `/api/v1/public`.

## Phase 1: Foundation & Repositories
- Update DTOs.
- Update `ItemRepository` interface and implementation.

## Phase 2: Service & Handlers
- Implement `PublicCampaignService` with caching and guardrails.
- Implement `PublicCampaignHandler`.
- Register routes in `internal/modules/promotion/module.go` (if it exists) or `main.go`.

## Verification Plan

### Automated Tests
- `go test ./internal/modules/promotion/service/public/...`
- `go test ./internal/modules/promotion/handlers/public/...`

### Manual Verification
- Use `curl` to verify each public endpoint.
- Verify cache hits/misses in Redis logs or by observing response times.
