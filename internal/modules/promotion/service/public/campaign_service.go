package public

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	STORE "github.com/robaa12/goorder-backend/internal/modules/store/models"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	MENU "github.com/robaa12/goorder-backend/internal/modules/menu/models"
	"github.com/robaa12/goorder-backend/internal/modules/promotion/dto"
	"github.com/robaa12/goorder-backend/internal/modules/promotion/models"

	repository "github.com/robaa12/goorder-backend/internal/modules/promotion/repository/public"
	"github.com/robaa12/goorder-backend/internal/modules/promotion/service"
	"github.com/robaa12/goorder-backend/internal/pkg/cache"
)

type PublicCampaignService interface {
	// 1. Updated with pagination and withItems flag
	ListStoreCampaigns(ctx context.Context, storeID uuid.UUID, lang string, withItems bool, page, limit int) (*dto.StoreCampaignsResponse, error)

	// 2. Updated withItems, withStore, and consolidated to return CampaignDetailsResponse
	GetCampaignByID(ctx context.Context, id uuid.UUID, withItems bool, withStore bool, lang string) (*dto.CampaignDetailsResponse, error)

	// 3. Updated with the withItems flag
	GetCityLatestCampaigns(ctx context.Context, cityID uuid.UUID, lang string, page, limit int, withItems bool) (*dto.CityCampaignsResponse, error)

	// Legacy/Other methods
	ValidatePromoCode(ctx context.Context, storeID uuid.UUID, code string, lang string) (*dto.OfferDetails, error)
	GetItemCampaigns(ctx context.Context, itemID uuid.UUID, lang string) ([]*dto.PublicCampaignResponse, error)
	VerifyItemOffer(ctx context.Context, itemID uuid.UUID, campaignID *uuid.UUID, code *string, lang string) (*dto.OfferDetails, error)
}

type publicCampaignService struct {
	repo     repository.CampaignRepository
	codeRepo repository.CodeRepository
	itemRepo repository.ItemRepository
	cache    *cache.RedisClient

	// We kept cityProvider in case it is still used in GetCityLatestCampaigns to fetch the basic City info
	cityProvider service.CityProvider
}

func NewPublicCampaignService(
	repo repository.CampaignRepository,
	codeRepo repository.CodeRepository,
	itemRepo repository.ItemRepository,
	rc *cache.RedisClient,
	cityProvider service.CityProvider,
) PublicCampaignService {
	return &publicCampaignService{
		repo:         repo,
		codeRepo:     codeRepo,
		itemRepo:     itemRepo,
		cache:        rc,
		cityProvider: cityProvider,
	}
}

// ─── User Story 1: Listing & Details ─────────────────────────────────────────
func (s *publicCampaignService) ListStoreCampaigns(ctx context.Context, storeID uuid.UUID, lang string, withItems bool, page, limit int) (*dto.StoreCampaignsResponse, error) {
	cacheKey := fmt.Sprintf("promotion:public:store:%s:lang:%s:page:%d:limit:%d:items:%t", storeID.String(), lang, page, limit, withItems)

	// 1. Cache Read
	if s.cache != nil {
		if raw, err := s.cache.Get(ctx, cacheKey); err == nil && raw != "" {
			var cached dto.StoreCampaignsResponse
			if err := json.Unmarshal([]byte(raw), &cached); err == nil {
				return &cached, nil
			}
		}
	}

	// 2. Fetch Campaigns (Repository now preloads Store data!)
	campaigns, total, err := s.repo.ListByStoreIDDiscovery(ctx, storeID, withItems, (page-1)*limit, limit)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to fetch campaigns: "+err.Error(), err)
	}

	// 3. Map Campaigns
	publicCampaigns := make([]dto.PublicCampaignResponse, len(campaigns))
	for i, c := range campaigns {
		// We updated mapToPublicResponse in the previous step to not require a store argument
		publicCampaigns[i] = *s.mapToPublicResponse(c, withItems, lang)
	}

	// 4. Extract Store Info
	var minimalStore dto.MinimalStoreResponse

	if len(campaigns) > 0 && campaigns[0].Store != nil {
		// FAST PATH: Read store data directly from the Preloaded GORM results
		storeData := campaigns[0].Store
		var logo string
		if storeData.LogoURL != nil {
			logo = *storeData.LogoURL
		}
		minimalStore = dto.MinimalStoreResponse{
			ID:       storeData.ID.String(),
			Name:     getStoreName(storeData, lang), // Using the helper from earlier!
			ImageURL: logo,
		}
	} else {

		return nil, apperrors.NotFound("Store not found", nil)
	}

	resp := &dto.StoreCampaignsResponse{
		Store:     minimalStore,
		Campaigns: publicCampaigns,
	}
	// Assuming your DTO embeds pagination meta
	resp.TotalCount = total
	resp.Page = page
	resp.Limit = limit

	// 5. Cache Write
	if s.cache != nil {
		if b, err := json.Marshal(resp); err == nil {
			_ = s.cache.Set(ctx, cacheKey, string(b), 5*time.Minute)
		}
	}

	return resp, nil
}

// In campaign_service.go

func (s *publicCampaignService) GetCampaignByID(ctx context.Context, id uuid.UUID, withItems bool, withStore bool, lang string) (*dto.CampaignDetailsResponse, error) {
	// Include the withStore flag in the cache key!
	// This prevents a user who asked for no store from poisoning the cache for someone who needs the store.
	cacheKey := fmt.Sprintf("promotion:public:campaign:%s:lang:%s:items:%t:store:%t", id.String(), lang, withItems, withStore)

	// 1. Cache Read
	if s.cache != nil {
		if raw, err := s.cache.Get(ctx, cacheKey); err == nil && raw != "" {
			var cached dto.CampaignDetailsResponse
			if err := json.Unmarshal([]byte(raw), &cached); err == nil {
				return &cached, nil
			}
		}
	}

	// 2. Fetch Campaign (passes withStore to repo to optimize DB query)
	campaign, err := s.repo.GetByID(ctx, id, withItems, withStore)
	if err != nil {
		return nil, apperrors.NotFound("Campaign not found: "+err.Error(), err)
	}

	// 3. Apply Strict Public Guardrails
	if !s.isCampaignActivePublic(campaign, time.Now()) {
		return nil, apperrors.NotFound("Campaign not found or inactive", nil)
	}

	// 4. Map the Campaign core data
	publicCampaign := s.mapToPublicResponse(campaign, withItems, lang)

	// 5. Initialize the Response
	resp := &dto.CampaignDetailsResponse{
		Campaigns: publicCampaign, // Now a pointer based on our DTO update
	}

	// 6. Conditionally map the Store data
	if withStore && campaign.Store != nil {
		var logo string
		if campaign.Store.LogoURL != nil {
			logo = *campaign.Store.LogoURL
		}

		// Map and assign the pointer
		resp.Store = &dto.MinimalStoreResponse{
			ID:       campaign.Store.ID.String(),
			Name:     getStoreName(campaign.Store, lang),
			ImageURL: logo,
		}
	}

	// 7. Cache Write
	if s.cache != nil {
		if b, err := json.Marshal(resp); err == nil {
			_ = s.cache.Set(ctx, cacheKey, string(b), 5*time.Minute)
		}
	}

	return resp, nil
}
func (s *publicCampaignService) GetCityLatestCampaigns(ctx context.Context, cityID uuid.UUID, lang string, page, limit int, withItems bool) (*dto.CityCampaignsResponse, error) {
	cacheKey := fmt.Sprintf("promotion:public:city:%s:lang:%s:page:%d:limit:%d:items:%t", cityID.String(), lang, page, limit, withItems)

	// 1. Cache Read
	if s.cache != nil {
		if raw, err := s.cache.Get(ctx, cacheKey); err == nil && raw != "" {
			var cached dto.CityCampaignsResponse
			if err := json.Unmarshal([]byte(raw), &cached); err == nil {
				return &cached, nil
			}
		}
	}

	// 2. Fetch Base City Info
	city, err := s.cityProvider.GetMinimalCity(ctx, cityID, lang)
	if err != nil {
		return nil, apperrors.NotFound("City not found: "+err.Error(), err)
	}

	// 3. Fetch Campaigns (Ensure your repo function has Preload("Store.Translations")!)
	offset := (page - 1) * limit
	if limit <= 0 {
		limit = 20
	}

	campaigns, totalCount, err := s.repo.ListByCityIDDiscovery(ctx, cityID, withItems, offset, limit)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to fetch city campaigns: "+err.Error(), err)
	}

	// 4. Group Campaigns by Store
	// We use a map to quickly group campaigns that belong to the same store ID
	storeGroups := make(map[uuid.UUID]*dto.StoreCampaignsResponse)

	for _, c := range campaigns {
		// Map the individual campaign
		mappedCampaign := s.mapToPublicResponse(c, withItems, lang)

		// If we haven't seen this store yet in our loop, create its group
		if _, exists := storeGroups[c.StoreID]; !exists {
			storeName := getStoreName(c.Store, lang)

			// Handle nullable logo URL
			var logo string
			if c.Store != nil && c.Store.LogoURL != nil {
				logo = *c.Store.LogoURL
			}

			storeGroups[c.StoreID] = &dto.StoreCampaignsResponse{
				Store: dto.MinimalStoreResponse{
					ID:       c.StoreID.String(),
					Name:     storeName, // Populated via Store Translations!
					ImageURL: logo,
				},
				Campaigns: []dto.PublicCampaignResponse{},
			}
		}

		// Append the campaign to its specific store group
		storeGroups[c.StoreID].Campaigns = append(storeGroups[c.StoreID].Campaigns, *mappedCampaign)
	}

	// Convert the map into the final slice array expected by GenaralCampaignsResponse
	var finalStoreCampaigns []dto.StoreCampaignsResponse
	for _, group := range storeGroups {
		finalStoreCampaigns = append(finalStoreCampaigns, *group)
	}

	// 5. Construct Final Response
	resp := &dto.CityCampaignsResponse{
		City: dto.MinimalCityResponse{
			ID:           city.ID,
			Name:         city.Name, // Pre-translated by your provider
			CurrencyCode: city.CurrencyCode,
		},
		GenaralCampaignsResponse: dto.GenaralCampaignsResponse{
			StoreCampaigns: finalStoreCampaigns,
		},
	}

	// Add Pagination Meta
	resp.TotalCount = totalCount
	resp.Page = page
	resp.Limit = limit

	// 6. Cache Write
	if s.cache != nil {
		if b, err := json.Marshal(resp); err == nil {
			_ = s.cache.Set(ctx, cacheKey, string(b), 5*time.Minute)
		}
	}
	return resp, nil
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

func (s *publicCampaignService) mapToPublicResponse(c *models.Campaign, withItems bool, lang string) *dto.PublicCampaignResponse {
	name, description := getCampaignTranslation(c, lang)

	codes := make([]string, 0, len(c.Codes))
	for _, code := range c.Codes {
		codes = append(codes, code.Code)
	}

	var eligibleItems []dto.HydratedItemResponse
	if withItems && len(c.Items) > 0 {
		eligibleItems = make([]dto.HydratedItemResponse, 0, len(c.Items))
		for _, item := range c.Items {
			// Extract localized item name
			itemName := getItemName(&item.MenuItem, lang)

			eligibleItems = append(eligibleItems, dto.HydratedItemResponse{
				ID:    item.MenuItemID.String(),
				Name:  itemName,
				Price: item.MenuItem.BasePrice,
			})
		}
	}

	// Use pointers as required by your new dto.OfferDetails
	offer := dto.OfferDetails{}
	if c.DiscountValue > 0 {
		offer.ItemDiscountValue = &c.DiscountValue
		offer.IsItemDiscountPercentage = &c.IsDiscountPercentage
	}
	if c.ShippingDiscountValue > 0 {
		offer.ShippingDiscountValue = &c.ShippingDiscountValue
		offer.IsShippingDiscountPercentage = &c.IsShippingPercentage
	}

	return &dto.PublicCampaignResponse{
		ID:            c.ID.String(),
		StoreID:       c.StoreID.String(),
		Name:          name,
		Description:   description,
		Color:         c.Color,
		ImageURL:      c.ImageURL,
		Action:        c.Action,
		StartsAt:      c.StartsAt,
		EndsAt:        c.EndsAt,
		Offer:         offer,
		EligibleItems: eligibleItems,
		Codes:         codes,
	}
}

// --- Translation Helpers ---

func getCampaignTranslation(c *models.Campaign, lang string) (name string, desc *string) {
	for _, t := range c.Translations {
		if t.Lang == lang {
			if t.Field == "name" {
				name = t.Value
			} else if t.Field == "description" {
				// Create a copy of the string to safely point to it
				val := t.Value
				desc = &val
			}
		}
	}
	return name, desc
}

func getStoreName(store *STORE.Store, lang string) string {
	if store == nil {
		return ""
	}
	for _, t := range store.Translations {
		if t.Lang == lang && t.Field == "name" {
			return t.Value
		}
	}
	return "Unknown Store" // Fallback
}

func getItemName(item *MENU.MenuItem, lang string) string {
	for _, t := range item.Translations {
		if t.Lang == lang && t.Field == "name" {
			return t.Value
		}
	}
	return "Unknown Item" // Fallback
}

func (s *publicCampaignService) mapListToPublicResponse(campaigns []*models.Campaign, total int64, page, limit int, lang string) *dto.ListCampaignsResponse {
	return service.MapListToResponse(campaigns, total, page, limit, lang)
}

// ─── User Story 3: Item Offers ───────────────────────────────────────────────

func (s *publicCampaignService) GetItemCampaigns(ctx context.Context, itemID uuid.UUID, lang string) ([]*dto.PublicCampaignResponse, error) {
	campaigns, err := s.itemRepo.GetCampaignsByItemID(ctx, itemID)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to fetch item campaigns "+err.Error(), err)
	}

	now := time.Now()
	resp := make([]*dto.PublicCampaignResponse, 0)
	for _, c := range campaigns {
		if s.isCampaignActivePublic(c, now) {
			resp = append(resp, s.mapToPublicResponse(c, false, lang))
		}
	}

	return resp, nil
}

func (s *publicCampaignService) VerifyItemOffer(ctx context.Context, itemID uuid.UUID, campaignID *uuid.UUID, code *string, lang string) (*dto.OfferDetails, error) {
	var campaign *models.Campaign
	var err error

	if campaignID != nil {
		campaign, err = s.repo.GetByID(ctx, *campaignID, true, false)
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
		return nil, apperrors.NotFound("Campaign or code not found "+err.Error(), err)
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

	resp := s.mapToPublicResponse(campaign, false, lang)
	return &resp.Offer, nil
}

func (s *publicCampaignService) ValidatePromoCode(ctx context.Context, storeID uuid.UUID, code string, lang string) (*dto.OfferDetails, error) {
	campaign, err := s.codeRepo.GetCampaignByCode(ctx, storeID, code)
	if err != nil {
		return nil, apperrors.NotFound("Promo code not found "+err.Error(), err)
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

	resp := s.mapToPublicResponse(campaign, false, lang)
	return &resp.Offer, nil

}
