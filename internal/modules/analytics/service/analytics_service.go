package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	analyticsdto "github.com/robaa12/goorder-backend/internal/modules/analytics/dto"
	"github.com/robaa12/goorder-backend/internal/modules/analytics/repository"
	storemodels "github.com/robaa12/goorder-backend/internal/modules/store/models"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
)

type AnalyticsService interface {
	GetPlatformAnalytics(ctx context.Context, userRole string, periodReq *analyticsdto.AnalyticsPeriodRequest) (*analyticsdto.PlatformAnalyticsResponse, error)
	GetStoreAnalytics(ctx context.Context, storeID string, userRole string, userID string, periodReq *analyticsdto.AnalyticsPeriodRequest) (*analyticsdto.StoreAnalyticsResponse, error)
}

type analyticsService struct {
	repo         repository.AnalyticsRepository
	storeRepo    StoreRepository
}

func NewAnalyticsService(repo repository.AnalyticsRepository, storeRepo StoreRepository) AnalyticsService {
	return &analyticsService{
		repo:      repo,
		storeRepo: storeRepo,
	}
}

type StoreRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*storemodels.Store, error)
	GetByOwnerID(ctx context.Context, ownerID uuid.UUID) (*storemodels.Store, error)
}

func (s *analyticsService) GetPlatformAnalytics(ctx context.Context, userRole string, periodReq *analyticsdto.AnalyticsPeriodRequest) (*analyticsdto.PlatformAnalyticsResponse, error) {
	if userRole != string(usermodels.RoleAdmin) {
		return nil, apperrors.Forbidden("Access denied: admin role required", nil)
	}

	period, err := s.parsePeriod(periodReq)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid period parameters", err)
	}

	summary, err := s.repo.GetPlatformSummary(ctx, period)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to get platform summary", err)
	}

	revenueOrders, _ := s.repo.GetPlatformRevenueOrdersChart(ctx, period)
	orderStatus, _ := s.repo.GetPlatformOrderStatusChart(ctx, period)
	revenueByCity, _ := s.repo.GetPlatformRevenueByCityChart(ctx, period)

	scope := analyticsdto.AnalyticsScopeResponse{
		Scope: "platform",
	}

	return &analyticsdto.PlatformAnalyticsResponse{
		Scope: scope,
		Period: analyticsdto.AnalyticsPeriodResponse{
			RangeKey:    periodReq.RangeKey,
			FromDate:    period.FromDate.Format(time.RFC3339),
			ToDate:      period.ToDate.Format(time.RFC3339),
			CompareMode: periodReq.CompareMode,
			Granularity: periodReq.Granularity,
		},
		Summary: summary,
		Charts: analyticsdto.AnalyticsCharts{
			RevenueOrders: &analyticsdto.ChartSeries{Name: "Revenue & Orders", Points: revenueOrders},
			OrderStatus:   &analyticsdto.ChartSeries{Name: "Order Status Breakdown", Points: orderStatus},
			RevenueByCity: &analyticsdto.ChartSeries{Name: "Revenue by City", Points: revenueByCity},
		},
	}, nil
}

func (s *analyticsService) GetStoreAnalytics(ctx context.Context, storeIDStr string, userRole string, userIDStr string, periodReq *analyticsdto.AnalyticsPeriodRequest) (*analyticsdto.StoreAnalyticsResponse, error) {
	storeID, err := uuid.Parse(storeIDStr)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid store_id format", nil)
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid user_id format", nil)
	}

	if userRole == string(usermodels.RoleStoreOwner) {
		store, err := s.storeRepo.GetByOwnerID(ctx, userID)
		if err != nil {
			return nil, apperrors.ErrStoreNotFound
		}
		if store.ID != storeID {
			return nil, apperrors.Forbidden("Access denied: you can only view your own store analytics", nil)
		}
	} else if userRole != string(usermodels.RoleAdmin) {
		return nil, apperrors.Forbidden("Access denied: admin or store owner role required", nil)
	}

	store, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		return nil, apperrors.ErrStoreNotFound
	}

	period, err := s.parsePeriod(periodReq)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid period parameters", err)
	}

	summary, err := s.repo.GetStoreSummary(ctx, storeID, period)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to get store summary", err)
	}

	revenueOrders, _ := s.repo.GetStoreRevenueOrdersChart(ctx, storeID, period)
	orderStatus, _ := s.repo.GetStoreOrderStatusChart(ctx, storeID, period)
	topMenuItems, _ := s.repo.GetStoreTopMenuItemsChart(ctx, storeID, period)
	peakHours, _ := s.repo.GetStorePeakHoursChart(ctx, storeID, period)

	storeIDStrResponse := store.ID.String()
	scope := analyticsdto.AnalyticsScopeResponse{
		Scope:   "store",
		StoreID: &storeIDStrResponse,
	}

	return &analyticsdto.StoreAnalyticsResponse{
		Scope: scope,
		Period: analyticsdto.AnalyticsPeriodResponse{
			RangeKey:    periodReq.RangeKey,
			FromDate:    period.FromDate.Format(time.RFC3339),
			ToDate:      period.ToDate.Format(time.RFC3339),
			CompareMode: periodReq.CompareMode,
			Granularity: periodReq.Granularity,
		},
		Summary: summary,
		Charts: analyticsdto.AnalyticsCharts{
			RevenueOrders: &analyticsdto.ChartSeries{Name: "Revenue & Orders", Points: revenueOrders},
			OrderStatus:   &analyticsdto.ChartSeries{Name: "Order Status Breakdown", Points: orderStatus},
			TopMenuItems:  &analyticsdto.ChartSeries{Name: "Top Menu Items", Points: topMenuItems},
			PeakHours:     &analyticsdto.ChartSeries{Name: "Peak Hours", Points: peakHours},
		},
	}, nil
}

func (s *analyticsService) parsePeriod(req *analyticsdto.AnalyticsPeriodRequest) (analyticsdto.AnalyticsPeriod, error) {
	now := time.Now().UTC()
	fromDate := now
	toDate := now
	rangeKey := req.RangeKey
	if rangeKey == "" {
		rangeKey = "last_7_days"
	}

	switch rangeKey {
	case "today":
		fromDate = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		toDate = fromDate.AddDate(0, 0, 1)
	case "yesterday":
		fromDate = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -1)
		toDate = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	case "last_7_days":
		fromDate = now.AddDate(0, 0, -7)
		toDate = now
	case "last_30_days":
		fromDate = now.AddDate(0, 0, -30)
		toDate = now
	case "this_month":
		fromDate = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
		toDate = now
	case "last_month":
		firstOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
		fromDate = firstOfMonth.AddDate(0, -1, 0)
		toDate = firstOfMonth
	case "custom":
		if req.FromDate != "" {
			parsed, err := time.Parse(time.RFC3339, req.FromDate)
			if err != nil {
				return analyticsdto.AnalyticsPeriod{}, err
			}
			fromDate = parsed
		}
		if req.ToDate != "" {
			parsed, err := time.Parse(time.RFC3339, req.ToDate)
			if err != nil {
				return analyticsdto.AnalyticsPeriod{}, err
			}
			toDate = parsed
		}
	default:
		fromDate = now.AddDate(0, 0, -7)
		toDate = now
	}

	granularity := req.Granularity
	if granularity == "" {
		granularity = "day"
	}

	compareMode := req.CompareMode
	if compareMode == "" {
		compareMode = "none"
	}

	return analyticsdto.AnalyticsPeriod{
		RangeKey:    rangeKey,
		FromDate:    fromDate,
		ToDate:      toDate,
		CompareMode: compareMode,
		Granularity: granularity,
	}, nil
}