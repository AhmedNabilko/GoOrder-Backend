package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	analyticsdto "github.com/robaa12/goorder-backend/internal/modules/analytics/dto"
	ordermodels "github.com/robaa12/goorder-backend/internal/modules/order/models"
	storemodels "github.com/robaa12/goorder-backend/internal/modules/store/models"
)

// AnalyticsRepository defines all aggregate queries needed by the analytics service.
type AnalyticsRepository interface {
	// Platform-wide (admin)
	GetPlatformSummary(ctx context.Context, period analyticsdto.AnalyticsPeriod) (analyticsdto.AdminSummaryResponse, error)
	GetPlatformRevenueOrdersChart(ctx context.Context, period analyticsdto.AnalyticsPeriod) (analyticsdto.ChartSeries, error)
	GetPlatformOrderStatusChart(ctx context.Context, period analyticsdto.AnalyticsPeriod) (analyticsdto.ChartSeries, error)
	GetPlatformRevenueByCityChart(ctx context.Context, period analyticsdto.AnalyticsPeriod) (analyticsdto.ChartSeries, error)

	// Store-scoped (owner + admin)
	GetStoreSummary(ctx context.Context, storeID uuid.UUID, period analyticsdto.AnalyticsPeriod) (analyticsdto.StoreSummaryResponse, error)
	GetStoreRevenueOrdersChart(ctx context.Context, storeID uuid.UUID, period analyticsdto.AnalyticsPeriod) (analyticsdto.ChartSeries, error)
	GetStoreTopMenuItemsChart(ctx context.Context, storeID uuid.UUID, period analyticsdto.AnalyticsPeriod) (analyticsdto.ChartSeries, error)
	GetStorePeakHoursChart(ctx context.Context, storeID uuid.UUID, period analyticsdto.AnalyticsPeriod) (analyticsdto.ChartSeries, error)

	// Existence check
	StoreExists(ctx context.Context, storeID uuid.UUID) (bool, error)
}

type analyticsRepository struct {
	db *gorm.DB
}

// NewAnalyticsRepository returns a GORM-backed AnalyticsRepository.
func NewAnalyticsRepository(db *gorm.DB) AnalyticsRepository {
	return &analyticsRepository{db: db}
}

// ---------------------------------------------------------------------------
// Platform-wide queries
// ---------------------------------------------------------------------------

func (r *analyticsRepository) GetPlatformSummary(ctx context.Context, period analyticsdto.AnalyticsPeriod) (analyticsdto.AdminSummaryResponse, error) {
	// Order stats — single SELECT to avoid GORM overwriting columns.
	var stats struct {
		Orders     int
		Revenue    float64
		Customers  int
		CancelRate float64
	}

	err := r.db.WithContext(ctx).Model(&ordermodels.Order{}).
		Select(`
			COUNT(DISTINCT id)                                                                              AS orders,
			COALESCE(SUM(total_amount), 0)                                                                 AS revenue,
			COUNT(DISTINCT customer_id)                                                                    AS customers,
			CASE WHEN COUNT(id) > 0
			     THEN CAST(COUNT(CASE WHEN status = 'cancelled' THEN 1 END) AS float) / COUNT(id) * 100
			     ELSE 0
			END                                                                                            AS cancel_rate
		`).
		Where("created_at >= ? AND created_at < ? AND deleted_at IS NULL", period.FromDate, period.ToDate).
		Scan(&stats).Error
	if err != nil {
		return analyticsdto.AdminSummaryResponse{}, err
	}

	// Store count — separate lightweight query.
	var storeCount int64
	if err := r.db.WithContext(ctx).Model(&storemodels.Store{}).
		Where("deleted_at IS NULL").
		Count(&storeCount).Error; err != nil {
		storeCount = 0
	}

	return analyticsdto.AdminSummaryResponse{
		Orders:     stats.Orders,
		Revenue:    stats.Revenue,
		Customers:  stats.Customers,
		Stores:     int(storeCount),
		CancelRate: stats.CancelRate,
	}, nil
}

func (r *analyticsRepository) GetPlatformRevenueOrdersChart(ctx context.Context, period analyticsdto.AnalyticsPeriod) (analyticsdto.ChartSeries, error) {
	type row struct {
		DateLabel string
		Revenue   float64
	}

	var rows []row
	dateTrunc := dateTruncExpr(period.Granularity)

	err := r.db.WithContext(ctx).Model(&ordermodels.Order{}).
		Select(fmt.Sprintf("%s AS date_label, COALESCE(SUM(total_amount), 0) AS revenue", dateTrunc)).
		Where("created_at >= ? AND created_at < ? AND deleted_at IS NULL", period.FromDate, period.ToDate).
		Group(dateTrunc).
		Order("date_label").
		Scan(&rows).Error
	if err != nil {
		return analyticsdto.ChartSeries{}, err
	}

	points := make([]analyticsdto.ChartPoint, 0, len(rows))
	for _, r := range rows {
		points = append(points, analyticsdto.ChartPoint{Label: r.DateLabel, Value: r.Revenue})
	}
	return analyticsdto.ChartSeries{Name: "Revenue & Orders", Points: points}, nil
}

func (r *analyticsRepository) GetPlatformOrderStatusChart(ctx context.Context, period analyticsdto.AnalyticsPeriod) (analyticsdto.ChartSeries, error) {
	type row struct {
		Status string
		Count  float64
	}

	var rows []row
	err := r.db.WithContext(ctx).Model(&ordermodels.Order{}).
		Select("status, COUNT(*) AS count").
		Where("created_at >= ? AND created_at < ? AND deleted_at IS NULL", period.FromDate, period.ToDate).
		Group("status").
		Order("count DESC").
		Scan(&rows).Error
	if err != nil {
		return analyticsdto.ChartSeries{}, err
	}

	points := make([]analyticsdto.ChartPoint, 0, len(rows))
	for _, r := range rows {
		points = append(points, analyticsdto.ChartPoint{Label: r.Status, Value: r.Count})
	}
	return analyticsdto.ChartSeries{Name: "Order Status Breakdown", Points: points}, nil
}

func (r *analyticsRepository) GetPlatformRevenueByCityChart(ctx context.Context, period analyticsdto.AnalyticsPeriod) (analyticsdto.ChartSeries, error) {
	type row struct {
		City    string
		Revenue float64
	}

	var rows []row
	// Cities store their names in city_translations (field='name', lang='en').
	// LEFT JOIN so cities with no English translation still appear (UUID as fallback label).
	err := r.db.WithContext(ctx).
		Table("orders o").
		Select("COALESCE(ct.value, CAST(c.id AS TEXT)) AS city, COALESCE(SUM(o.total_amount), 0) AS revenue").
		Joins("JOIN stores s ON s.id = o.store_id").
		Joins("JOIN cities c ON c.id = s.city_id").
		Joins("LEFT JOIN city_translations ct ON ct.city_id = c.id AND ct.field = 'name' AND ct.lang = 'en' AND ct.deleted_at IS NULL").
		Where("o.created_at >= ? AND o.created_at < ? AND o.deleted_at IS NULL AND s.deleted_at IS NULL", period.FromDate, period.ToDate).
		Group("c.id, ct.value").
		Order("revenue DESC").
		Limit(10).
		Scan(&rows).Error
	if err != nil {
		return analyticsdto.ChartSeries{}, err
	}

	points := make([]analyticsdto.ChartPoint, 0, len(rows))
	for _, r := range rows {
		points = append(points, analyticsdto.ChartPoint{Label: r.City, Value: r.Revenue})
	}
	return analyticsdto.ChartSeries{Name: "Revenue by City", Points: points}, nil
}

// ---------------------------------------------------------------------------
// Store-scoped queries
// ---------------------------------------------------------------------------

func (r *analyticsRepository) GetStoreSummary(ctx context.Context, storeID uuid.UUID, period analyticsdto.AnalyticsPeriod) (analyticsdto.StoreSummaryResponse, error) {
	var stats struct {
		Orders     int
		Revenue    float64
		Customers  int
		CancelRate float64
	}

	err := r.db.WithContext(ctx).Model(&ordermodels.Order{}).
		Select(`
			COUNT(DISTINCT id)                                                                              AS orders,
			COALESCE(SUM(total_amount), 0)                                                                 AS revenue,
			COUNT(DISTINCT customer_id)                                                                    AS customers,
			CASE WHEN COUNT(id) > 0
			     THEN CAST(COUNT(CASE WHEN status = 'cancelled' THEN 1 END) AS float) / COUNT(id) * 100
			     ELSE 0
			END                                                                                            AS cancel_rate
		`).
		Where("store_id = ? AND created_at >= ? AND created_at < ? AND deleted_at IS NULL", storeID, period.FromDate, period.ToDate).
		Scan(&stats).Error
	if err != nil {
		return analyticsdto.StoreSummaryResponse{}, err
	}

	return analyticsdto.StoreSummaryResponse{
		Orders:     stats.Orders,
		Revenue:    stats.Revenue,
		Customers:  stats.Customers,
		CancelRate: stats.CancelRate,
	}, nil
}

func (r *analyticsRepository) GetStoreRevenueOrdersChart(ctx context.Context, storeID uuid.UUID, period analyticsdto.AnalyticsPeriod) (analyticsdto.ChartSeries, error) {
	type row struct {
		DateLabel string
		Revenue   float64
	}

	var rows []row
	dateTrunc := dateTruncExpr(period.Granularity)

	err := r.db.WithContext(ctx).Model(&ordermodels.Order{}).
		Select(fmt.Sprintf("%s AS date_label, COALESCE(SUM(total_amount), 0) AS revenue", dateTrunc)).
		Where("store_id = ? AND created_at >= ? AND created_at < ? AND deleted_at IS NULL", storeID, period.FromDate, period.ToDate).
		Group(dateTrunc).
		Order("date_label").
		Scan(&rows).Error
	if err != nil {
		return analyticsdto.ChartSeries{}, err
	}

	points := make([]analyticsdto.ChartPoint, 0, len(rows))
	for _, r := range rows {
		points = append(points, analyticsdto.ChartPoint{Label: r.DateLabel, Value: r.Revenue})
	}
	return analyticsdto.ChartSeries{Name: "Revenue & Orders", Points: points}, nil
}

func (r *analyticsRepository) GetStoreTopMenuItemsChart(ctx context.Context, storeID uuid.UUID, period analyticsdto.AnalyticsPeriod) (analyticsdto.ChartSeries, error) {
	type row struct {
		Label string
		Value float64
	}

	var rows []row
	// Use oi.item_name — a denormalized snapshot stored on order_items at order time.
	// menu_items has no name column; names live in menu_item_translations.
	// Grouping by item_name correctly aggregates across the same dish even if the
	// underlying menu_item_id changes over time (e.g. item recreated).
	err := r.db.WithContext(ctx).
		Table("order_items oi").
		Select("oi.item_name AS label, COALESCE(SUM(oi.quantity), 0) AS value").
		Joins("JOIN orders o ON o.id = oi.order_id").
		Where("o.store_id = ? AND o.created_at >= ? AND o.created_at < ? AND o.deleted_at IS NULL AND oi.deleted_at IS NULL", storeID, period.FromDate, period.ToDate).
		Group("oi.item_name").
		Order("value DESC").
		Limit(10).
		Scan(&rows).Error
	if err != nil {
		return analyticsdto.ChartSeries{}, err
	}

	points := make([]analyticsdto.ChartPoint, 0, len(rows))
	for _, r := range rows {
		points = append(points, analyticsdto.ChartPoint{Label: r.Label, Value: r.Value})
	}
	return analyticsdto.ChartSeries{Name: "Top Menu Items", Points: points}, nil
}

func (r *analyticsRepository) GetStorePeakHoursChart(ctx context.Context, storeID uuid.UUID, period analyticsdto.AnalyticsPeriod) (analyticsdto.ChartSeries, error) {
	type row struct {
		HourLabel string
		Count     float64
	}

	var rows []row
	// Cast to text to get a string label like "07", "13", etc.
	err := r.db.WithContext(ctx).Model(&ordermodels.Order{}).
		Select("TO_CHAR(created_at, 'HH24:00') AS hour_label, COUNT(*) AS count").
		Where("store_id = ? AND created_at >= ? AND created_at < ? AND deleted_at IS NULL", storeID, period.FromDate, period.ToDate).
		Group("TO_CHAR(created_at, 'HH24:00')").
		Order("hour_label").
		Scan(&rows).Error
	if err != nil {
		return analyticsdto.ChartSeries{}, err
	}

	points := make([]analyticsdto.ChartPoint, 0, len(rows))
	for _, r := range rows {
		points = append(points, analyticsdto.ChartPoint{Label: r.HourLabel, Value: r.Count})
	}
	return analyticsdto.ChartSeries{Name: "Peak Hours", Points: points}, nil
}

// ---------------------------------------------------------------------------
// Existence check
// ---------------------------------------------------------------------------

func (r *analyticsRepository) StoreExists(ctx context.Context, storeID uuid.UUID) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&storemodels.Store{}).
		Where("id = ? AND deleted_at IS NULL", storeID).
		Count(&count).Error
	return count > 0, err
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// dateTruncExpr returns the SQL expression that truncates created_at to the
// requested granularity and casts it to a text label.
func dateTruncExpr(granularity string) string {
	switch granularity {
	case "week":
		return "TO_CHAR(DATE_TRUNC('week', created_at), 'YYYY-MM-DD')"
	case "month":
		return "TO_CHAR(DATE_TRUNC('month', created_at), 'YYYY-MM-DD')"
	default: // "day" or unset
		return "TO_CHAR(DATE(created_at), 'YYYY-MM-DD')"
	}
}
