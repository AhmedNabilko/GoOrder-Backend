package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/modules/promotions/service"
)

type CampaignLifecycleHandler struct {
	svc service.CampaignLifecycleService
}

func NewCampaignLifecycleHandler(svc service.CampaignLifecycleService) *CampaignLifecycleHandler {
	return &CampaignLifecycleHandler{svc: svc}
}

// Activate godoc
// @Summary Activate promotion campaign
// @Description Activate a campaign from draft or paused state
// @Tags promotions
// @Produce json
// @Security BearerAuth
// @Param campaignId path string true "Campaign UUID"
// @Success 200 {object} responses.Response
// @Failure 400 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/promotions/campaigns/{campaignId}/activate [post]
func (h *CampaignLifecycleHandler) Activate(c *fiber.Ctx) error {
	campaignID, err := uuid.Parse(c.Params("campaignId"))
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid campaign ID", err))
	}
	if err := h.svc.Activate(c.Context(), campaignID); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to activate campaign", err))
	}
	return responses.OK(c, "Campaign activated", nil)
}

// Pause godoc
// @Summary Pause promotion campaign
// @Description Pause an active campaign
// @Tags promotions
// @Produce json
// @Security BearerAuth
// @Param campaignId path string true "Campaign UUID"
// @Success 200 {object} responses.Response
// @Failure 400 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/promotions/campaigns/{campaignId}/pause [post]
func (h *CampaignLifecycleHandler) Pause(c *fiber.Ctx) error {
	campaignID, err := uuid.Parse(c.Params("campaignId"))
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid campaign ID", err))
	}
	if err := h.svc.Pause(c.Context(), campaignID); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to pause campaign", err))
	}
	return responses.OK(c, "Campaign paused", nil)
}

// Retire godoc
// @Summary Retire promotion campaign
// @Description Retire a campaign and block new redemptions
// @Tags promotions
// @Produce json
// @Security BearerAuth
// @Param campaignId path string true "Campaign UUID"
// @Success 200 {object} responses.Response
// @Failure 400 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/promotions/campaigns/{campaignId}/retire [post]
func (h *CampaignLifecycleHandler) Retire(c *fiber.Ctx) error {
	campaignID, err := uuid.Parse(c.Params("campaignId"))
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid campaign ID", err))
	}
	if err := h.svc.Retire(c.Context(), campaignID); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to retire campaign", err))
	}
	return responses.OK(c, "Campaign retired", nil)
}
