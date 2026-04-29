package services

import (
	"context"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	favmodels "github.com/robaa12/goorder-backend/internal/modules/favorites/models"
	"github.com/robaa12/goorder-backend/internal/modules/store/dto"
	"github.com/robaa12/goorder-backend/internal/modules/store/models"
	"github.com/robaa12/goorder-backend/internal/modules/store/repository"
	"gorm.io/gorm"
)

// GetStoreByID fetches a store by ID (public, with optional distance calculation)
func (s *storeServiceBase) GetStoreByID(ctx context.Context, id uuid.UUID, lang string, userLat, userLng *float64, userID uuid.UUID) (*dto.StoreResponse, error) {
	store, err := s.storeRepo.GetByID(ctx, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NotFound("Store not found", err)
		}
		return nil, errors.InternalServerError("Failed to fetch store", err)
	}

	// Only return approved stores to public
	if store.Status != models.StatusApproved {
		return nil, errors.NotFound("Store not found", nil)
	}

	// Calculate distance if user location and store coordinates are available
	var distance *float64
	if userLat != nil && userLng != nil && store.Latitude != nil && store.Longitude != nil {
		dist := s.distCalc.HaversineDistance(*userLat, *userLng, *store.Latitude, *store.Longitude)
		distance = &dist
	}

	resp := s.toStoreResponse(store, lang, distance)
	if userID != uuid.Nil && s.favoriteRepo != nil {
		isFav, err := s.favoriteRepo.Exists(ctx, userID, id, favmodels.FavoriteTypeStore)
		if err != nil {
			return nil, errors.InternalServerError("Failed to load favorite status", err)
		}
		resp.IsFavorite = isFav
	}
	return resp, nil
}

// ListStores lists stores with filters (public)
func (s *storeServiceBase) ListStores(ctx context.Context, req *dto.StoreSearchRequest) (*dto.StoreListResponse, error) {
	var stores []models.Store
	var total int64
	var err error

	// Default pagination
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 20
	}
	if req.PageSize > 100 {
		req.PageSize = 100
	}

	baseFilter := repository.StoreFilter{
		CategoryID:     req.CategoryID,
		CityID:         req.CityID,
		MallID:         req.MallID,
		ZoneID:         req.ZoneID,
		CityName:       req.CityName,
		Status:         statusPtr(models.StatusApproved),
		IsFeatured:     req.IsFeatured,
		IsOpen:         req.IsOpen,
		DeliveryFeeMax: req.DeliveryFeeMax,
		Query:          req.Query,
		Lang:           req.Lang,
		Sort:           req.Sort,
		Order:          req.Order,
		Page:           req.Page,
		Limit:          req.PageSize,
	}

	// Proximity search
	if req.Latitude != nil && req.Longitude != nil && req.RadiusKM != nil {
		stores, total, err = s.storeRepo.SearchByLocation(ctx, *req.Latitude, *req.Longitude, *req.RadiusKM, baseFilter)
	} else {
		stores, total, err = s.storeRepo.List(ctx, baseFilter)
	}

	if err != nil {
		return nil, errors.InternalServerError("Failed to fetch stores", err)
	}

	// Convert to responses
	storeResponses := make([]dto.StoreResponse, len(stores))
	favoriteMap := map[uuid.UUID]bool{}
	if req.CurrentUserID != uuid.Nil && s.favoriteRepo != nil && len(stores) > 0 {
		storeIDs := make([]uuid.UUID, 0, len(stores))
		for _, store := range stores {
			storeIDs = append(storeIDs, store.ID)
		}
		favoriteMap, err = s.favoriteRepo.GetFavoriteIDs(ctx, req.CurrentUserID, favmodels.FavoriteTypeStore, storeIDs)
		if err != nil {
			return nil, errors.InternalServerError("Failed to load favorite status", err)
		}
	}
	for i, store := range stores {
		var distance *float64
		if req.Latitude != nil && req.Longitude != nil && store.Latitude != nil && store.Longitude != nil {
			dist := s.distCalc.HaversineDistance(*req.Latitude, *req.Longitude, *store.Latitude, *store.Longitude)
			distance = &dist
		}
		storeResponses[i] = *s.toStoreResponse(&store, req.Lang, distance)
		storeResponses[i].IsFavorite = favoriteMap[store.ID]
	}

	totalPages := int(total) / req.PageSize
	if int(total)%req.PageSize != 0 {
		totalPages++
	}

	return &dto.StoreListResponse{
		Stores:     storeResponses,
		Total:      total,
		Page:       req.Page,
		PageSize:   req.PageSize,
		TotalPages: totalPages,
	}, nil
}
