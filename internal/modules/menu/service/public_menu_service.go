package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/menu/dto"
	"github.com/robaa12/goorder-backend/internal/modules/menu/repository"
)

type publicMenuService struct {
	*menuServiceBase
}

func NewPublicMenuService(base *menuServiceBase) PublicMenuService {
	return &publicMenuService{base}
}

func (s *publicMenuService) GetByID(ctx context.Context, id, storeID uuid.UUID, lang string) (*dto.MenuItemResponse, error) {
	item, err := s.repo.GetByID(ctx, id, storeID)
	if err != nil {
		return nil, errors.NewAppError("menu_item.not_found", "Menu item not found", 404, err)
	}
	return s.buildMenuItemResponse(item, lang), nil
}

func (s *publicMenuService) List(ctx context.Context, storeID uuid.UUID, filter dto.ListMenuItemsFilter, isOwnerOrAdmin bool, lang string) ([]dto.MenuItemListResponse, int64, error) {
	trueVal := true
	if !isOwnerOrAdmin {
		filter.IsAvailable = &trueVal
		filter.IsActive = &trueVal
	}

	repoFilter := repository.ListFilter{
		StoreID:     storeID,
		IsAvailable: filter.IsAvailable,
		IsActive:    filter.IsActive,
		Search:      filter.Search,
		MinPrice:    filter.MinPrice,
		MaxPrice:    filter.MaxPrice,
		SortBy:      filter.SortBy,
		SortDir:     filter.SortDir,
		Page:        filter.Page,
		Limit:       filter.Limit,
	}

	if filter.CategoryID != nil && *filter.CategoryID != "" {
		parsed, err := uuid.Parse(*filter.CategoryID)
		if err == nil {
			repoFilter.CategoryID = &parsed
		}
	}

	items, total, err := s.repo.List(ctx, repoFilter)
	if err != nil {
		return nil, 0, errors.NewAppError("error.internal", "Failed to list menu items", 500, err)
	}

	responses := make([]dto.MenuItemListResponse, len(items))
	for i, item := range items {
		responses[i] = s.buildMenuItemListResponse(&item, lang)
	}

	return responses, total, nil
}

func (s *publicMenuService) GetStoreSectionedMenu(ctx context.Context, storeID uuid.UUID, lang string) (*dto.StoreSectionedMenuResponse, error) {
	trueVal := true
	repoFilter := repository.ListFilter{
		StoreID:     storeID,
		IsAvailable: &trueVal,
		IsActive:    &trueVal,
		Page:        1,
		Limit:       1000,
	}

	items, _, err := s.repo.ListWithDetails(ctx, repoFilter)
	if err != nil {
		return nil, errors.NewAppError("error.internal", "Failed to fetch store menu", 500, err)
	}

	categoryNames := make(map[uuid.UUID]string)
	for _, item := range items {
		if item.CategoryID != nil {
			if _, ok := categoryNames[*item.CategoryID]; !ok {
				catResp, catErr := s.categorySvc.GetByID(ctx, *item.CategoryID, lang)
				if catErr == nil {
					categoryNames[*item.CategoryID] = catResp.Name
				} else {
					categoryNames[*item.CategoryID] = ""
				}
			}
		}
	}

	type sectionKey struct {
		id   string
		name string
	}
	sectionMap := make(map[string]*dto.MenuSection)
	var sectionOrder []sectionKey
	var uncategorized *dto.MenuSection

	for _, item := range items {
		resp := s.buildMenuItemResponse(&item, lang)
		if resp == nil {
			continue
		}
		menuItem := *resp

		if item.CategoryID == nil {
			if uncategorized == nil {
				uncategorized = &dto.MenuSection{
					CategoryID:   nil,
					CategoryName: "Other",
					Items:        []dto.MenuItemResponse{},
				}
			}
			uncategorized.Items = append(uncategorized.Items, menuItem)
			continue
		}

		catIDStr := item.CategoryID.String()
		if _, ok := sectionMap[catIDStr]; !ok {
			catName := categoryNames[*item.CategoryID]
			sectionMap[catIDStr] = &dto.MenuSection{
				CategoryID:   &catIDStr,
				CategoryName: catName,
				Items:        []dto.MenuItemResponse{},
			}
			sectionOrder = append(sectionOrder, sectionKey{id: catIDStr, name: catName})
		}
		sectionMap[catIDStr].Items = append(sectionMap[catIDStr].Items, menuItem)
	}

	sections := make([]dto.MenuSection, 0, len(sectionOrder)+1)
	for _, key := range sectionOrder {
		sections = append(sections, *sectionMap[key.id])
	}
	if uncategorized != nil {
		sections = append(sections, *uncategorized)
	}

	return &dto.StoreSectionedMenuResponse{Sections: sections}, nil
}
