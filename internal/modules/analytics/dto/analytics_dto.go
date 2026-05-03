package dto

import (
	"fmt"
	"time"
)

// AnalyticsPeriodRequest is parsed from query parameters.
type AnalyticsPeriodRequest struct {
	RangeKey    string `query:"range_key"    validate:"omitempty,oneof=today yesterday last_7_days last_30_days this_month last_month custom" example:"last_7_days"`
	FromDate    string `query:"from_date"    validate:"omitempty"                                                                              example:"2026-04-19T00:00:00Z"`
	ToDate      string `query:"to_date"      validate:"omitempty"                                                                              example:"2026-04-26T00:00:00Z"`
	CompareMode string `query:"compare_mode" validate:"omitempty,oneof=previous_period previous_year none"                                    example:"none"`
	Granularity string `query:"granularity"  validate:"omitempty,oneof=day week month"                                                        example:"day"`
}

// Validate returns an error when range_key=custom is missing either boundary.
func (r *AnalyticsPeriodRequest) Validate() error {
	if r.RangeKey == "custom" {
		if r.FromDate == "" || r.ToDate == "" {
			return fmt.Errorf("from_date and to_date are required when range_key is 'custom'")
		}
	}
	return nil
}

// AnalyticsPeriod is the parsed, internal period used by service and repository.
type AnalyticsPeriod struct {
	RangeKey    string
	FromDate    time.Time
	ToDate      time.Time
	CompareMode string
	Granularity string
}

// -------------------------------------------------------------------------
// Response: period block (mirrors the contract "period" object)
// -------------------------------------------------------------------------

// AnalyticsPeriodResponse is the resolved period metadata returned in every analytics response.
type AnalyticsPeriodResponse struct {
	RangeKey    string `json:"range_key"    example:"last_7_days"`
	FromDate    string `json:"from_date"    example:"2026-04-19T00:00:00Z"`
	ToDate      string `json:"to_date"      example:"2026-04-26T00:00:00Z"`
	CompareMode string `json:"compare_mode" example:"none"`
	Granularity string `json:"granularity"  example:"day"`
}

// -------------------------------------------------------------------------
// Response: summary blocks
// -------------------------------------------------------------------------

// AdminSummaryResponse is the flat summary for the platform-wide analytics view.
// The "stores" field counts all non-deleted stores on the platform.
type AdminSummaryResponse struct {
	Orders     int     `json:"orders"      example:"1250"`
	Revenue    float64 `json:"revenue"     example:"45000.00"`
	Customers  int     `json:"customers"   example:"800"`
	Stores     int     `json:"stores"      example:"42"`
	CancelRate float64 `json:"cancel_rate" example:"0.03"`
}

// StoreSummaryResponse is the flat summary for the store-scoped analytics view.
// The "stores" field is intentionally absent per the contract.
type StoreSummaryResponse struct {
	Orders     int     `json:"orders"      example:"320"`
	Revenue    float64 `json:"revenue"     example:"12000.00"`
	Customers  int     `json:"customers"   example:"210"`
	CancelRate float64 `json:"cancel_rate" example:"0.02"`
}

// -------------------------------------------------------------------------
// Response: chart primitives
// -------------------------------------------------------------------------

// ChartPoint is a single labelled data point used by every chart.
type ChartPoint struct {
	Label string  `json:"label" example:"2026-04-19"`
	Value float64 `json:"value" example:"6200"`
}

// ChartSeries is the universal chart wrapper returned by every chart field.
type ChartSeries struct {
	Name   string       `json:"name"   example:"Revenue & Orders"`
	Points []ChartPoint `json:"points"`
}

// -------------------------------------------------------------------------
// Response: charts blocks
// -------------------------------------------------------------------------

// AdminChartsResponse holds the three charts included in the platform analytics view.
type AdminChartsResponse struct {
	RevenueOrders ChartSeries `json:"revenue_orders"`
	OrderStatus   ChartSeries `json:"order_status"`
	RevenueByCity ChartSeries `json:"revenue_by_city"`
}

// StoreChartsResponse holds the three charts included in the store analytics view.
type StoreChartsResponse struct {
	RevenueOrders ChartSeries `json:"revenue_orders"`
	TopMenuItems  ChartSeries `json:"top_menu_items"`
	PeakHours     ChartSeries `json:"peak_hours"`
}

// -------------------------------------------------------------------------
// Response: top-level envelopes
// -------------------------------------------------------------------------

// PlatformAnalyticsResponse is the data payload for GET /api/v1/admin/analytics.
//
// scope is always "platform" for this endpoint.
// summary aggregates data across all stores in the selected period.
// charts contain time-series, status breakdown, and geographic revenue data.
type PlatformAnalyticsResponse struct {
	Scope   string                  `json:"scope"   example:"platform"`
	Period  AnalyticsPeriodResponse `json:"period"`
	Summary AdminSummaryResponse    `json:"summary"`
	Charts  AdminChartsResponse     `json:"charts"`
}

// StoreAnalyticsResponse is the data payload for GET /api/v1/stores/:store_id/analytics.
//
// scope is always "store" for this endpoint.
// store_id echoes back the requested store UUID.
// summary is limited exclusively to that store's orders in the selected period.
// charts are store-specific: top menu items sold and peak order hours replace the city revenue chart.
type StoreAnalyticsResponse struct {
	Scope   string                  `json:"scope"    example:"store"`
	StoreID string                  `json:"store_id" example:"660e8400-e29b-41d4-a716-446655440001"`
	Period  AnalyticsPeriodResponse `json:"period"`
	Summary StoreSummaryResponse    `json:"summary"`
	Charts  StoreChartsResponse     `json:"charts"`
}
