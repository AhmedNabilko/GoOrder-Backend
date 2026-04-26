package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	analyticsdto "github.com/robaa12/goorder-backend/internal/modules/analytics/dto"
	ordermodels "github.com/robaa12/goorder-backend/internal/modules/order/models"
	storemodels "github.com/robaa12/goorder-backend/internal/modules/store/models"
)

type AnalyticsRepository interface {
	GetPlatformSummary(ctx context.Context, period analyticsdto.AnalyticsPeriod) (analyticsdto.AnalyticsSummary, error)
	GetPlatformRevenueOrdersChart(ctx context.Context, period analyticsdto.AnalyticsPeriod) ([]analyticsdto.ChartPoint, error)
	GetPlatformOrderStatusChart(ctx context.Context, period analyticsdto.AnalyticsPeriod) ([]analyticsdto.ChartPoint, error)
	GetPlatformRevenueByCityChart(ctx context.Context, period analyticsdto.AnalyticsPeriod) ([]analyticsdto.ChartPoint, error)
	GetStoreSummary(ctx context.Context, storeID uuid.UUID, period analyticsdto.AnalyticsPeriod) (analyticsdto.AnalyticsSummary, error)
	GetStoreRevenueOrdersChart(ctx context.Context, storeID uuid.UUID, period analyticsdto.AnalyticsPeriod) ([]analyticsdto.ChartPoint, error)
	GetStoreOrderStatusChart(ctx context.Context, storeID uuid.UUID, period analyticsdto.AnalyticsPeriod) ([]analyticsdto.ChartPoint, error)
	GetStoreTopMenuItemsChart(ctx context.Context, storeID uuid.UUID, period analyticsdto.AnalyticsPeriod) ([]analyticsdto.ChartPoint, error)
	GetStorePeakHoursChart(ctx context.Context, storeID uuid.UUID, period analyticsdto.AnalyticsPeriod) ([]analyticsdto.ChartPoint, error)
	GetStoreCount(ctx context.Context) (int, error)
}

type analyticsRepository struct {
	db *gorm.DB
}

func NewAnalyticsRepository(db *gorm.DB) AnalyticsRepository {
	return &analyticsRepository{db: db}
}

func (r *analyticsRepository) GetPlatformSummary(ctx context.Context, period analyticsdto.AnalyticsPeriod) (analyticsdto.AnalyticsSummary, error) {
	var stats struct {
		Orders     int
		Revenue    float64
		Customers  int
		CancelRate float64
	}

	err := r.db.WithContext(ctx).Model(&ordermodels.Order{}).
		Select("COALESCE(COUNT(DISTINCT id), 0) as orders").
		Select("COALESCE(SUM(total_amount), 0) as revenue").
		Select("COALESCE(COUNT(DISTINCT customer_id), 0) as customers").
		Select("CASE WHEN COUNT(id) > 0 THEN COUNT(CASE WHEN status = 'cancelled' THEN 1 END)::float / COUNT(id)::float ELSE 0 END as cancel_rate").
		Where("created_at >= ? AND created_at < ? AND deleted_at IS NULL", period.FromDate, period.ToDate).
		Scan(&stats).Error

	if err != nil {
		return analyticsdto.AnalyticsSummary{}, err
	}

	storeCount, _ := r.GetStoreCount(ctx)

	return analyticsdto.AnalyticsSummary{
		Orders:     stats.Orders,
		Revenue:    stats.Revenue,
		Customers:  stats.Customers,
		Stores:     storeCount,
		CancelRate: stats.CancelRate,
	}, nil
}

func (r *analyticsRepository) GetPlatformRevenueOrdersChart(ctx context.Context, period analyticsdto.AnalyticsPeriod) ([]analyticsdto.ChartPoint, error) {
	var points []analyticsdto.ChartPoint

	query := r.db.WithContext(ctx).Model(&ordermodels.Order{}).
		Select("DATE(created_at) as label, COALESCE(SUM(total_amount), 0) as value").
		Where("created_at >= ? AND created_at < ? AND deleted_at IS NULL", period.FromDate, period.ToDate).
		Group("DATE(created_at)").
		Order("label")

	if period.Granularity == "week" {
		query = r.db.WithContext(ctx).Model(&ordermodels.Order{}).
			Select("DATE_TRUNC('week', created_at)::date as label_date, COALESCE(SUM(total_amount), 0) as value").
			Where("created_at >= ? AND created_at < ? AND deleted_at IS NULL", period.FromDate, period.ToDate).
			Group("DATE_TRUNC('week', created_at)").
			Order("label_date")
	} else if period.Granularity == "month" {
		query = r.db.WithContext(ctx).Model(&ordermodels.Order{}).
			Select("DATE_TRUNC('month', created_at)::date as label_date, COALESCE(SUM(total_amount), 0) as value").
			Where("created_at >= ? AND created_at < ? AND deleted_at IS NULL", period.FromDate, period.ToDate).
			Group("DATE_TRUNC('month', created_at)").
			Order("label_date")
	}

	err := query.Scan(&points).Error
	if err != nil {
		return nil, err
	}
	for i := range points {
		if points[i].LabelDate != "" {
			points[i].Label = points[i].LabelDate
		}
	}
	return points, nil
}

func (r *analyticsRepository) GetPlatformOrderStatusChart(ctx context.Context, period analyticsdto.AnalyticsPeriod) ([]analyticsdto.ChartPoint, error) {
	var points []analyticsdto.ChartPoint

	err := r.db.WithContext(ctx).Model(&ordermodels.Order{}).
		Select("status as label, COUNT(*)::float as value").
		Where("created_at >= ? AND created_at < ? AND deleted_at IS NULL", period.FromDate, period.ToDate).
		Group("status").
		Scan(&points).Error

	return points, err
}

func (r *analyticsRepository) GetPlatformRevenueByCityChart(ctx context.Context, period analyticsdto.AnalyticsPeriod) ([]analyticsdto.ChartPoint, error) {
	var points []analyticsdto.ChartPoint

	err := r.db.WithContext(ctx).Model(&ordermodels.Order{}).
		Select("COALESCE(c.name, 'Unknown') as label, COALESCE(SUM(o.total_amount), 0) as value").
		Joins("JOIN stores s ON s.id = o.store_id").
		Joins("JOIN cities c ON c.id = s.city_id").
		Where("o.created_at >= ? AND o.created_at < ? AND o.deleted_at IS NULL AND s.deleted_at IS NULL", period.FromDate, period.ToDate).
		Group("c.id, c.name").
		Order("value DESC").
		Limit(10).
		Scan(&points).Error

	return points, err
}

func (r *analyticsRepository) GetStoreSummary(ctx context.Context, storeID uuid.UUID, period analyticsdto.AnalyticsPeriod) (analyticsdto.AnalyticsSummary, error) {
	var stats struct {
		Orders     int
		Revenue    float64
		Customers  int
		CancelRate float64
	}

	err := r.db.WithContext(ctx).Model(&ordermodels.Order{}).
		Select("COALESCE(COUNT(DISTINCT id), 0) as orders").
		Select("COALESCE(SUM(total_amount), 0) as revenue").
		Select("COALESCE(COUNT(DISTINCT customer_id), 0) as customers").
		Select("CASE WHEN COUNT(id) > 0 THEN COUNT(CASE WHEN status = 'cancelled' THEN 1 END)::float / COUNT(id)::float ELSE 0 END as cancel_rate").
		Where("store_id = ? AND created_at >= ? AND created_at < ? AND deleted_at IS NULL", storeID, period.FromDate, period.ToDate).
		Scan(&stats).Error

	if err != nil {
		return analyticsdto.AnalyticsSummary{}, err
	}

	return analyticsdto.AnalyticsSummary{
		Orders:     stats.Orders,
		Revenue:    stats.Revenue,
		Customers:  stats.Customers,
		Stores:     1,
		CancelRate: stats.CancelRate,
	}, nil
}

func (r *analyticsRepository) GetStoreRevenueOrdersChart(ctx context.Context, storeID uuid.UUID, period analyticsdto.AnalyticsPeriod) ([]analyticsdto.ChartPoint, error) {
	var points []analyticsdto.ChartPoint

	query := r.db.WithContext(ctx).Model(&ordermodels.Order{}).
		Select("DATE(created_at) as label, COALESCE(SUM(total_amount), 0) as value").
		Where("store_id = ? AND created_at >= ? AND created_at < ? AND deleted_at IS NULL", storeID, period.FromDate, period.ToDate).
		Group("DATE(created_at)").
		Order("label")

	if period.Granularity == "week" {
		query = r.db.WithContext(ctx).Model(&ordermodels.Order{}).
			Select("DATE_TRUNC('week', created_at)::date as label_date, COALESCE(SUM(total_amount), 0) as value").
			Where("store_id = ? AND created_at >= ? AND created_at < ? AND deleted_at IS NULL", storeID, period.FromDate, period.ToDate).
			Group("DATE_TRUNC('week', created_at)").
			Order("label_date")
	} else if period.Granularity == "month" {
		query = r.db.WithContext(ctx).Model(&ordermodels.Order{}).
			Select("DATE_TRUNC('month', created_at)::date as label_date, COALESCE(SUM(total_amount), 0) as value").
			Where("store_id = ? AND created_at >= ? AND created_at < ? AND deleted_at IS NULL", storeID, period.FromDate, period.ToDate).
			Group("DATE_TRUNC('month', created_at)").
			Order("label_date")
	}

	err := query.Scan(&points).Error
	if err != nil {
		return nil, err
	}
	for i := range points {
		if points[i].LabelDate != "" {
			points[i].Label = points[i].LabelDate
		}
	}
	return points, nil
}

func (r *analyticsRepository) GetStoreOrderStatusChart(ctx context.Context, storeID uuid.UUID, period analyticsdto.AnalyticsPeriod) ([]analyticsdto.ChartPoint, error) {
	var points []analyticsdto.ChartPoint

	err := r.db.WithContext(ctx).Model(&ordermodels.Order{}).
		Select("status as label, COUNT(*)::float as value").
		Where("store_id = ? AND created_at >= ? AND created_at < ? AND deleted_at IS NULL", storeID, period.FromDate, period.ToDate).
		Group("status").
		Scan(&points).Error

	return points, err
}

func (r *analyticsRepository) GetStoreTopMenuItemsChart(ctx context.Context, storeID uuid.UUID, period analyticsdto.AnalyticsPeriod) ([]analyticsdto.ChartPoint, error) {
	var points []analyticsdto.ChartPoint

	err := r.db.WithContext(ctx).Model(&ordermodels.OrderItem{}).
		Select("COALESCE(mi.name, 'Unknown') as label, COALESCE(SUM(oi.quantity), 0) as value").
		Joins("JOIN orders o ON o.id = oi.order_id").
		Joins("JOIN menu_items mi ON mi.id = oi.menu_item_id").
		Where("o.store_id = ? AND o.created_at >= ? AND o.created_at < ? AND o.deleted_at IS NULL AND mi.deleted_at IS NULL", storeID, period.FromDate, period.ToDate).
		Group("mi.id, mi.name").
		Order("value DESC").
		Limit(10).
		Scan(&points).Error

	return points, err
}

func (r *analyticsRepository) GetStorePeakHoursChart(ctx context.Context, storeID uuid.UUID, period analyticsdto.AnalyticsPeriod) ([]analyticsdto.ChartPoint, error) {
	var points []analyticsdto.ChartPoint

	err := r.db.WithContext(ctx).Model(&ordermodels.Order{}).
		Select("TO_CHAR(created_at, 'HH24')::int as label, COUNT(*)::float as value").
		Where("store_id = ? AND created_at >= ? AND created_at < ? AND deleted_at IS NULL", storeID, period.FromDate, period.ToDate).
		Group("TO_CHAR(created_at, 'HH24')").
		Order("label").
		Scan(&points).Error

	return points, err
}

func (r *analyticsRepository) GetStoreCount(ctx context.Context) (int, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&storemodels.Store{}).
		Where("deleted_at IS NULL").
		Count(&count).Error
	return int(count), err
}