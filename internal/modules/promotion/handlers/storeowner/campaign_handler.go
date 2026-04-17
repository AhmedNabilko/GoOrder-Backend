package storeowner

import (
	"strings"

	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/promotion/dto"
	storeRepository "github.com/robaa12/goorder-backend/internal/modules/store/repository"
)

type CampaignHandler struct {
	svc       storeownerCampaignService
	storeRepo storeRepository.StoreRepository
}

func NewCampaignHandler(svc storeownerCampaignService, storeRepo storeRepository.StoreRepository) *CampaignHandler {
	return &CampaignHandler{
		svc:       svc,
		storeRepo: storeRepo,
	}
}

type storeownerCampaignService interface {
	Create(ctx context.Context, ownerID uuid.UUID, storeID uuid.UUID, req *dto.CreateCampaignRequest) (*dto.CampaignResponse, error)
	GetByID(ctx context.Context, id uuid.UUID, storeID *uuid.UUID, lang string) (*dto.CampaignResponse, error)
	ListOwnerCampaigns(ctx context.Context, ownerID uuid.UUID, f dto.ListCampaignFilters) (*dto.ListCampaignsResponse, error)
	Update(ctx context.Context, ownerID uuid.UUID, id uuid.UUID, storeID uuid.UUID, req *dto.UpdateCampaignRequest) (*dto.CampaignResponse, error)
	DeleteByOwner(ctx context.Context, ownerID uuid.UUID, id uuid.UUID, storeID uuid.UUID) error
	AddItems(ctx context.Context, ownerID uuid.UUID, campaignID uuid.UUID, storeID uuid.UUID, itemIDs []string) error
	RemoveItems(ctx context.Context, ownerID uuid.UUID, campaignID uuid.UUID, storeID uuid.UUID, itemID string) error
}

// Create godoc
// @Summary      Create promotional campaign
// @Description  Creates a new promotional campaign for the authenticated store owner's store. Extracts store_id from the owner's linked store. Only items belonging to the store can be added.
// @ID           create-storeowner-campaign
// @Tags         stores-owner
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param        request body dto.CreateCampaignRequest true "Campaign data"
// @Success      201 {object} responses.Response{data=dto.CampaignResponse} "Campaign created successfully"
// @Failure      400 {object} responses.Response "Bad request - invalid input"
// @Failure      401 {object} responses.Response "Unauthorized"
// @Failure      404 {object} responses.Response "Store not found"
// @Failure      422 {object} responses.Response "Validation error"
// @Failure      500 {object} responses.Response "Internal server error"
// @Router       /api/v1/storeowner/campaigns [post]
func (h *CampaignHandler) Create(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	ownerID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.Error(c, apperrors.Unauthorized("Unauthorized", nil))
	}

	store, err := h.storeRepo.GetByOwnerID(c.Context(), ownerID)
	if err != nil {
		if strings.Contains(err.Error(), "record not found") {
			return responses.Error(c, apperrors.NotFound("Store not found for this owner", nil))
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to get store", err))
	}

	var req dto.CreateCampaignRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	storeIDStr := store.ID.String()
	req.StoreID = &storeIDStr

	resp, err := h.svc.Create(c.Context(), ownerID, store.ID, &req)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to create campaign", err))
	}

	return c.Status(fiber.StatusCreated).JSON(responses.Response{
		Success: true,
		Message: "Campaign created successfully",
		Data:    resp,
	})
}

// List godoc
// @Summary      List store owner campaigns
// @Description  Returns a paginated list of campaigns belonging to the authenticated store owner. Supports filtering by status, name, dates, and discount type.
// @ID           list-storeowner-campaigns
// @Tags         stores-owner
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param        lang query string false "Response language (en or ar)"
// @Param        name query string false "Search by campaign name"
// @Param        status query string false "Filter by status (draft, active, inactive)"
// @Param        start_date query string false "Filter by start date (RFC3339)"
// @Param        end_date query string false "Filter by end date (RFC3339)"
// @Param        is_percentage query bool false "Filter by percentage discount type"
// @Param        page query int false "Page number (default: 1)" default(1)
// @Param        limit query int false "Items per page, 1–100 (default: 20)" default(20)
// @Success      200 {object} responses.Response{data=dto.ListCampaignsResponse} "Campaigns fetched successfully"
// @Failure      400 {object} responses.Response "Bad request"
// @Failure      401 {object} responses.Response "Unauthorized"
// @Failure      500 {object} responses.Response "Internal server error"
// @Router       /api/v1/storeowner/campaigns [get]
func (h *CampaignHandler) List(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	ownerID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.Error(c, apperrors.Unauthorized("Unauthorized", nil))
	}

	var filters dto.ListCampaignFilters
	if err := c.QueryParser(&filters); err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid query parameters", err))
	}

	if filters.Lang == "" {
		filters.Lang = lang
	}

	resp, err := h.svc.ListOwnerCampaigns(c.Context(), ownerID, filters)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to list campaigns", err))
	}

	return responses.OK(c, "Campaigns fetched successfully", resp)
}

// GetByID godoc
// @Summary      Get campaign by ID
// @Description  Retrieves a specific promotional campaign by its UUID. Returns 403 if the campaign belongs to another owner or admin.
// @ID           get-storeowner-campaign-by-id
// @Tags         stores-owner
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param        id path string true "Campaign UUID"
// @Success      200 {object} responses.Response{data=dto.CampaignResponse} "Campaign fetched successfully"
// @Failure      400 {object} responses.Response "Bad request - invalid ID"
// @Failure      401 {object} responses.Response "Unauthorized"
// @Failure      403 {object} responses.Response "Forbidden - campaign belongs to another owner"
// @Failure      404 {object} responses.Response "Not found"
// @Failure      500 {object} responses.Response "Internal server error"
// @Router       /api/v1/storeowner/campaigns/{id} [get]
func (h *CampaignHandler) GetByID(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	ownerID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.Error(c, apperrors.Unauthorized("Unauthorized", nil))
	}

	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid campaign ID", nil))
	}

	store, err := h.storeRepo.GetByOwnerID(c.Context(), ownerID)
	if err != nil {
		if strings.Contains(err.Error(), "record not found") {
			return responses.Error(c, apperrors.NotFound("Store not found for this owner", nil))
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to get store", err))
	}

	resp, err := h.svc.GetByID(c.Context(), id, &store.ID, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			if appErr.Code == "not_found" {
				return responses.I18nError(c, apperrors.NotFound("Campaign not found", nil), lang)
			}
			if appErr.Code == "forbidden" {
				return responses.I18nError(c, apperrors.Forbidden("You don't have permission to access this campaign", nil), lang)
			}
			return responses.I18nError(c, appErr, lang)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to get campaign", err))
	}

	if resp.OwnerID == nil || *resp.OwnerID != ownerID.String() {
		return responses.Error(c, apperrors.Forbidden("You don't have permission to access this campaign", nil))
	}

	return responses.OK(c, "Campaign fetched successfully", resp)
}

// Update godoc
// @Summary      Update campaign
// @Description  Updates an existing promotional campaign. Partial updates supported - only provided fields are modified. Returns 403 if the campaign belongs to another owner or admin.
// @ID           update-storeowner-campaign
// @Tags         stores-owner
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param        id path string true "Campaign UUID"
// @Param        request body dto.UpdateCampaignRequest true "Update payload"
// @Success      200 {object} responses.Response{data=dto.CampaignResponse} "Campaign updated successfully"
// @Failure      400 {object} responses.Response "Bad request - invalid input"
// @Failure      401 {object} responses.Response "Unauthorized"
// @Failure      403 {object} responses.Response "Forbidden - cannot modify this campaign"
// @Failure      404 {object} responses.Response "Not found"
// @Failure      422 {object} responses.Response "Validation error"
// @Failure      500 {object} responses.Response "Internal server error"
// @Router       /api/v1/storeowner/campaigns/{id} [put]
func (h *CampaignHandler) Update(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	ownerID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.Error(c, apperrors.Unauthorized("Unauthorized", nil))
	}

	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid campaign ID", nil))
	}

	store, err := h.storeRepo.GetByOwnerID(c.Context(), ownerID)
	if err != nil {
		if strings.Contains(err.Error(), "record not found") {
			return responses.Error(c, apperrors.NotFound("Store not found for this owner", nil))
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to get store", err))
	}

	var req dto.UpdateCampaignRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	resp, err := h.svc.Update(c.Context(), ownerID, id, store.ID, &req)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			if appErr.Code == "not_found" {
				return responses.I18nError(c, apperrors.NotFound("Campaign not found", nil), lang)
			}
			if appErr.Code == "forbidden" {
				return responses.I18nError(c, apperrors.Forbidden("You don't have permission to modify this campaign", nil), lang)
			}
			return responses.I18nError(c, appErr, lang)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to update campaign", err))
	}

	return responses.OK(c, "Campaign updated successfully", resp)
}

// Delete godoc
// @Summary      Delete campaign
// @Description  Deletes a promotional campaign. Only campaigns owned by the authenticated store owner can be deleted. Returns 403 if the campaign belongs to another owner or admin.
// @ID           delete-storeowner-campaign
// @Tags         stores-owner
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param        id path string true "Campaign UUID"
// @Success      204 {object} responses.Response "Campaign deleted successfully"
// @Failure      400 {object} responses.Response "Bad request - invalid ID"
// @Failure      401 {object} responses.Response "Unauthorized"
// @Failure      403 {object} responses.Response "Forbidden - cannot delete this campaign"
// @Failure      404 {object} responses.Response "Not found"
// @Failure      500 {object} responses.Response "Internal server error"
// @Router       /api/v1/storeowner/campaigns/{id} [delete]
func (h *CampaignHandler) Delete(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	ownerID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.Error(c, apperrors.Unauthorized("Unauthorized", nil))
	}

	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid campaign ID", nil))
	}

	store, err := h.storeRepo.GetByOwnerID(c.Context(), ownerID)
	if err != nil {
		if strings.Contains(err.Error(), "record not found") {
			return responses.Error(c, apperrors.NotFound("Store not found for this owner", nil))
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to get store", err))
	}

	if err := h.svc.DeleteByOwner(c.Context(), ownerID, id, store.ID); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			if appErr.Code == "not_found" {
				return responses.I18nError(c, apperrors.NotFound("Campaign not found", nil), lang)
			}
			if appErr.Code == "forbidden" {
				return responses.I18nError(c, apperrors.Forbidden("You don't have permission to delete this campaign", nil), lang)
			}
			return responses.I18nError(c, appErr, lang)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to delete campaign", err))
	}

	return c.SendStatus(fiber.StatusNoContent)
}

type AddItemsRequest struct {
	ItemIDs []string `json:"item_ids" validate:"required,min=1,dive,uuid4"`
}

// AddItems godoc
// @Summary      Add items to campaign
// @Description  Adds menu items to a promotional campaign. All items must belong to the store. Returns 403 if the campaign belongs to another owner or admin.
// @ID           add-items-storeowner-campaign
// @Tags         stores-owner
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param        id path string true "Campaign UUID"
// @Param        request body AddItemsRequest true "Item IDs to add"
// @Success      200 {object} responses.Response "Items added successfully"
// @Failure      400 {object} responses.Response "Bad request - invalid input"
// @Failure      401 {object} responses.Response "Unauthorized"
// @Failure      403 {object} responses.Response "Forbidden - cannot modify this campaign"
// @Failure      404 {object} responses.Response "Campaign or item not found"
// @Failure      500 {object} responses.Response "Internal server error"
// @Router       /api/v1/storeowner/campaigns/{id}/items [post]
func (h *CampaignHandler) AddItems(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	ownerID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.Error(c, apperrors.Unauthorized("Unauthorized", nil))
	}

	campaignIDStr := c.Params("id")
	campaignID, err := uuid.Parse(campaignIDStr)
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid campaign ID", nil))
	}

	store, err := h.storeRepo.GetByOwnerID(c.Context(), ownerID)
	if err != nil {
		if strings.Contains(err.Error(), "record not found") {
			return responses.Error(c, apperrors.NotFound("Store not found for this owner", nil))
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to get store", err))
	}

	var req AddItemsRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	if err := h.svc.AddItems(c.Context(), ownerID, campaignID, store.ID, req.ItemIDs); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			if appErr.Code == "not_found" {
				return responses.I18nError(c, apperrors.NotFound("Campaign not found", nil), lang)
			}
			if appErr.Code == "forbidden" {
				return responses.I18nError(c, apperrors.Forbidden("You don't have permission to modify this campaign", nil), lang)
			}
			return responses.I18nError(c, appErr, lang)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to add items", err))
	}

	return responses.OK(c, "Items added successfully", nil)
}

// RemoveItems godoc
// @Summary      Remove item from campaign
// @Description  Removes a menu item from a promotional campaign. Returns 403 if the campaign belongs to another owner or admin.
// @ID           remove-item-storeowner-campaign
// @Tags         stores-owner
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param        id path string true "Campaign UUID"
// @Param        itemId path string true "Menu item UUID"
// @Success      204 {object} responses.Response "Item removed successfully"
// @Failure      400 {object} responses.Response "Bad request - invalid input"
// @Failure      401 {object} responses.Response "Unauthorized"
// @Failure      403 {object} responses.Response "Forbidden - cannot modify this campaign"
// @Failure      404 {object} responses.Response "Campaign or item not found"
// @Failure      500 {object} responses.Response "Internal server error"
// @Router       /api/v1/storeowner/campaigns/{id}/items/{itemId} [delete]
func (h *CampaignHandler) RemoveItems(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	ownerID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.Error(c, apperrors.Unauthorized("Unauthorized", nil))
	}

	campaignIDStr := c.Params("id")
	campaignID, err := uuid.Parse(campaignIDStr)
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid campaign ID", nil))
	}

	itemIDStr := c.Params("itemId")
	if itemIDStr == "" {
		return responses.Error(c, apperrors.BadRequest("Item ID is required", nil))
	}

	store, err := h.storeRepo.GetByOwnerID(c.Context(), ownerID)
	if err != nil {
		if strings.Contains(err.Error(), "record not found") {
			return responses.Error(c, apperrors.NotFound("Store not found for this owner", nil))
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to get store", err))
	}

	if err := h.svc.RemoveItems(c.Context(), ownerID, campaignID, store.ID, itemIDStr); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			if appErr.Code == "not_found" {
				return responses.I18nError(c, apperrors.NotFound("Campaign or item not found", nil), lang)
			}
			if appErr.Code == "forbidden" {
				return responses.I18nError(c, apperrors.Forbidden("You don't have permission to modify this campaign", nil), lang)
			}
			return responses.I18nError(c, appErr, lang)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to remove item", err))
	}

	return c.SendStatus(fiber.StatusNoContent)
}
