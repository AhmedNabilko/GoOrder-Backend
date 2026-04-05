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
// @Summary Create promotion campaign
// @Description Create a new promotion campaign in draft state
// @Tags promotions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CampaignCreateRequest true "Create campaign request"
// @Success 201 {object} responses.Response
// @Failure 400 {object} responses.Response
// @Failure 401 {object} responses.Response
// @Failure 403 {object} responses.Response
// @Failure 500 {object} responses.Response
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
// @Summary List promotion campaigns
// @Description List campaigns with optional filters
// @Tags promotions
// @Produce json
// @Security BearerAuth
// @Success 200 {object} responses.Response
// @Failure 500 {object} responses.Response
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
// @Summary Get promotion campaign by ID
// @Description Get campaign details by ID
// @Tags promotions
// @Produce json
// @Security BearerAuth
// @Param campaignId path string true "Campaign UUID"
// @Success 200 {object} responses.Response
// @Failure 400 {object} responses.Response
// @Failure 404 {object} responses.Response
// @Failure 500 {object} responses.Response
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
