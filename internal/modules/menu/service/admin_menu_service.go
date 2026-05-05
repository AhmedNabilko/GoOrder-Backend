package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/menu/dto"
	"github.com/robaa12/goorder-backend/internal/modules/menu/repository"
)

type adminMenuService struct {
	*menuServiceBase
}

func NewAdminMenuService(base *menuServiceBase) AdminMenuService {
	return &adminMenuService{base}
}

func (s *adminMenuService) ListAdmin(ctx context.Context, storeID uuid.UUID, filter dto.AdminListMenuItemsFilter, lang string) ([]dto.MenuItemListResponse, int64, error) {
	repoFilter := repository.AdminListFilter{
		StoreID:        storeID,
		IsAvailable:    filter.IsAvailable,
		IsActive:       filter.IsActive,
		Search:         filter.Search,
		MinPrice:       filter.MinPrice,
		MaxPrice:       filter.MaxPrice,
		SortBy:         filter.SortBy,
		SortDir:        filter.SortDir,
		Page:           filter.Page,
		Limit:          filter.Limit,
		IncludeDeleted: filter.IncludeDeleted,
	}

	if filter.CategoryID != nil && *filter.CategoryID != "" {
		parsed, err := uuid.Parse(*filter.CategoryID)
		if err == nil {
			repoFilter.CategoryID = &parsed
		}
	}

	items, total, err := s.repo.ListAdmin(ctx, storeID, repoFilter)
	if err != nil {
		return nil, 0, errors.NewAppError("error.internal", "Failed to list menu items for admin", 500, err)
	}

	responses := make([]dto.MenuItemListResponse, len(items))
	for i, item := range items {
		responses[i] = s.buildMenuItemListResponse(&item, lang, nil)
	}

	return responses, total, nil
}

func (s *adminMenuService) HardDelete(ctx context.Context, id uuid.UUID) error {
	err := s.repo.HardDelete(ctx, id)
	if err != nil {
		return errors.NewAppError("error.internal", "Failed to hard delete menu item", 500, err)
	}
	return nil
}
