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
// @Summary View campaign performance metrics
// @Description Retrieve campaign performance analytics over time including total redemptions, unique customers, discount amounts, revenue impact, and trends. Use for ROI analysis and optimization decisions. Data is captured when redemptions are committed. Filter by campaign_id for specific campaign or omit for all campaigns. Results ordered by date (newest first).
// @ID           list-promotion-performance
// @Tags         promotions
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param        campaign_id query string false "Filter by campaign UUID (omit for all campaigns)"
// @Success      200 {object} responses.Response "Performance snapshots with metrics and campaign data"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/promotions/performance [get]
func (h *PerformanceHandler) List(c *fiber.Ctx) error {
	campaignID := c.Query("campaign_id")
	data, err := h.svc.ListSnapshots(c.Context(), campaignID)
	if err != nil {
		return responses.Error(c, apperrors.InternalServerError("Failed to list campaign performance", err))
	}
	return responses.OK(c, "Campaign performance listed", data)
}
