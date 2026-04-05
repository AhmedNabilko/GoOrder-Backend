package handlers

import (
	"github.com/gofiber/fiber/v2"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/modules/promotions/service"
)

type PerformanceHandler struct {
	svc service.PerformanceService
}

func NewPerformanceHandler(svc service.PerformanceService) *PerformanceHandler {
	return &PerformanceHandler{svc: svc}
}

// List godoc
// @Summary List promotion performance snapshots
// @Description Return promotion performance metrics by campaign and date ordering
// @Tags promotions
// @Produce json
// @Security BearerAuth
// @Param campaign_id query string false "Campaign UUID"
// @Success 200 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/promotions/performance [get]
func (h *PerformanceHandler) List(c *fiber.Ctx) error {
	campaignID := c.Query("campaign_id")
	data, err := h.svc.ListSnapshots(c.Context(), campaignID)
	if err != nil {
		return responses.Error(c, apperrors.InternalServerError("Failed to list campaign performance", err))
	}
	return responses.OK(c, "Campaign performance listed", data)
}
