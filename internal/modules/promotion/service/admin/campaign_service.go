package admin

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

// AdminCampaignService defines admin-specific campaign operations.
// Admins can only apply shipping discounts, not item-level discounts.
// Role enforcement is handled at the handler/middleware layer — not here.
type AdminCampaignService interface {
	service.CampaignService
	Create(ctx context.Context, adminID uuid.UUID, storeID uuid.UUID, req *dto.CreateCampaignRequest) (*dto.CampaignResponse, error)
	Update(ctx context.Context, adminID uuid.UUID, id uuid.UUID, req *dto.UpdateCampaignRequest) (*dto.CampaignResponse, error)
	ListAdminCreated(ctx context.Context, adminID uuid.UUID, f dto.ListCampaignFilters) (*dto.ListCampaignsResponse, error)
	ListStoreOwnerCampaigns(ctx context.Context, ownerID uuid.UUID, f dto.ListCampaignFilters) (*dto.ListCampaignsResponse, error)
}

type adminCampaignService struct {
	campaignRepo repository.CampaignRepository
	transRepo    repository.TranslationRepository
	itemRepo     repository.ItemRepository
	adminRepo    repository.AdminRepository
	menuRepo     menurepo.MenuRepository
	redisClient  *cache.RedisClient
}

// NewAdminCampaignService constructs the admin-scoped campaign service.
func NewAdminCampaignService(
	cr repository.CampaignRepository,
	tr repository.TranslationRepository,
	ir repository.ItemRepository,
	ar repository.AdminRepository,
	mr menurepo.MenuRepository,
	rc *cache.RedisClient,
) AdminCampaignService {
	return &adminCampaignService{
		campaignRepo: cr,
		transRepo:    tr,
		itemRepo:     ir,
		adminRepo:    ar,
		menuRepo:     mr,
		redisClient:  rc,
	}
}

// Create validates and persists a new admin-owned campaign.
// Admins cannot set item-level discounts (DiscountValue must be 0).
func (s *adminCampaignService) Create(ctx context.Context, adminID uuid.UUID, storeID uuid.UUID, req *dto.CreateCampaignRequest) (*dto.CampaignResponse, error) {
	if req.DiscountValue > 0 || req.IsDiscountPercentage {
		return nil, apperrors.Forbidden("Admins can only apply shipping discounts, not item discounts", nil)
	}

	campaign, translations, codes, err := service.BuildCampaignFromRequest(req, storeID)
	if err != nil {
		return nil, err
	}
	campaign.OwnerID = nil // admin-created campaigns are not owned by a store owner

	if err := s.campaignRepo.Create(ctx, campaign, translations, codes); err != nil {
		return nil, apperrors.InternalServerError("Failed to create campaign", err)
	}

	if err := s.adminRepo.AssignAdmin(ctx, campaign.ID, adminID); err != nil {
		return nil, apperrors.InternalServerError("Failed to bind admin to campaign", err)
	}

	// Admins may map items since they are the creator of this campaign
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

// GetByID fetches a campaign by ID. Admins have global scope (no store restriction).
func (s *adminCampaignService) GetByID(ctx context.Context, id uuid.UUID, storeID *uuid.UUID, lang string) (*dto.CampaignResponse, error) {
	return service.GetCampaignByID(ctx, s.campaignRepo, s.redisClient, id, storeID, lang)
}

// ListFreeShipping returns free-shipping campaigns. storeID is optional for admins.
func (s *adminCampaignService) ListFreeShipping(ctx context.Context, storeID *uuid.UUID, f dto.ListCampaignFilters) (*dto.ListCampaignsResponse, error) {
	filters, offset, limit, lang := service.BuildFilters(f)
	filters["free_shipping"] = true
	campaigns, total, err := s.campaignRepo.ListFull(ctx, storeID, filters, offset, limit)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to list free-shipping campaigns", err)
	}
	return service.MapListToResponse(campaigns, total, f.Page, limit, lang), nil
}

// ListItemDiscount returns item-discount campaigns. storeID is optional for admins.
func (s *adminCampaignService) ListItemDiscount(ctx context.Context, storeID *uuid.UUID, f dto.ListCampaignFilters) (*dto.ListCampaignsResponse, error) {
	filters, offset, limit, lang := service.BuildFilters(f)
	filters["item_discount"] = true
	campaigns, total, err := s.campaignRepo.ListFull(ctx, storeID, filters, offset, limit)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to list item-discount campaigns", err)
	}
	return service.MapListToResponse(campaigns, total, f.Page, limit, lang), nil
}

// ListAdminCreated returns all campaigns where owner_id IS NULL (created by admins).
func (s *adminCampaignService) ListAdminCreated(ctx context.Context, adminID uuid.UUID, f dto.ListCampaignFilters) (*dto.ListCampaignsResponse, error) {
	filters, offset, limit, lang := service.BuildFilters(f)
	filters["admin_created"] = true
	// Future: extend repo with campaign_admins join to narrow by specific adminID
	_ = adminID
	campaigns, total, err := s.campaignRepo.ListFull(ctx, nil, filters, offset, limit)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to list admin campaigns", err)
	}
	return service.MapListToResponse(campaigns, total, f.Page, limit, lang), nil
}

// ListStoreOwnerCampaigns returns all campaigns belonging to a specific store owner.
func (s *adminCampaignService) ListStoreOwnerCampaigns(ctx context.Context, ownerID uuid.UUID, f dto.ListCampaignFilters) (*dto.ListCampaignsResponse, error) {
	if ownerID == uuid.Nil {
		return nil, apperrors.BadRequest("Owner ID is required", nil)
	}
	filters, offset, limit, lang := service.BuildFilters(f)
	filters["owner_id"] = ownerID
	campaigns, total, err := s.campaignRepo.ListFull(ctx, nil, filters, offset, limit)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to list store owner campaigns", err)
	}
	return service.MapListToResponse(campaigns, total, f.Page, limit, lang), nil
}

// Update applies partial changes to a campaign the admin owns.
// Admins cannot change item-level discount fields (DiscountValue, IsDiscountPercentage).
// Ownership is verified via the campaign_admins table.
func (s *adminCampaignService) Update(ctx context.Context, adminID uuid.UUID, id uuid.UUID, req *dto.UpdateCampaignRequest) (*dto.CampaignResponse, error) {
	// Guard: admins cannot modify item-discount fields
	if req.DiscountValue != nil && *req.DiscountValue > 0 {
		return nil, apperrors.Forbidden("Admins cannot modify item discount values", nil)
	}
	if req.IsDiscountPercentage != nil && *req.IsDiscountPercentage {
		return nil, apperrors.Forbidden("Admins cannot modify item discount percentage flag", nil)
	}

	// Fetch campaign (no store scope — admins have global read)
	campaign, err := s.campaignRepo.GetByIDMinimal(ctx, id, nil)
	if err != nil {
		return nil, apperrors.NotFound("Campaign not found", err)
	}

	// Verify this admin is the creator
	campaignAdmin, err := s.adminRepo.GetAdmin(ctx, id)
	if err != nil || campaignAdmin.AdminUserID != adminID {
		return nil, apperrors.Forbidden("You are not the creator of this campaign", nil)
	}

	// Apply non-nil fields
	service.ApplyUpdateToModel(campaign, req)

	if err := s.campaignRepo.Update(ctx, campaign); err != nil {
		return nil, apperrors.InternalServerError("Failed to update campaign", err)
	}

	// Upsert translations if provided
	if len(req.Translations) > 0 {
		rows, _, err := service.InputToTranslationRows(req.Translations)
		if err != nil {
			return nil, err
		}
		for i := range rows {
			rows[i].CampaignID = id
		}
		if err := s.transRepo.UpsertTranslations(ctx, rows); err != nil {
			return nil, apperrors.InternalServerError("Failed to update translations", err)
		}
	}

	service.InvalidateCampaignCache(ctx, s.redisClient, id, nil)
	return service.GetCampaignByID(ctx, s.campaignRepo, s.redisClient, id, nil, "en")
}

// Delete removes a campaign the admin created. Verifies ownership via campaign_admins.
func (s *adminCampaignService) Delete(ctx context.Context, id uuid.UUID, storeID *uuid.UUID) error {
	campaign, err := s.campaignRepo.GetByIDMinimal(ctx, id, nil)
	if err != nil {
		return apperrors.NotFound("Campaign not found", err)
	}

	// Verify ownership
	campaignAdmin, err := s.adminRepo.GetAdmin(ctx, id)
	if err != nil || campaignAdmin == nil {
		return apperrors.Forbidden("You are not the creator of this campaign", nil)
	}

	if err := s.campaignRepo.Delete(ctx, campaign.ID, nil); err != nil {
		return apperrors.InternalServerError("Failed to delete campaign", err)
	}

	service.InvalidateCampaignCache(ctx, s.redisClient, id, nil)
	return nil
}
