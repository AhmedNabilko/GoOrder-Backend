package handlers

import (
	"github.com/gofiber/fiber/v2"

	analyticsdto "github.com/robaa12/goorder-backend/internal/modules/analytics/dto"
	"github.com/robaa12/goorder-backend/internal/modules/analytics/service"
)

type AnalyticsHandler struct {
	service service.AnalyticsService
}

func NewAnalyticsHandler(svc service.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{service: svc}
}

// GetPlatformAnalytics godoc
// @Summary Get platform-wide analytics
// @Description Returns aggregated analytics data for the entire platform (all stores). Requires admin role.
// @Tags analytics
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param range_key query string false "Preset date range: today, yesterday, last_7_days, last_30_days, this_month, last_month, custom"
// @Param from_date query string false "Start date for custom range (RFC3339)"
// @Param to_date query string false "End date for custom range (RFC3339)"
// @Param compare_mode query string false "Comparison mode: previous_period, previous_year, none"
// @Param granularity query string false "Chart granularity: day, week, month"
// @Success 200 {object} fiber.Map "Analytics retrieved successfully"
// @Failure 401 {object} fiber.Map "Unauthorized - invalid or missing token"
// @Failure 403 {object} fiber.Map "Forbidden - admin role required"
// @Router /api/v1/admin/analytics [get]
func (h *AnalyticsHandler) GetPlatformAnalytics(c *fiber.Ctx) error {
	role, ok := c.Locals("role").(string)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "invalid user context")
	}

	var req analyticsdto.AnalyticsPeriodRequest
	if err := c.QueryParser(&req); err != nil {
		return err
	}

	data, err := h.service.GetPlatformAnalytics(c.Context(), role, &req)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Analytics retrieved",
		"data":    data,
	})
}

// GetStoreAnalytics godoc
// @Summary Get store analytics
// @Description Returns analytics data for a specific store. Store owners can only view their own store. Admins can view any store.
// @Tags analytics
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param store_id path string true "Store UUID"
// @Param range_key query string false "Preset date range: today, yesterday, last_7_days, last_30_days, this_month, last_month, custom"
// @Param from_date query string false "Start date for custom range (RFC3339)"
// @Param to_date query string false "End date for custom range (RFC3339)"
// @Param compare_mode query string false "Comparison mode: previous_period, previous_year, none"
// @Param granularity query string false "Chart granularity: day, week, month"
// @Success 200 {object} fiber.Map "Analytics retrieved successfully"
// @Failure 401 {object} fiber.Map "Unauthorized - invalid or missing token"
// @Failure 403 {object} fiber.Map "Forbidden - insufficient permissions"
// @Failure 404 {object} fiber.Map "Not found - store not found"
// @Router /api/v1/stores/{store_id}/analytics [get]
func (h *AnalyticsHandler) GetStoreAnalytics(c *fiber.Ctx) error {
	role, ok := c.Locals("role").(string)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "invalid user context")
	}

	userIDVal := c.Locals("userID")
	var userID string
	switch v := userIDVal.(type) {
	case string:
		userID = v
	default:
		return fiber.NewError(fiber.StatusUnauthorized, "invalid user context")
	}

	storeIDStr := c.Params("store_id")
	if storeIDStr == "" {
		return fiber.NewError(fiber.StatusBadRequest, "store_id is required")
	}

	var req analyticsdto.AnalyticsPeriodRequest
	if err := c.QueryParser(&req); err != nil {
		return err
	}

	data, err := h.service.GetStoreAnalytics(c.Context(), storeIDStr, role, userID, &req)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Analytics retrieved",
		"data":    data,
	})
}

func RegisterAnalyticsRoutes(app fiber.Router, authMW fiber.Handler, adminMW fiber.Handler, storeOwnerOrAdminMW fiber.Handler, analyticsHandler *AnalyticsHandler) {
	adminAnalytics := app.Group("/admin/analytics", authMW, adminMW)
	adminAnalytics.Get("", analyticsHandler.GetPlatformAnalytics)

	storeAnalytics := app.Group("/stores/:store_id/analytics", authMW, storeOwnerOrAdminMW)
	storeAnalytics.Get("", analyticsHandler.GetStoreAnalytics)
}