package storeowner

import (
	"context"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	menurepo "github.com/robaa12/goorder-backend/internal/modules/menu/repository"
	"github.com/robaa12/goorder-backend/internal/modules/promotion/dto"
	"github.com/robaa12/goorder-backend/internal/modules/promotion/repository"
	"github.com/robaa12/goorder-backend/internal/modules/promotion/service"
	"github.com/robaa12/goorder-backend/internal/pkg/cache"
)

// StoreOwnerCampaignService defines store-owner-specific campaign operations.
// Role enforcement is handled at the handler/middleware layer — not here.
type StoreOwnerCampaignService interface {
	service.CampaignService
	Create(ctx context.Context, ownerID uuid.UUID, storeID uuid.UUID, req *dto.CreateCampaignRequest) (*dto.CampaignResponse, error)
	Update(ctx context.Context, ownerID uuid.UUID, id uuid.UUID, storeID uuid.UUID, req *dto.UpdateCampaignRequest) (*dto.CampaignResponse, error)
	ListOwnerCampaigns(ctx context.Context, ownerID uuid.UUID, f dto.ListCampaignFilters) (*dto.ListCampaignsResponse, error)
	DeleteByOwner(ctx context.Context, ownerID uuid.UUID, id uuid.UUID, storeID uuid.UUID) error
	AddItems(ctx context.Context, ownerID uuid.UUID, campaignID uuid.UUID, storeID uuid.UUID, itemIDs []string) error
	RemoveItems(ctx context.Context, ownerID uuid.UUID, campaignID uuid.UUID, storeID uuid.UUID, itemID string) error
}

type storeOwnerCampaignService struct {
	campaignRepo repository.CampaignRepository
	transRepo    repository.TranslationRepository
	itemRepo     repository.ItemRepository
	menuRepo     menurepo.MenuRepository
	redisClient  *cache.RedisClient
}

// NewStoreOwnerCampaignService constructs the store-owner-scoped campaign service.
func NewStoreOwnerCampaignService(
	cr repository.CampaignRepository,
	tr repository.TranslationRepository,
	ir repository.ItemRepository,
	mr menurepo.MenuRepository,
	rc *cache.RedisClient,
) storeOwnerCampaignService {
	return storeOwnerCampaignService{
		campaignRepo: cr,
		transRepo:    tr,
		itemRepo:     ir,
		menuRepo:     mr,
		redisClient:  rc,
	}
}

// Create validates and persists a new store-owner campaign.
func (s *storeOwnerCampaignService) Create(ctx context.Context, ownerID uuid.UUID, storeID uuid.UUID, req *dto.CreateCampaignRequest) (*dto.CampaignResponse, error) {
	campaign, translations, codes, err := service.BuildCampaignFromRequest(req, storeID)
	if err != nil {
		return nil, err
	}
	campaign.OwnerID = &ownerID

	if err := s.campaignRepo.Create(ctx, campaign, translations, codes); err != nil {
		return nil, apperrors.InternalServerError("Failed to create campaign", err)
	}

	if len(req.ItemIDs) > 0 {
		itemIDs := make([]uuid.UUID, 0, len(req.ItemIDs))
		for _, rawID := range req.ItemIDs {
			id, err := uuid.Parse(rawID)
			if err != nil {
				return nil, apperrors.BadRequest("Invalid item ID: "+rawID, err)
			}
			if _, err := s.menuRepo.GetByID(ctx, id, storeID); err != nil {
				return nil, apperrors.NotFound("Menu item "+rawID+" not found for this store", err)
			}
			itemIDs = append(itemIDs, id)
		}
		if err := s.itemRepo.AssignItems(ctx, campaign.ID, itemIDs); err != nil {
			return nil, apperrors.InternalServerError("Failed to map campaign items", err)
		}
	}

	return service.GetCampaignByID(ctx, s.campaignRepo, s.redisClient, campaign.ID, &storeID, "en")
}

// GetByID fetches a campaign scoped to the owner's store.
func (s *storeOwnerCampaignService) GetByID(ctx context.Context, id uuid.UUID, storeID *uuid.UUID, lang string) (*dto.CampaignResponse, error) {
	return service.GetCampaignByID(ctx, s.campaignRepo, s.redisClient, id, storeID, lang)
}

// ListFreeShipping returns free-shipping campaigns for the given store.
func (s *storeOwnerCampaignService) ListFreeShipping(ctx context.Context, storeID *uuid.UUID, f dto.ListCampaignFilters) (*dto.ListCampaignsResponse, error) {
	filters, offset, limit, lang := service.BuildFilters(f)
	filters["free_shipping"] = true
	campaigns, total, err := s.campaignRepo.ListFull(ctx, storeID, filters, offset, limit)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to list free-shipping campaigns", err)
	}
	return service.MapListToResponse(campaigns, total, f.Page, limit, lang), nil
}

// ListItemDiscount returns item-discount campaigns for the given store.
func (s *storeOwnerCampaignService) ListItemDiscount(ctx context.Context, storeID *uuid.UUID, f dto.ListCampaignFilters) (*dto.ListCampaignsResponse, error) {
	filters, offset, limit, lang := service.BuildFilters(f)
	filters["item_discount"] = true
	campaigns, total, err := s.campaignRepo.ListFull(ctx, storeID, filters, offset, limit)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to list item-discount campaigns", err)
	}
	return service.MapListToResponse(campaigns, total, f.Page, limit, lang), nil
}

// ListOwnerCampaigns returns all campaigns belonging to this store owner.
func (s *storeOwnerCampaignService) ListOwnerCampaigns(ctx context.Context, ownerID uuid.UUID, f dto.ListCampaignFilters) (*dto.ListCampaignsResponse, error) {
	filters, offset, limit, lang := service.BuildFilters(f)
	filters["owner_id"] = ownerID
	campaigns, total, err := s.campaignRepo.ListFull(ctx, nil, filters, offset, limit)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to list store owner campaigns", err)
	}
	return service.MapListToResponse(campaigns, total, f.Page, limit, lang), nil
}

func (s *storeOwnerCampaignService) Update(ctx context.Context, ownerID uuid.UUID, id uuid.UUID, storeID uuid.UUID, req *dto.UpdateCampaignRequest) (*dto.CampaignResponse, error) {
	campaign, err := s.campaignRepo.GetByIDFull(ctx, id, &storeID)
	if err != nil {
		if err.Error() == "record not found" {
			return nil, apperrors.NotFound("Campaign not found", nil)
		}
		return nil, apperrors.InternalServerError("Failed to get campaign", err)
	}

	if campaign.OwnerID == nil || *campaign.OwnerID != ownerID {
		return nil, apperrors.Forbidden("You don't have permission to modify this campaign", nil)
	}

	if req.Status != nil {
		campaign.Status = *req.Status
	}
	if req.DiscountValue != nil {
		campaign.DiscountValue = *req.DiscountValue
	}
	if req.IsDiscountPercentage != nil {
		campaign.IsDiscountPercentage = *req.IsDiscountPercentage
	}
	if req.ShippingDiscountValue != nil {
		campaign.ShippingDiscountValue = *req.ShippingDiscountValue
	}
	if req.IsShippingPercentage != nil {
		campaign.IsShippingPercentage = *req.IsShippingPercentage
	}
	if req.IsCodeBased != nil {
		campaign.IsCodeBased = *req.IsCodeBased
	}
	if req.GlobalLimit != nil {
		campaign.GlobalLimit = *req.GlobalLimit
	}
	if req.Priority != nil {
		campaign.Priority = *req.Priority
	}
	if req.IsStackable != nil {
		campaign.IsStackable = *req.IsStackable
	}
	if req.Color != nil {
		campaign.Color = req.Color
	}
	if req.ImageURL != nil {
		campaign.ImageURL = req.ImageURL
	}
	if req.Action != nil {
		campaign.Action = req.Action
	}
	if req.StartsAt != nil {
		campaign.StartsAt = *req.StartsAt
	}
	if req.EndsAt != nil {
		campaign.EndsAt = *req.EndsAt
	}

	if err := s.campaignRepo.Update(ctx, campaign); err != nil {
		return nil, apperrors.InternalServerError("Failed to update campaign", err)
	}

	if req.Translations != nil && len(req.Translations) > 0 {
		translations, _, err := service.InputToTranslationRows(req.Translations)
		if err != nil {
			return nil, err
		}
		if err := s.transRepo.UpsertTranslations(ctx, translations); err != nil {
			return nil, apperrors.InternalServerError("Failed to update translations", err)
		}
	}

	s.invalidateCache(ctx, id)

	return service.GetCampaignByID(ctx, s.campaignRepo, s.redisClient, id, &storeID, "en")
}

func (s *storeOwnerCampaignService) DeleteByOwner(ctx context.Context, ownerID uuid.UUID, id uuid.UUID, storeID uuid.UUID) error {
	campaign, err := s.campaignRepo.GetByIDMinimal(ctx, id, &storeID)
	if err != nil {
		if err.Error() == "record not found" {
			return apperrors.NotFound("Campaign not found", nil)
		}
		return apperrors.InternalServerError("Failed to get campaign", err)
	}

	if campaign.OwnerID == nil || *campaign.OwnerID != ownerID {
		return apperrors.Forbidden("You don't have permission to delete this campaign", nil)
	}

	if err := s.campaignRepo.Delete(ctx, id, &storeID); err != nil {
		return apperrors.InternalServerError("Failed to delete campaign", err)
	}

	s.invalidateCache(ctx, id)
	return nil
}

func (s *storeOwnerCampaignService) AddItems(ctx context.Context, ownerID uuid.UUID, campaignID uuid.UUID, storeID uuid.UUID, itemIDs []string) error {
	campaign, err := s.campaignRepo.GetByIDMinimal(ctx, campaignID, &storeID)
	if err != nil {
		if err.Error() == "record not found" {
			return apperrors.NotFound("Campaign not found", nil)
		}
		return apperrors.InternalServerError("Failed to get campaign", err)
	}

	if campaign.OwnerID == nil || *campaign.OwnerID != ownerID {
		return apperrors.Forbidden("You don't have permission to modify this campaign", nil)
	}

	parsedItemIDs := make([]uuid.UUID, 0, len(itemIDs))
	for _, rawID := range itemIDs {
		id, err := uuid.Parse(rawID)
		if err != nil {
			return apperrors.BadRequest("Invalid item ID: "+rawID, err)
		}
		if _, err := s.menuRepo.GetByID(ctx, id, storeID); err != nil {
			return apperrors.NotFound("Menu item "+rawID+" not found for this store", nil)
		}
		parsedItemIDs = append(parsedItemIDs, id)
	}

	if err := s.itemRepo.AssignItems(ctx, campaignID, parsedItemIDs); err != nil {
		return apperrors.InternalServerError("Failed to add items", err)
	}

	s.invalidateCache(ctx, campaignID)
	return nil
}

func (s *storeOwnerCampaignService) RemoveItems(ctx context.Context, ownerID uuid.UUID, campaignID uuid.UUID, storeID uuid.UUID, itemID string) error {
	campaign, err := s.campaignRepo.GetByIDMinimal(ctx, campaignID, &storeID)
	if err != nil {
		if err.Error() == "record not found" {
			return apperrors.NotFound("Campaign not found", nil)
		}
		return apperrors.InternalServerError("Failed to get campaign", err)
	}

	if campaign.OwnerID == nil || *campaign.OwnerID != ownerID {
		return apperrors.Forbidden("You don't have permission to modify this campaign", nil)
	}

	parsedItemID, err := uuid.Parse(itemID)
	if err != nil {
		return apperrors.BadRequest("Invalid item ID", nil)
	}

	if err := s.itemRepo.RemoveItems(ctx, campaignID, []uuid.UUID{parsedItemID}); err != nil {
		return apperrors.InternalServerError("Failed to remove item", err)
	}

	s.invalidateCache(ctx, campaignID)
	return nil
}

func (s *storeOwnerCampaignService) invalidateCache(ctx context.Context, campaignID uuid.UUID) {
	if s.redisClient != nil {
		keys := []string{
			"campaign:" + campaignID.String(),
		}
		s.redisClient.Del(ctx, keys...)
	}
}
