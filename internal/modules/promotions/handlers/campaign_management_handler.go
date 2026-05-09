package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/promotions/dto"
	"github.com/robaa12/goorder-backend/internal/modules/promotions/service"
)

type CampaignManagementHandler struct {
	svc service.CampaignManagementService
}

func NewCampaignManagementHandler(svc service.CampaignManagementService) *CampaignManagementHandler {
	return &CampaignManagementHandler{svc: svc}
}

// Create godoc
// @Summary Create a new promotion campaign
// @Description Create a new promotion campaign (offer/bundle/voucher) in draft state. Must be activated before applying to checkouts. Campaign types: offer (percentage/fixed discounts), bundle (product bundles), voucher (promo codes). Owner: system_admin (platform-wide) or store_owner (store-specific). Scope: application_wide (all stores) or store_scoped (single store).
// @ID           create-promotion-campaign
// @Tags         promotions
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param        request body dto.CampaignCreateRequest true "Campaign configuration including type, owner, scope, name, dates, and stacking rules"
// @Success      201 {object} responses.Response{data=dto.CampaignResponse} "Campaign created in draft state"
// @Failure 400 {object} responses.Response "Invalid request parameters"
// @Failure 401 {object} responses.Response "Unauthorized"
// @Failure 403 {object} responses.Response "Forbidden"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/promotions/campaigns [post]
func (h *CampaignManagementHandler) Create(c *fiber.Ctx) error {
	var req dto.CampaignCreateRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	actorID := c.Locals("userID")
	actorIDStr, _ := actorID.(string)
	campaign, err := h.svc.Create(c.Context(), &req, actorIDStr)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to create campaign", err))
	}

	return responses.Created(c, "Campaign created successfully", dto.CampaignResponse{
		ID:           campaign.ID.String(),
		CampaignType: string(campaign.CampaignType),
		OwnerType:    string(campaign.OwnerType),
		ScopeType:    string(campaign.ScopeType),
		Status:       string(campaign.Status),
		Name:         campaign.Name,
	})
}

// List godoc
// @Summary List all promotion campaigns
// @Description Retrieve campaigns with optional filters. Returns campaigns visible to authenticated user based on role and permissions. Useful for management dashboards. Filters: status (draft/active/paused/expired/retired/capped), owner_type (system_admin/store_owner), scope_type (application_wide/store_scoped), campaign_type (offer/bundle/voucher), search (name matching).
// @ID           list-promotion-campaigns
// @Tags         promotions
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param        status query string false "Filter by status: draft, active, paused, expired, retired, capped"
// @Param        owner_type query string false "Filter by owner: system_admin or store_owner"
// @Param        scope_type query string false "Filter by scope: application_wide or store_scoped"
// @Param        campaign_type query string false "Filter by type: offer, bundle, or voucher"
// @Param        search query string false "Search by campaign name (partial match)"
// @Success      200 {object} responses.Response{data=[]dto.CampaignResponse} "List of matching campaigns"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/promotions/campaigns [get]
func (h *CampaignManagementHandler) List(c *fiber.Ctx) error {
	filters := map[string]interface{}{}

	if status := c.Query("status"); status != "" {
		filters["status"] = status
	}
	if ownerType := c.Query("owner_type"); ownerType != "" {
		filters["owner_type"] = ownerType
	}
	if scopeType := c.Query("scope_type"); scopeType != "" {
		filters["scope_type"] = scopeType
	}
	if campaignType := c.Query("campaign_type"); campaignType != "" {
		filters["campaign_type"] = campaignType
	}
	if search := c.Query("search"); search != "" {
		filters["search"] = search
	}

	if sortBy := c.Query("sort_by"); sortBy != "" {
		filters["sort_by"] = sortBy
	}
	if sortDir := c.Query("sort_dir"); sortDir != "" {
		filters["sort_dir"] = sortDir
	}

	campaigns, err := h.svc.List(c.Context(), filters)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to list campaigns", err))
	}

	return responses.OK(c, "Campaigns retrieved successfully", campaigns)
}

// GetByID godoc
// @Summary Get campaign details by ID
// @Description Retrieve detailed information about a specific promotion campaign including type, status, ownership, scope, scheduling, and configuration. Use to view campaign details before editing or to display information to store owners/administrators.
// @ID           get-promotion-campaign
// @Tags         promotions
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param        campaignId path string true "Campaign UUID"
// @Success      200 {object} responses.Response{data=dto.CampaignResponse} "Campaign details retrieved"
// @Failure 400 {object} responses.Response "Invalid campaign ID format"
// @Failure 404 {object} responses.Response "Campaign not found"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/promotions/campaigns/{campaignId} [get]
func (h *CampaignManagementHandler) GetByID(c *fiber.Ctx) error {
	campaignID, err := uuid.Parse(c.Params("campaignId"))
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid campaign ID", err))
	}

	campaign, err := h.svc.GetByID(c.Context(), campaignID)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to get campaign", err))
	}

	return responses.OK(c, "Campaign retrieved successfully", campaign)
}
