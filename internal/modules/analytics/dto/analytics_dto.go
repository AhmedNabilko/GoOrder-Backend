package dto

import "time"

type AnalyticsPeriodRequest struct {
	RangeKey    string `query:"range_key" validate:"omitempty,oneof=today yesterday last_7_days last_30_days this_month last_month custom" example:"last_7_days"`
	FromDate    string `query:"from_date" validate:"omitempty,rfc3339" example:"2026-04-19T00:00:00Z"`
	ToDate      string `query:"to_date" validate:"omitempty,rfc3339" example:"2026-04-26T00:00:00Z"`
	CompareMode string `query:"compare_mode" validate:"omitempty,oneof=previous_period previous_year none" example:"none"`
	Granularity string `query:"granularity" validate:"omitempty,oneof=day week month" example:"day"`
}

func (r *AnalyticsPeriodRequest) Validate() error {
	if r.RangeKey == "custom" {
		if r.FromDate == "" || r.ToDate == "" {
			return nil
		}
	}
	return nil
}

type AnalyticsPeriodResponse struct {
	RangeKey    string `json:"range_key"`
	FromDate    string `json:"from_date"`
	ToDate      string `json:"to_date"`
	CompareMode string `json:"compare_mode"`
	Granularity string `json:"granularity"`
}

type AnalyticsScopeResponse struct {
	Scope string  `json:"scope"`
	StoreID *string `json:"store_id,omitempty"`
}

type AnalyticsSummary struct {
	Orders     int     `json:"orders"`
	Revenue    float64 `json:"revenue"`
	Customers  int     `json:"customers"`
	Stores     int     `json:"stores"`
	CancelRate float64 `json:"cancel_rate"`
}

type ChartPoint struct {
	Label     string  `json:"label"`
	LabelDate string  `json:"label_date,omitempty"`
	Value     float64 `json:"value"`
}

type ChartSeries struct {
	Name   string       `json:"name"`
	Points []ChartPoint `json:"points"`
}

type AnalyticsCharts struct {
	RevenueOrders *ChartSeries `json:"revenue_orders,omitempty"`
	OrderStatus   *ChartSeries `json:"order_status,omitempty"`
	RevenueByCity *ChartSeries `json:"revenue_by_city,omitempty"`
	TopMenuItems  *ChartSeries `json:"top_menu_items,omitempty"`
	PeakHours     *ChartSeries `json:"peak_hours,omitempty"`
}

type PlatformAnalyticsResponse struct {
	Scope   AnalyticsScopeResponse   `json:"scope"`
	Period  AnalyticsPeriodResponse  `json:"period"`
	Summary AnalyticsSummary         `json:"summary"`
	Charts  AnalyticsCharts          `json:"charts"`
}

type StoreAnalyticsResponse struct {
	Scope   AnalyticsScopeResponse   `json:"scope"`
	Period  AnalyticsPeriodResponse  `json:"period"`
	Summary AnalyticsSummary         `json:"summary"`
	Charts  AnalyticsCharts          `json:"charts"`
}

type AnalyticsPeriod struct {
	RangeKey    string
	FromDate    time.Time
	ToDate      time.Time
	CompareMode string
	Granularity string
}

type AnalyticsScope struct {
	ScopeType string
	ScopeID   *string
	AccessRole string
}