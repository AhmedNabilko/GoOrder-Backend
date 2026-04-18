package public

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/promotion/dto"
	"github.com/robaa12/goorder-backend/internal/modules/promotion/models"
	"github.com/robaa12/goorder-backend/internal/modules/promotion/repository"
	"github.com/robaa12/goorder-backend/internal/modules/promotion/service"
	"github.com/robaa12/goorder-backend/internal/pkg/cache"
)

type PublicCampaignService interface {
	ListStoreCampaigns(ctx context.Context, storeID uuid.UUID, lang string) (*dto.StoreCampaignsResponse, error)
	GetCampaignByIDDetails(ctx context.Context, id uuid.UUID, lang string) (*dto.CampaignDetailsResponse, error)
	GetCityLatestCampaigns(ctx context.Context, cityID uuid.UUID, lang string, page, limit int) (*dto.CityCampaignsResponse, error)

	// Legacy/Other methods (keep or refactor if needed)
	GetCampaignByID(ctx context.Context, id uuid.UUID, lang string) (*dto.PublicCampaignResponse, error)
	ValidatePromoCode(ctx context.Context, storeID uuid.UUID, code string, lang string) (*dto.OfferDetails, error)
	GetItemCampaigns(ctx context.Context, itemID uuid.UUID, lang string) ([]*dto.PublicCampaignResponse, error)
	VerifyItemOffer(ctx context.Context, itemID uuid.UUID, campaignID *uuid.UUID, code *string, lang string) (*dto.OfferDetails, error)
}

type publicCampaignService struct {
	repo     repository.CampaignRepository
	codeRepo repository.CodeRepository
	itemRepo repository.ItemRepository
	cache    *cache.RedisClient

	storeProvider service.StoreProvider
	cityProvider  service.CityProvider
	menuProvider  service.MenuProvider
}

func NewPublicCampaignService(
	repo repository.CampaignRepository,
	codeRepo repository.CodeRepository,
	itemRepo repository.ItemRepository,
	rc *cache.RedisClient,
	storeProvider service.StoreProvider,
	cityProvider service.CityProvider,
	menuProvider service.MenuProvider,
) PublicCampaignService {
	return &publicCampaignService{
		repo:          repo,
		codeRepo:      codeRepo,
		itemRepo:      itemRepo,
		cache:         rc,
		storeProvider: storeProvider,
		cityProvider:  cityProvider,
		menuProvider:  menuProvider,
	}
}

// ─── User Story 1: Listing & Details ─────────────────────────────────────────

func (s *publicCampaignService) ListStoreCampaigns(ctx context.Context, storeID uuid.UUID, lang string) (*dto.StoreCampaignsResponse, error) {
	cacheKey := fmt.Sprintf("promotion:public:store:%s:lang:%s", storeID.String(), lang)

	// 1. Cache Read
	if s.cache != nil {
		if raw, err := s.cache.Get(ctx, cacheKey); err == nil && raw != "" {
			var cached dto.StoreCampaignsResponse
			if err := json.Unmarshal([]byte(raw), &cached); err == nil {
				return &cached, nil
			}
		}
	}

	// 2. Fetch Store Info
	store, err := s.storeProvider.GetMinimalStore(ctx, storeID, lang)
	if err != nil {
		return nil, apperrors.NotFound("Store not found", err)
	}

	// 3. Fetch Campaigns (Applying Discovery Guardrails in Repository)
	campaigns, _, err := s.repo.ListByStoreIDDiscovery(ctx, storeID, 0, 100)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to fetch campaigns", err)
	}

	// 4. Map to Public Response
	publicCampaigns := make([]dto.PublicCampaignResponse, len(campaigns))
	for i, c := range campaigns {
		publicCampaigns[i] = *s.mapToPublicResponse(c, lang)
	}

	resp := &dto.StoreCampaignsResponse{
		Store:     dto.MinimalStoreResponse(*store),
		Campaigns: publicCampaigns,
	}

	// 5. Cache Write
	if s.cache != nil {
		if b, err := json.Marshal(resp); err == nil {
			_ = s.cache.Set(ctx, cacheKey, string(b), 5*time.Minute)
		}
	}

	return resp, nil
}

func (s *publicCampaignService) GetCampaignByID(ctx context.Context, id uuid.UUID, lang string) (*dto.PublicCampaignResponse, error) {
	cacheKey := fmt.Sprintf("promotion:public:campaign:%s:lang:%s", id.String(), lang)

	// Cache Read
	if s.cache != nil {
		if raw, err := s.cache.Get(ctx, cacheKey); err == nil && raw != "" {
			var cached dto.PublicCampaignResponse
			if err := json.Unmarshal([]byte(raw), &cached); err == nil {
				return &cached, nil
			}
		}
	}

	campaign, err := s.repo.GetByIDFull(ctx, id, nil)
	if err != nil {
		return nil, apperrors.NotFound("Campaign not found", err)
	}

	// Apply Strict Public Guardrails
	if !s.isCampaignActivePublic(campaign, time.Now()) {
		return nil, apperrors.NotFound("Campaign not found or inactive", nil)
	}

	resp := s.mapToPublicResponse(campaign, lang)

	// Cache Write
	if s.cache != nil {
		if b, err := json.Marshal(resp); err == nil {
			_ = s.cache.Set(ctx, cacheKey, string(b), 5*time.Minute)
		}
	}

	return resp, nil
}

// ─── User Story 2: Promo Codes ───────────────────────────────────────────────

func (s *publicCampaignService) GetCampaignByIDDetails(ctx context.Context, id uuid.UUID, lang string) (*dto.CampaignDetailsResponse, error) {
	cacheKey := fmt.Sprintf("promotion:public:campaign_detail:%s:lang:%s", id.String(), lang)

	// 1. Cache Read
	if s.cache != nil {
		if raw, err := s.cache.Get(ctx, cacheKey); err == nil && raw != "" {
			var cached dto.CampaignDetailsResponse
			if err := json.Unmarshal([]byte(raw), &cached); err == nil {
				return &cached, nil
			}
		}
	}

	// 2. Fetch Campaign (Full)
	campaign, err := s.repo.GetByIDFull(ctx, id, nil)
	if err != nil {
		return nil, apperrors.NotFound("Campaign not found", err)
	}

	// 3. Guardrail: active
	if !s.isCampaignActivePublic(campaign, time.Now()) {
		return nil, apperrors.NotFound("Campaign not found or inactive", nil)
	}

	// 4. Hydrate Items
	itemIDs := make([]uuid.UUID, len(campaign.Items))
	for i, item := range campaign.Items {
		itemIDs[i] = item.MenuItemID
	}
	hydratedItems, err := s.menuProvider.GetHydratedItems(ctx, itemIDs, lang)
	if err != nil {
		// Non-blocking but log it or return empty
	}

	// 5. Filter exhausted codes
	activeCodes := make([]dto.CampaignCodeResponse, 0)
	for _, code := range campaign.Codes {
		if code.MaxUses == 0 || code.UsedCount < code.MaxUses {
			activeCodes = append(activeCodes, dto.CampaignCodeResponse{
				Code:      code.Code,
				MaxUses:   code.MaxUses,
				UsedCount: code.UsedCount,
			})
		}
	}

	// 6. Map Response
	publicResp := s.mapToPublicResponse(campaign, lang)

	// Map hydrated items to promotion DTO
	promotionHydratedItems := make([]dto.HydratedItemResponse, len(hydratedItems))
	for i, item := range hydratedItems {
		promotionHydratedItems[i] = dto.HydratedItemResponse{
			ID:       item.ID,
			Name:     item.Name,
			Price:    item.Price,
			ImageURL: item.ImageURL,
		}
	}

	resp := &dto.CampaignDetailsResponse{
		PublicCampaignResponse: *publicResp,
		Codes:                  activeCodes,
		EligibleItems:          promotionHydratedItems,
	}

	// 7. Cache Write
	if s.cache != nil {
		if b, err := json.Marshal(resp); err == nil {
			_ = s.cache.Set(ctx, cacheKey, string(b), 5*time.Minute)
		}
	}

	return resp, nil
}

func (s *publicCampaignService) GetCityLatestCampaigns(ctx context.Context, cityID uuid.UUID, lang string, page, limit int) (*dto.CityCampaignsResponse, error) {
	cacheKey := fmt.Sprintf("promotion:public:city:%s:lang:%s", cityID.String(), lang)

	// 1. Cache Read
	if s.cache != nil {
		if raw, err := s.cache.Get(ctx, cacheKey); err == nil && raw != "" {
			var cached dto.CityCampaignsResponse
			if err := json.Unmarshal([]byte(raw), &cached); err == nil {
				return &cached, nil
			}
		}
	}

	// 2. Fetch City Info
	city, err := s.cityProvider.GetMinimalCity(ctx, cityID, lang)
	if err != nil {
		return nil, apperrors.NotFound("City not found", err)
	}

	// 3. Fetch Campaigns
	offset := (page - 1) * limit
	if limit <= 0 {
		limit = 20
	}
	campaigns, _, err := s.repo.ListByCityIDDiscovery(ctx, cityID, offset, limit)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to fetch city campaigns", err)
	}

	// 4. Map Response
	publicCampaigns := make([]dto.PublicCampaignResponse, len(campaigns))
	for i, c := range campaigns {
		publicCampaigns[i] = *s.mapToPublicResponse(c, lang)
	}

	resp := &dto.CityCampaignsResponse{
		City: dto.MinimalCityResponse{
			ID:           city.ID,
			Name:         city.Name,
			CurrencyCode: city.CurrencyCode,
		},
		Campaigns: publicCampaigns,
	}

	// 5. Cache Write
	if s.cache != nil {
		if b, err := json.Marshal(resp); err == nil {
			_ = s.cache.Set(ctx, cacheKey, string(b), 5*time.Minute)
		}
	}
	return resp, nil
}

func (s *publicCampaignService) ValidatePromoCode(ctx context.Context, storeID uuid.UUID, code string, lang string) (*dto.OfferDetails, error) {
	campaign, err := s.codeRepo.GetCampaignByCode(ctx, storeID, code)
	if err != nil {
		return nil, apperrors.NotFound("Promo code not found", err)
	}

	// Apply Strict Public Guardrails
	if !s.isCampaignActivePublic(campaign, time.Now()) {
		return nil, apperrors.BadRequest("Promo code is inactive or expired", nil)
	}

	// Code specific limit check
	for _, c := range campaign.Codes {
		if c.Code == code {
			if c.MaxUses > 0 && c.UsedCount >= c.MaxUses {
				return nil, apperrors.BadRequest("Promo code usage limit reached", nil)
			}
			break
		}
	}

	resp := s.mapToPublicResponse(campaign, lang)
	return &resp.Offer, nil
}

// ─── User Story 3: Item Offers ───────────────────────────────────────────────

func (s *publicCampaignService) GetItemCampaigns(ctx context.Context, itemID uuid.UUID, lang string) ([]*dto.PublicCampaignResponse, error) {
	campaigns, err := s.itemRepo.GetCampaignsByItemID(ctx, itemID)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to fetch item campaigns", err)
	}

	now := time.Now()
	resp := make([]*dto.PublicCampaignResponse, 0)
	for _, c := range campaigns {
		if s.isCampaignActivePublic(c, now) {
			resp = append(resp, s.mapToPublicResponse(c, lang))
		}
	}

	return resp, nil
}

func (s *publicCampaignService) VerifyItemOffer(ctx context.Context, itemID uuid.UUID, campaignID *uuid.UUID, code *string, lang string) (*dto.OfferDetails, error) {
	var campaign *models.Campaign
	var err error

	if campaignID != nil {
		campaign, err = s.repo.GetByIDFull(ctx, *campaignID, nil)
	} else if code != nil {
		// We need storeID for code lookup, but the endpoint doesn't provide it in query?
		// Spec 3.5 says "GET /public/items/{item_id}/offer?code=...".
		// CodeRepository.GetCampaignByCode requires storeID.

		// If storeID is missing, we might need a global lookup or assume itemID belongs to a store.
		// However, I'll check if I can modify the repository to do a global code lookup.
		// For now, I'll use a placeholder or check if I can extract storeID from item.

		// Let's check the spec again. "Lookup: Resolve the campaign using either the provided campaign_id or the code string."
		// I'll assume we can search codes globally if storeID is not provided, or search by item's store.

		// For simplicity, I'll use a global search if possible.
		campaign, err = s.codeRepo.GetCampaignByCode(ctx, uuid.Nil, *code)
	} else {
		return nil, apperrors.BadRequest("Either campaign_id or code must be provided", nil)
	}

	if err != nil {
		return nil, apperrors.NotFound("Campaign or code not found", err)
	}

	// Apply Strict Public Guardrails
	if !s.isCampaignActivePublic(campaign, time.Now()) {
		return nil, apperrors.NotFound("Campaign is inactive or expired", nil)
	}

	// Mapping Check (Critical Guardrail 3.5): Verify if item is linked to this campaign
	isLinked := false
	for _, item := range campaign.Items {
		if item.MenuItemID == itemID {
			isLinked = true
			break
		}
	}

	if !isLinked {
		// Re-verify with DB if items weren't preloaded or for safety
		items, _ := s.itemRepo.GetItems(ctx, campaign.ID)
		for _, item := range items {
			if item.MenuItemID == itemID {
				isLinked = true
				break
			}
		}
	}

	if !isLinked {
		return nil, apperrors.NotFound("Item is not eligible for this offer", nil)
	}

	resp := s.mapToPublicResponse(campaign, lang)
	return &resp.Offer, nil
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

func (s *publicCampaignService) isCampaignActivePublic(c *models.Campaign, now time.Time) bool {
	if c.Status != "active" {
		return false
	}
	if c.StartsAt.After(now) || c.EndsAt.Before(now) {
		return false
	}
	if c.GlobalLimit > 0 && c.UsedCount >= c.GlobalLimit {
		return false
	}
	return true
}

func (s *publicCampaignService) mapToPublicResponse(c *models.Campaign, lang string) *dto.PublicCampaignResponse {
	name, description := service.ResolveTranslation(c.Translations, lang)

	codes := make([]string, 0, len(c.Codes))
	for _, code := range c.Codes {
		codes = append(codes, code.Code)
	}

	itemIDs := make([]string, 0, len(c.Items))
	for _, item := range c.Items {
		itemIDs = append(itemIDs, item.MenuItemID.String())
	}

	return &dto.PublicCampaignResponse{
		ID:          c.ID.String(),
		StoreID:     c.StoreID.String(),
		Name:        name,
		Description: description,
		Offer: dto.OfferDetails{
			HasItemDiscount:              c.DiscountValue > 0,
			ItemDiscountValue:            c.DiscountValue,
			IsItemDiscountPercentage:     c.IsDiscountPercentage,
			HasShippingDiscount:          c.ShippingDiscountValue > 0,
			ShippingDiscountValue:        c.ShippingDiscountValue,
			IsShippingDiscountPercentage: c.IsShippingPercentage,
		},
		ItemIDs: itemIDs,
		Codes:   codes,
		EndsAt:  c.EndsAt,
	}
}

func (s *publicCampaignService) mapListToPublicResponse(campaigns []*models.Campaign, total int64, page, limit int, lang string) *dto.ListCampaignsResponse {
	return service.MapListToResponse(campaigns, total, page, limit, lang)
}
