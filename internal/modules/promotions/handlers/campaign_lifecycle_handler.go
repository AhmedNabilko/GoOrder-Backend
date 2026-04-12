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

type CampaignLifecycleHandler struct {
	svc service.CampaignLifecycleService
}

func NewCampaignLifecycleHandler(svc service.CampaignLifecycleService) *CampaignLifecycleHandler {
	return &CampaignLifecycleHandler{svc: svc}
}

// UpdateStatus godoc
// @Summary Update campaign status
// @Description Update campaign status to active, paused, or retired. Status transitions: draft/paused to active (makes campaign live), active to paused (temporarily suspend), any to retired (permanently end). Active campaigns are evaluated during checkout. Paused campaigns can be reactivated. Retired is final and cannot be reversed.
// @ID           update-campaign-status
// @Tags         promotions
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param        campaignId path string true "Campaign UUID"
// @Param        request body dto.UpdateCampaignStatusRequest true "Status update request with status (active/paused/retired) and optional reason"
// @Success      200 {object} responses.Response{data=dto.CampaignLifecycleResponse} "Campaign status updated successfully"
// @Failure 400 {object} responses.Response "Invalid request or invalid status transition"
// @Failure 404 {object} responses.Response "Campaign not found"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/promotions/campaigns/{campaignId}/status [post]
func (h *CampaignLifecycleHandler) UpdateStatus(c *fiber.Ctx) error {
	campaignID, err := uuid.Parse(c.Params("campaignId"))
	if err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid campaign ID", err))
	}

	var req dto.UpdateCampaignStatusRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	var actionErr error
	switch req.Status {
	case "active":
		actionErr = h.svc.Activate(c.Context(), campaignID)
	case "paused":
		actionErr = h.svc.Pause(c.Context(), campaignID)
	case "retired":
		actionErr = h.svc.Retire(c.Context(), campaignID)
	default:
		return responses.Error(c, apperrors.BadRequest("Invalid status. Must be one of: active, paused, retired", nil))
	}

	if actionErr != nil {
		if appErr, ok := actionErr.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Failed to update campaign status", actionErr))
	}

	return responses.OK(c, "Campaign status updated successfully", dto.CampaignLifecycleResponse{
		CampaignID: campaignID.String(),
		Status:     req.Status,
	})
}
