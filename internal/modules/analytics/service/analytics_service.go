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

// AnalyticsService is the application-facing analytics interface.
type AnalyticsService interface {
	GetPlatformAnalytics(ctx context.Context, periodReq *analyticsdto.AnalyticsPeriodRequest) (*analyticsdto.PlatformAnalyticsResponse, error)
	GetStoreAnalytics(ctx context.Context, storeID string, userRole string, userID string, periodReq *analyticsdto.AnalyticsPeriodRequest) (*analyticsdto.StoreAnalyticsResponse, error)
}

// StoreRepository is the minimal store-lookup interface the analytics service needs.
type StoreRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*storemodels.Store, error)
	GetByOwnerID(ctx context.Context, ownerID uuid.UUID) (*storemodels.Store, error)
}

type analyticsService struct {
	repo      repository.AnalyticsRepository
	storeRepo StoreRepository
}

// NewAnalyticsService constructs an AnalyticsService.
func NewAnalyticsService(repo repository.AnalyticsRepository, storeRepo StoreRepository) AnalyticsService {
	return &analyticsService{
		repo:      repo,
		storeRepo: storeRepo,
	}
}

// ---------------------------------------------------------------------------
// GetPlatformAnalytics — admin-only, platform-wide view
// ---------------------------------------------------------------------------

// GetPlatformAnalytics returns aggregated platform-wide analytics.
// Role enforcement is done at the route level (adminMW); the service does not
// duplicate that check to keep the layered design clean.
func (s *analyticsService) GetPlatformAnalytics(ctx context.Context, periodReq *analyticsdto.AnalyticsPeriodRequest) (*analyticsdto.PlatformAnalyticsResponse, error) {
	if err := periodReq.Validate(); err != nil {
		return nil, apperrors.BadRequest(err.Error(), nil)
	}

	period, err := s.parsePeriod(periodReq)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid period parameters: "+err.Error(), err)
	}

	summary, err := s.repo.GetPlatformSummary(ctx, period)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to retrieve platform summary", err)
	}

	revenueOrders, err := s.repo.GetPlatformRevenueOrdersChart(ctx, period)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to retrieve revenue/orders chart", err)
	}

	orderStatus, err := s.repo.GetPlatformOrderStatusChart(ctx, period)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to retrieve order-status chart", err)
	}

	revenueByCity, err := s.repo.GetPlatformRevenueByCityChart(ctx, period)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to retrieve revenue-by-city chart", err)
	}

	return &analyticsdto.PlatformAnalyticsResponse{
		Scope: "platform",
		Period: analyticsdto.AnalyticsPeriodResponse{
			RangeKey:    period.RangeKey,
			FromDate:    period.FromDate.Format(time.RFC3339),
			ToDate:      period.ToDate.Format(time.RFC3339),
			CompareMode: period.CompareMode,
			Granularity: period.Granularity,
		},
		Summary: summary,
		Charts: analyticsdto.AdminChartsResponse{
			RevenueOrders: revenueOrders,
			OrderStatus:   orderStatus,
			RevenueByCity: revenueByCity,
		},
	}, nil
}

// ---------------------------------------------------------------------------
// GetStoreAnalytics — store_owner (own store) or admin (any store)
// ---------------------------------------------------------------------------

func (s *analyticsService) GetStoreAnalytics(ctx context.Context, storeIDStr string, userRole string, userIDStr string, periodReq *analyticsdto.AnalyticsPeriodRequest) (*analyticsdto.StoreAnalyticsResponse, error) {
	storeID, err := uuid.Parse(storeIDStr)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid store_id format", nil)
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid user_id format", nil)
	}

	// Ownership check for store_owner role.
	if userRole == string(usermodels.RoleStoreOwner) {
		ownedStore, err := s.storeRepo.GetByOwnerID(ctx, userID)
		if err != nil {
			return nil, apperrors.ErrStoreNotFound
		}
		if ownedStore.ID != storeID {
			return nil, apperrors.Forbidden("Access denied: you can only view analytics for your own store", nil)
		}
	} else if userRole != string(usermodels.RoleAdmin) {
		return nil, apperrors.Forbidden("Access denied: admin or store_owner role required", nil)
	}

	// Verify the requested store exists.
	exists, err := s.repo.StoreExists(ctx, storeID)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to verify store existence", err)
	}
	if !exists {
		return nil, apperrors.ErrStoreNotFound
	}

	// Check for suspended store.
	store, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		return nil, apperrors.ErrStoreNotFound
	}
	if store.IsSuspended() {
		return nil, apperrors.Forbidden("Analytics are unavailable for suspended stores", nil)
	}

	if err := periodReq.Validate(); err != nil {
		return nil, apperrors.BadRequest(err.Error(), nil)
	}

	period, err := s.parsePeriod(periodReq)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid period parameters: "+err.Error(), err)
	}

	summary, err := s.repo.GetStoreSummary(ctx, storeID, period)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to retrieve store summary", err)
	}

	revenueOrders, err := s.repo.GetStoreRevenueOrdersChart(ctx, storeID, period)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to retrieve revenue/orders chart", err)
	}

	topMenuItems, err := s.repo.GetStoreTopMenuItemsChart(ctx, storeID, period)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to retrieve top menu items chart", err)
	}

	peakHours, err := s.repo.GetStorePeakHoursChart(ctx, storeID, period)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to retrieve peak hours chart", err)
	}

	return &analyticsdto.StoreAnalyticsResponse{
		Scope:   "store",
		StoreID: storeIDStr,
		Period: analyticsdto.AnalyticsPeriodResponse{
			RangeKey:    period.RangeKey,
			FromDate:    period.FromDate.Format(time.RFC3339),
			ToDate:      period.ToDate.Format(time.RFC3339),
			CompareMode: period.CompareMode,
			Granularity: period.Granularity,
		},
		Summary: summary,
		Charts: analyticsdto.StoreChartsResponse{
			RevenueOrders: revenueOrders,
			TopMenuItems:  topMenuItems,
			PeakHours:     peakHours,
		},
	}, nil
}

// ---------------------------------------------------------------------------
// parsePeriod resolves the request into an internal AnalyticsPeriod.
// ---------------------------------------------------------------------------

func (s *analyticsService) parsePeriod(req *analyticsdto.AnalyticsPeriodRequest) (analyticsdto.AnalyticsPeriod, error) {
	now := time.Now().UTC()

	rangeKey := req.RangeKey
	if rangeKey == "" {
		rangeKey = "last_7_days"
	}

	var fromDate, toDate time.Time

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
		firstOfThisMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
		fromDate = firstOfThisMonth.AddDate(0, -1, 0)
		toDate = firstOfThisMonth
	case "custom":
		parsed, err := time.Parse(time.RFC3339, req.FromDate)
		if err != nil {
			return analyticsdto.AnalyticsPeriod{}, err
		}
		fromDate = parsed

		parsed, err = time.Parse(time.RFC3339, req.ToDate)
		if err != nil {
			return analyticsdto.AnalyticsPeriod{}, err
		}
		toDate = parsed

		if !fromDate.Before(toDate) {
			return analyticsdto.AnalyticsPeriod{}, apperrors.BadRequest("from_date must be before to_date", nil)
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
