package admin

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/promotion/dto"
	"github.com/robaa12/goorder-backend/internal/modules/promotion/service/admin"
)

type CampaignHandler struct {
	svc admin.AdminCampaignService
}

func NewCampaignHandler(svc admin.AdminCampaignService) *CampaignHandler {
	return &CampaignHandler{svc: svc}
}

// Create godoc
// @Summary      Create promotional campaign
// @Description  Creates a new promotional campaign by an admin. Admins can only apply shipping discounts, not item discounts. Campaign status must follow sequential transitions: draft → active → inactive.
// @ID           create-admin-campaign
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param        store_id query string true "Store UUID"
// @Param        request body dto.CreateCampaignRequest true "Campaign data"
// @Success      201 {object} responses.Response{data=dto.CampaignResponse} "Campaign created successfully"
// @Failure      400 {object} responses.Response "Bad request - invalid input or state transition"
// @Failure      401 {object} responses.Response "Unauthorized"
// @Failure      403 {object} responses.Response "Forbidden - cannot apply item discounts"
// @Failure      422 {object} responses.Response "Validation error"
// @Failure      500 {object} responses.Response "Internal server error"
// @Router       /api/v1/admin/campaigns [post]
func (h *CampaignHandler) Create(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	adminID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.Error(c, apperrors.Unauthorized("Unauthorized", nil))
	}

	var req dto.CreateCampaignRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	storeIDStr := c.Query("store_id")
	if storeIDStr == "" {
		return responses.Error(c, apperrors.BadRequest("store_id query parameter is required", nil))
	}
	storeID, err := uuid.Parse(storeIDStr)
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid store_id", nil))
	}

	resp, err := h.svc.Create(c.Context(), adminID, storeID, &req)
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
// @Summary      List admin campaigns
// @Description  Returns a paginated list of promotional campaigns created by admins (OwnerID is null). Supports filtering by status, name, dates, and discount type.
// @ID           list-admin-campaigns
// @Tags         admin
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
// @Param        free_shipping query bool false "Filter by free shipping campaigns"
// @Param        item_discount query bool false "Filter by item discount campaigns"
// @Param        page query int false "Page number (default: 1)" default(1)
// @Param        limit query int false "Items per page, 1–100 (default: 20)" default(20)
// @Success      200 {object} responses.Response{data=dto.ListCampaignsResponse} "Campaigns fetched successfully"
// @Failure      400 {object} responses.Response "Bad request"
// @Failure      401 {object} responses.Response "Unauthorized"
// @Failure      500 {object} responses.Response "Internal server error"
// @Router       /api/v1/admin/campaigns [get]
func (h *CampaignHandler) List(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	adminID, err := contextutil.GetUserID(c)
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

	resp, err := h.svc.ListAdminCreated(c.Context(), adminID, filters)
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
// @Description  Retrieves a specific promotional campaign by its UUID. Returns campaign details with translations in the requested language.
// @ID           get-admin-campaign-by-id
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param        id path string true "Campaign UUID"
// @Success      200 {object} responses.Response{data=dto.CampaignResponse} "Campaign fetched successfully"
// @Failure      400 {object} responses.Response "Bad request - invalid ID"
// @Failure      401 {object} responses.Response "Unauthorized"
// @Failure      404 {object} responses.Response "Not found"
// @Failure      500 {object} responses.Response "Internal server error"
// @Router       /api/v1/admin/campaigns/{id} [get]
func (h *CampaignHandler) GetByID(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid campaign ID", nil))
	}

	resp, err := h.svc.GetByID(c.Context(), id, nil, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to get campaign", err))
	}

	return responses.OK(c, "Campaign fetched successfully", resp)
}

// GetByCode godoc
// @Summary      Get campaign by code
// @Description  Retrieves a specific promotional campaign by its promotional code. Optionally filters by store_id.
// @ID           get-admin-campaign-by-code
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param        code path string true "Campaign promotional code"
// @Param        store_id query string false "Filter by store UUID"
// @Success      200 {object} responses.Response{data=dto.CampaignResponse} "Campaign fetched successfully"
// @Failure      400 {object} responses.Response "Bad request - missing code"
// @Failure      401 {object} responses.Response "Unauthorized"
// @Failure      404 {object} responses.Response "Not found"
// @Failure      500 {object} responses.Response "Internal server error"
// @Router       /api/v1/admin/campaigns/code/{code} [get]
func (h *CampaignHandler) GetByCode(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	code := c.Params("code")
	if code == "" {
		return responses.Error(c, apperrors.BadRequest("Campaign code is required", nil))
	}

	var storeID *uuid.UUID
	if storeIDStr := c.Query("store_id"); storeIDStr != "" {
		id, err := uuid.Parse(storeIDStr)
		if err == nil {
			storeID = &id
		}
	}

	resp, err := h.svc.GetByCode(c.Context(), code, storeID, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to get campaign", err))
	}

	return responses.OK(c, "Campaign fetched successfully", resp)
}

// Update godoc
// @Summary      Update campaign
// @Description  Updates an existing promotional campaign. Admins cannot modify item discount fields. Status transitions must follow: draft → active → inactive. StartsAt can only be changed if campaign hasn't started yet.
// @ID           update-admin-campaign
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param        id path string true "Campaign UUID"
// @Param        request body dto.UpdateCampaignRequest true "Update payload"
// @Success      200 {object} responses.Response{data=dto.CampaignResponse} "Campaign updated successfully"
// @Failure      400 {object} responses.Response "Bad request - invalid input or state transition"
// @Failure      401 {object} responses.Response "Unauthorized"
// @Failure      403 {object} responses.Response "Forbidden - cannot modify item discounts or store owner campaigns"
// @Failure      404 {object} responses.Response "Not found"
// @Failure      422 {object} responses.Response "Validation error"
// @Failure      500 {object} responses.Response "Internal server error"
// @Router       /api/v1/admin/campaigns/{id} [put]
func (h *CampaignHandler) Update(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	adminID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.Error(c, apperrors.Unauthorized("Unauthorized", nil))
	}

	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid campaign ID", nil))
	}

	var req dto.UpdateCampaignRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	resp, err := h.svc.Update(c.Context(), adminID, id, &req)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to update campaign", err))
	}

	return responses.OK(c, "Campaign updated successfully", resp)
}

// Delete godoc
// @Summary      Delete campaign
// @Description  Deletes a promotional campaign created by an admin. Only campaigns with OwnerID null can be deleted.
// @ID           delete-admin-campaign
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param        id path string true "Campaign UUID"
// @Success      204 {object} responses.Response "Campaign deleted successfully"
// @Failure      400 {object} responses.Response "Bad request - invalid ID"
// @Failure      401 {object} responses.Response "Unauthorized"
// @Failure      403 {object} responses.Response "Forbidden - cannot delete store owner campaigns"
// @Failure      404 {object} responses.Response "Not found"
// @Failure      500 {object} responses.Response "Internal server error"
// @Router       /api/v1/admin/campaigns/{id} [delete]
func (h *CampaignHandler) Delete(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid campaign ID", nil))
	}

	if err := h.svc.Delete(c.Context(), id, nil); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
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
// @Summary      Add items to admin campaign
// @Description  Adds menu items to an admin-created campaign (OwnerID is null). Only the admin who created the campaign can add items.
// @ID           add-items-admin-campaign
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param        id path string true "Campaign UUID"
// @Param        request body AddItemsRequest true "Item IDs to add"
// @Success      200 {object} responses.Response "Items added successfully"
// @Failure      400 {object} responses.Response "Bad request - invalid input"
// @Failure      401 {object} responses.Response "Unauthorized"
// @Failure      403 {object} responses.Response "Forbidden - not the creator or store owner campaign"
// @Failure      404 {object} responses.Response "Campaign or item not found"
// @Failure      500 {object} responses.Response "Internal server error"
// @Router       /api/v1/admin/campaigns/{id}/items [post]
func (h *CampaignHandler) AddItems(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	adminID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.Error(c, apperrors.Unauthorized("Unauthorized", nil))
	}

	campaignIDStr := c.Params("id")
	campaignID, err := uuid.Parse(campaignIDStr)
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid campaign ID", nil))
	}

	var req AddItemsRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	if err := h.svc.AddItems(c.Context(), adminID, campaignID, req.ItemIDs); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to add items", err))
	}

	return responses.OK(c, "Items added successfully", nil)
}

// RemoveItems godoc
// @Summary      Remove item from admin campaign
// @Description  Removes a menu item from an admin-created campaign (OwnerID is null). Only the admin who created the campaign can remove items.
// @ID           remove-item-admin-campaign
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param        id path string true "Campaign UUID"
// @Param        itemId path string true "Menu item UUID"
// @Success      204 {object} responses.Response "Item removed successfully"
// @Failure      400 {object} responses.Response "Bad request - invalid input"
// @Failure      401 {object} responses.Response "Unauthorized"
// @Failure      403 {object} responses.Response "Forbidden - not the creator or store owner campaign"
// @Failure      404 {object} responses.Response "Campaign or item not found"
// @Failure      500 {object} responses.Response "Internal server error"
// @Router       /api/v1/admin/campaigns/{id}/items/{itemId} [delete]
func (h *CampaignHandler) RemoveItems(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	adminID, err := contextutil.GetUserID(c)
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

	if err := h.svc.RemoveItems(c.Context(), adminID, campaignID, itemIDStr); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to remove item", err))
	}

	return c.SendStatus(fiber.StatusNoContent)
}
