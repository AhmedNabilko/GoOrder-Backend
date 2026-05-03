package handlers

import (
	"github.com/gofiber/fiber/v2"

	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	analyticsdto "github.com/robaa12/goorder-backend/internal/modules/analytics/dto"
	"github.com/robaa12/goorder-backend/internal/modules/analytics/service"
)

// AnalyticsHandler exposes analytics HTTP handlers.
type AnalyticsHandler struct {
	service service.AnalyticsService
}

// NewAnalyticsHandler constructs an AnalyticsHandler.
func NewAnalyticsHandler(svc service.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{service: svc}
}

// GetPlatformAnalytics godoc
// @Summary      Platform-wide analytics (admin)
// @Description  Returns aggregated analytics for the entire platform across all stores.
// @Description
// @Description  **Scope**: `platform` — data is never limited to a single store.
// @Description
// @Description  **Period resolution**:
// @Description  - Omit `range_key` to default to the last 7 days.
// @Description  - Use `range_key=custom` together with both `from_date` and `to_date` (RFC 3339, UTC).
// @Description  - All date boundaries are UTC half-open intervals: `[from_date, to_date)`.
// @Description
// @Description  **Charts returned**:
// @Description  - `revenue_orders` — daily/weekly/monthly revenue totals.
// @Description  - `order_status` — count per order status (completed, cancelled, …).
// @Description  - `revenue_by_city` — top-10 cities by revenue in the selected period.
// @Tags         analytics
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language  header    string  false  "Response language"  Enums(en, ar)  default(en)
// @Param        range_key        query     string  false  "Preset date range"  Enums(today, yesterday, last_7_days, last_30_days, this_month, last_month, custom)  default(last_7_days)
// @Param        from_date        query     string  false  "Range start — RFC 3339 UTC, required when range_key=custom"  example(2026-04-19T00:00:00Z)
// @Param        to_date          query     string  false  "Range end   — RFC 3339 UTC, required when range_key=custom"  example(2026-04-26T00:00:00Z)
// @Param        compare_mode     query     string  false  "Comparison strategy against a prior period"  Enums(previous_period, previous_year, none)  default(none)
// @Param        granularity      query     string  false  "Chart time-axis bucketing"                   Enums(day, week, month)                        default(day)
// @Success      200  {object}  responses.Response{data=analyticsdto.PlatformAnalyticsResponse}  "Analytics retrieved"
// @Failure      400  {object}  responses.ErrorResponse  "Invalid or missing query parameters (e.g. custom range without both dates, from_date ≥ to_date)"
// @Failure      401  {object}  responses.ErrorResponse  "Missing or invalid JWT token"
// @Failure      403  {object}  responses.ErrorResponse  "Admin role required"
// @Failure      500  {object}  responses.ErrorResponse  "Internal server error"
// @Router       /admin/analytics [get]
func (h *AnalyticsHandler) GetPlatformAnalytics(c *fiber.Ctx) error {
	var req analyticsdto.AnalyticsPeriodRequest
	if err := c.QueryParser(&req); err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid query parameters", err))
	}

	data, err := h.service.GetPlatformAnalytics(c.Context(), &req)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Unexpected error", err))
	}

	return responses.OK(c, "Analytics retrieved", data)
}

// GetStoreAnalytics godoc
// @Summary      Store analytics (owner or admin)
// @Description  Returns analytics scoped to a single store identified by `store_id`.
// @Description
// @Description  **Access rules**:
// @Description  - `store_owner` may only request analytics for stores they own; any other store returns 403.
// @Description  - `admin` may request analytics for any store.
// @Description  - Suspended stores return 403 with a clear message.
// @Description  - Non-existent stores return 404.
// @Description
// @Description  **Period resolution**: identical to the platform endpoint.
// @Description
// @Description  **Charts returned**:
// @Description  - `revenue_orders` — daily/weekly/monthly revenue totals for this store.
// @Description  - `top_menu_items` — top-10 menu items by quantity sold.
// @Description  - `peak_hours`     — order volume by hour of day (00:00–23:00).
// @Tags         analytics
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language  header    string  false  "Response language"  Enums(en, ar)  default(en)
// @Param        store_id         path      string  true   "Target store UUID"  example(660e8400-e29b-41d4-a716-446655440001)
// @Param        range_key        query     string  false  "Preset date range"  Enums(today, yesterday, last_7_days, last_30_days, this_month, last_month, custom)  default(last_7_days)
// @Param        from_date        query     string  false  "Range start — RFC 3339 UTC, required when range_key=custom"  example(2026-04-19T00:00:00Z)
// @Param        to_date          query     string  false  "Range end   — RFC 3339 UTC, required when range_key=custom"  example(2026-04-26T00:00:00Z)
// @Param        compare_mode     query     string  false  "Comparison strategy against a prior period"  Enums(previous_period, previous_year, none)  default(none)
// @Param        granularity      query     string  false  "Chart time-axis bucketing"                   Enums(day, week, month)                        default(day)
// @Success      200  {object}  responses.Response{data=analyticsdto.StoreAnalyticsResponse}  "Analytics retrieved"
// @Failure      400  {object}  responses.ErrorResponse  "Invalid or missing query parameters"
// @Failure      401  {object}  responses.ErrorResponse  "Missing or invalid JWT token"
// @Failure      403  {object}  responses.ErrorResponse  "Store owner requesting another store, or store is suspended"
// @Failure      404  {object}  responses.ErrorResponse  "Store not found"
// @Failure      500  {object}  responses.ErrorResponse  "Internal server error"
// @Router       /stores/{store_id}/analytics [get]
func (h *AnalyticsHandler) GetStoreAnalytics(c *fiber.Ctx) error {
	role := contextutil.GetUserRole(c)

	userID, err := contextutil.GetUserID(c)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.Unauthorized("Could not extract user identity", err))
	}

	storeIDStr := c.Params("store_id")
	if storeIDStr == "" {
		return responses.Error(c, apperrors.BadRequest("store_id path parameter is required", nil))
	}

	var req analyticsdto.AnalyticsPeriodRequest
	if err := c.QueryParser(&req); err != nil {
		return responses.Error(c, apperrors.BadRequest("Invalid query parameters", err))
	}

	data, err := h.service.GetStoreAnalytics(c.Context(), storeIDStr, string(role), userID.String(), &req)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, apperrors.InternalServerError("Unexpected error", err))
	}

	return responses.OK(c, "Analytics retrieved", data)
}

// RegisterAnalyticsRoutes mounts analytics endpoints onto the router.
func RegisterAnalyticsRoutes(app fiber.Router, authMW fiber.Handler, adminMW fiber.Handler, storeOwnerOrAdminMW fiber.Handler, analyticsHandler *AnalyticsHandler) {
	// Platform-wide admin analytics — admin role enforced by adminMW.
	adminAnalytics := app.Group("/admin/analytics", authMW, adminMW)
	adminAnalytics.Get("", analyticsHandler.GetPlatformAnalytics)

	// Store-scoped analytics — store_owner or admin enforced by storeOwnerOrAdminMW.
	storeAnalytics := app.Group("/stores/:store_id/analytics", authMW, storeOwnerOrAdminMW)
	storeAnalytics.Get("", analyticsHandler.GetStoreAnalytics)
}
