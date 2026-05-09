package service

import (
	"context"
	stdErrors "errors"
	"strings"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/favorites/dto"
	"github.com/robaa12/goorder-backend/internal/modules/favorites/models"
	"github.com/robaa12/goorder-backend/internal/modules/favorites/repository"
	"gorm.io/gorm"
)

type FavoriteService interface {
	AddFavorite(ctx context.Context, userID uuid.UUID, req *dto.AddFavoriteRequest) (*dto.FavoriteResponse, error)
	RemoveFavorite(ctx context.Context, userID uuid.UUID, entityID uuid.UUID, entityType string) error
	ListFavorites(ctx context.Context, userID uuid.UUID, req *dto.FavoriteSearchRequest) (*dto.FavoriteListResponse, error)
}

type favoriteService struct {
	repo repository.FavoriteRepository
}

func NewFavoriteService(repo repository.FavoriteRepository) FavoriteService {
	return &favoriteService{repo: repo}
}

func (s *favoriteService) AddFavorite(ctx context.Context, userID uuid.UUID, req *dto.AddFavoriteRequest) (*dto.FavoriteResponse, error) {
	entityType := models.FavoriteType(req.EntityType)

	exists, err := s.repo.Exists(ctx, userID, req.EntityID, entityType)
	if err != nil {
		return nil, errors.InternalServerError("Failed to check favorite", err)
	}
	if exists {
		return nil, errors.Conflict("Already in favorites", nil)
	}

	var entityName string
	var entityImage *string

	if entityType == models.FavoriteTypeStore {
		entityName, entityImage, err = s.repo.GetStoreInfo(ctx, req.EntityID)
		if err != nil {
			if stdErrors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.NotFound("Store not found", nil)
			}
			return nil, errors.InternalServerError("Failed to fetch store info", err)
		}
	} else if entityType == models.FavoriteTypeMall {
		entityName, entityImage, err = s.repo.GetMallInfo(ctx, req.EntityID)
		if err != nil {
			if stdErrors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.NotFound("Mall not found", nil)
			}
			return nil, errors.InternalServerError("Failed to fetch mall info", err)
		}
	}

	fav := &models.Favorite{
		UserID:      userID,
		EntityID:    req.EntityID,
		EntityType:  entityType,
		EntityName:  entityName,
		EntityImage: entityImage,
	}

	if err := s.repo.Add(ctx, fav); err != nil {
		return nil, errors.InternalServerError("Failed to add favorite", err)
	}

	return toResponse(fav), nil
}

func (s *favoriteService) RemoveFavorite(ctx context.Context, userID uuid.UUID, entityID uuid.UUID, entityType string) error {
	favType := models.FavoriteType(entityType)

	err := s.repo.Remove(ctx, userID, entityID, favType)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.NotFound("Favorite not found", nil)
		}
		return errors.InternalServerError("Failed to remove favorite", err)
	}

	return nil
}

func (s *favoriteService) ListFavorites(ctx context.Context, userID uuid.UUID, req *dto.FavoriteSearchRequest) (*dto.FavoriteListResponse, error) {
	if req.Query != nil {
		q := strings.TrimSpace(*req.Query)
		if q == "" {
			req.Query = nil
		} else {
			req.Query = &q
		}
	}

	if req.EntityType != nil {
		entityType := strings.ToLower(strings.TrimSpace(*req.EntityType))
		if entityType == "" {
			req.EntityType = nil
		} else {
			req.EntityType = &entityType
		}
	}

	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 20
	}
	if req.PageSize > 100 {
		req.PageSize = 100
	}

	filter := repository.ListFilter{
		Query:      req.Query,
		EntityType: req.EntityType,
		Page:       req.Page,
		Limit:      req.PageSize,
		SortBy:     req.SortBy,
		SortDir:    req.SortDir,
	}

	favorites, total, err := s.repo.GetByUser(ctx, userID, filter)
	if err != nil {
		return nil, errors.InternalServerError("Failed to list favorites", err)
	}

	items := make([]dto.FavoriteResponse, 0, len(favorites))
	for _, f := range favorites {
		items = append(items, *toResponse(&f))
	}

	return &dto.FavoriteListResponse{
		Items:    items,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}

func toResponse(fav *models.Favorite) *dto.FavoriteResponse {
	return &dto.FavoriteResponse{
		ID:          fav.ID,
		EntityID:    fav.EntityID,
		EntityType:  string(fav.EntityType),
		EntityName:  fav.EntityName,
		EntityImage: fav.EntityImage,
		CreatedAt:   fav.CreatedAt,
	}
}
