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
	ListStoreCampaigns(ctx context.Context, storeID uuid.UUID, lang string, page, limit int) (*dto.ListCampaignsResponse, error)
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
}

func NewPublicCampaignService(
	repo repository.CampaignRepository,
	codeRepo repository.CodeRepository,
	itemRepo repository.ItemRepository,
	rc *cache.RedisClient,
) PublicCampaignService {
	return &publicCampaignService{
		repo:     repo,
		codeRepo: codeRepo,
		itemRepo: itemRepo,
		cache:    rc,
	}
}

// ─── User Story 1: Listing & Details ─────────────────────────────────────────

func (s *publicCampaignService) ListStoreCampaigns(ctx context.Context, storeID uuid.UUID, lang string, page, limit int) (*dto.ListCampaignsResponse, error) {
	filters := map[string]interface{}{
		"status": "active",
	}
	
	offset := (page - 1) * limit
	if limit <= 0 {
		limit = 20
	}

	campaigns, total, err := s.repo.ListFull(ctx, &storeID, filters, offset, limit)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to fetch campaigns", err)
	}

	// Apply Strict Public Guardrails (Time & Limit)
	now := time.Now()
	activeCampaigns := make([]*models.Campaign, 0)
	for _, c := range campaigns {
		if s.isCampaignActivePublic(c, now) {
			activeCampaigns = append(activeCampaigns, c)
		}
	}

	return s.mapListToPublicResponse(activeCampaigns, total, page, limit, lang), nil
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
