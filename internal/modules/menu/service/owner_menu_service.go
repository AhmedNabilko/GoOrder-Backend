package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/menu/dto"
	"github.com/robaa12/goorder-backend/internal/modules/menu/models"
	"github.com/robaa12/goorder-backend/internal/modules/menu/repository"
)

type ownerMenuService struct {
	*menuServiceBase
}

func NewOwnerMenuService(base *menuServiceBase) OwnerMenuService {
	return &ownerMenuService{base}
}

func (s *ownerMenuService) Create(ctx context.Context, storeID uuid.UUID, req *dto.CreateMenuItemRequest, lang string) (*dto.MenuItemResponse, error) {
	if req.Price.Base < 0 {
		return nil, errors.NewAppError("menu_item.invalid_price", "Price must be a non-negative value", 400, nil)
	}

	var catID *uuid.UUID
	if req.CategoryID != nil && *req.CategoryID != "" {
		parsed, err := s.validateCategoryID(ctx, *req.CategoryID, lang)
		if err != nil {
			return nil, err
		}
		catID = parsed
	}

	primaryCount := 0
	for _, img := range req.Images {
		if img.IsPrimary {
			primaryCount++
		}
	}
	if len(req.Images) > 0 {
		if primaryCount == 0 {
			return nil, errors.NewAppError("menu_item.missing_primary_image", "Exactly one image must be marked as primary", 400, nil)
		}
		if primaryCount > 1 {
			return nil, errors.NewAppError("menu_item.multiple_primary_images", "Only one image can be marked as primary", 400, nil)
		}
	}

	if err := s.validateTranslationCoverage(req.Translations); err != nil {
		return nil, err
	}

	if err := s.validateOptionGroups(req.Variants, true); err != nil {
		return nil, err
	}
	if err := s.validateOptionGroups(req.Options, false); err != nil {
		return nil, err
	}

	if err := s.validateNoDuplicateGroups(req.Variants, req.Options); err != nil {
		return nil, err
	}

	itemID := uuid.New()

	item := &models.MenuItem{
		StoreID:        storeID,
		CategoryID:     catID,
		BasePrice:      req.Price.Base,
		CompareAtPrice: req.Price.CompareAt,
		IsAvailable:    req.IsAvailable,
		IsActive:       req.IsActive,
		SortOrder:      req.SortOrder,
	}
	item.ID = itemID

	var translations []models.MenuItemTranslation
	for _, t := range req.Translations {
		translations = append(translations, models.MenuItemTranslation{
			Field: "name",
			Lang:  t.Lang,
			Value: t.Name,
		})
		if t.Description != nil {
			translations = append(translations, models.MenuItemTranslation{
				Field: "description",
				Lang:  t.Lang,
				Value: *t.Description,
			})
		}
	}

	images := make([]models.MenuItemImage, len(req.Images))
	for i, img := range req.Images {
		images[i] = models.MenuItemImage{
			URL:       img.URL,
			IsPrimary: img.IsPrimary,
			SortOrder: i,
		}
	}

	groups := s.buildGroupModels(itemID, req.Variants, true)
	groups = append(groups, s.buildGroupModels(itemID, req.Options, false)...)

	if err := s.repo.Create(ctx, item, translations, images, groups); err != nil {
		return nil, errors.NewAppError("error.internal", "Failed to create menu item", 500, err)
	}

	freshItem, err := s.repo.GetByID(ctx, itemID, storeID)
	if err != nil {
		return nil, err
	}

	return s.buildMenuItemResponse(freshItem, lang, nil), nil
}

func (s *ownerMenuService) Delete(ctx context.Context, storeID, id uuid.UUID, lang string) error {
	err := s.repo.Delete(ctx, id, storeID)
	if err != nil {
		return errors.NewAppError("menu_item.not_found", "Menu item not found", 404, err)
	}
	return nil
}

func (s *ownerMenuService) BulkToggle(ctx context.Context, storeID uuid.UUID, req *dto.BulkToggleRequest) (*dto.BulkToggleResponse, error) {
	if req.IsAvailable == nil && req.IsActive == nil {
		return nil, errors.NewAppError("menu_item.bulk_toggle_no_field", "At least one field (is_available or is_active) must be provided", 400, nil)
	}

	uuids := make([]uuid.UUID, len(req.IDs))
	for i, idStr := range req.IDs {
		parsed, err := uuid.Parse(idStr)
		if err != nil {
			return nil, errors.NewAppError("error.bad_request", "Invalid UUID in IDs array", 400, err)
		}
		uuids[i] = parsed
	}

	rowsAffected, err := s.repo.BulkToggle(ctx, storeID, uuids, req.IsAvailable, req.IsActive)
	if err != nil {
		return nil, errors.NewAppError("error.internal", "Failed to perform bulk toggle", 500, err)
	}

	return &dto.BulkToggleResponse{UpdatedCount: int(rowsAffected)}, nil
}

func (s *ownerMenuService) Update(ctx context.Context, id, storeID uuid.UUID, req *dto.UpdateMenuItemRequest, lang string) (*dto.MenuItemResponse, error) {
	existing, err := s.repo.GetByID(ctx, id, storeID)
	if err != nil {
		return nil, errors.NewAppError("menu_item.not_found", "Menu item not found", 404, err)
	}

	if req.CategoryID != nil {
		if *req.CategoryID == "" {
			existing.CategoryID = nil
		} else {
			parsed, err := s.validateCategoryID(ctx, *req.CategoryID, lang)
			if err != nil {
				return nil, err
			}
			existing.CategoryID = parsed
		}
	}

	if req.Price != nil {
		if req.Price.Base < 0 {
			return nil, errors.NewAppError("menu_item.invalid_price", "Price must be a non-negative value", 400, nil)
		}
		existing.BasePrice = req.Price.Base
		existing.CompareAtPrice = req.Price.CompareAt
	}

	if req.IsAvailable != nil {
		existing.IsAvailable = *req.IsAvailable
	}
	if req.IsActive != nil {
		existing.IsActive = *req.IsActive
	}
	if req.SortOrder != nil {
		existing.SortOrder = *req.SortOrder
	}

	var translations []models.MenuItemTranslation
	if req.Translations != nil {
		if err := s.validateTranslationCoverage(req.Translations); err != nil {
			return nil, err
		}
		for _, t := range req.Translations {
			translations = append(translations, models.MenuItemTranslation{
				Field: "name",
				Lang:  t.Lang,
				Value: t.Name,
			})
			if t.Description != nil {
				translations = append(translations, models.MenuItemTranslation{
					Field: "description",
					Lang:  t.Lang,
					Value: *t.Description,
				})
			}
		}
	}

	var images []models.MenuItemImage
	if req.Images != nil {
		primaryCount := 0
		for i, img := range req.Images {
			if img.IsPrimary {
				primaryCount++
			}
			images = append(images, models.MenuItemImage{
				URL:       img.URL,
				IsPrimary: img.IsPrimary,
				SortOrder: i,
			})
		}
		if len(req.Images) > 0 {
			if primaryCount == 0 {
				return nil, errors.NewAppError("menu_item.missing_primary_image", "Exactly one image must be marked as primary", 400, nil)
			}
			if primaryCount > 1 {
				return nil, errors.NewAppError("menu_item.multiple_primary_images", "Only one image can be marked as primary", 400, nil)
			}
		}
	}

	var groups []models.MenuItemOptionGroup
	if req.Variants != nil || req.Options != nil {
		if req.Variants != nil {
			if err := s.validateOptionGroups(req.Variants, true); err != nil {
				return nil, err
			}
			groups = append(groups, s.buildGroupModels(id, req.Variants, true)...)
		}
		if req.Options != nil {
			if err := s.validateOptionGroups(req.Options, false); err != nil {
				return nil, err
			}
			groups = append(groups, s.buildGroupModels(id, req.Options, false)...)
		}
	}

	if err := s.repo.Update(ctx, id, storeID, existing, translations, images, groups); err != nil {
		return nil, errors.NewAppError("error.internal", "Failed to update menu item", 500, err)
	}

	freshItem, err := s.repo.GetByID(ctx, id, storeID)
	if err != nil {
		return nil, err
	}

	return s.buildMenuItemResponse(freshItem, lang, nil), nil
}

func (s *ownerMenuService) GetByIDForEdit(ctx context.Context, id, storeID uuid.UUID) (*dto.MenuItemEditResponse, error) {
	item, err := s.repo.GetByID(ctx, id, storeID)
	if err != nil {
		return nil, errors.NewAppError("menu_item.not_found", "Menu item not found", 404, err)
	}

	resp := &dto.MenuItemEditResponse{
		ID:      item.ID.String(),
		StoreID: item.StoreID.String(),
		Price: dto.PriceResponse{
			Base:      item.BasePrice,
			CompareAt: item.CompareAtPrice,
		},
		IsAvailable:  item.IsAvailable,
		IsActive:     item.IsActive,
		SortOrder:    item.SortOrder,
		CreatedAt:    item.CreatedAt,
		UpdatedAt:    item.UpdatedAt,
		Images:       []dto.ImageResponse{},
		Translations: []dto.MenuItemTranslationData{},
		Variants:     []dto.OptionGroupEditResponse{},
		Options:      []dto.OptionGroupEditResponse{},
	}

	if item.CategoryID != nil {
		catID := item.CategoryID.String()
		resp.CategoryID = &catID
	}

	for _, img := range item.Images {
		resp.Images = append(resp.Images, dto.ImageResponse{
			ID:        img.ID.String(),
			URL:       img.URL,
			IsPrimary: img.IsPrimary,
			SortOrder: img.SortOrder,
		})
	}

	transMap := make(map[string]*dto.MenuItemTranslationData)
	for _, t := range item.Translations {
		if _, ok := transMap[t.Lang]; !ok {
			transMap[t.Lang] = &dto.MenuItemTranslationData{Lang: t.Lang}
		}
		if t.Field == "name" {
			transMap[t.Lang].Name = t.Value
		} else if t.Field == "description" {
			desc := t.Value
			transMap[t.Lang].Description = &desc
		}
	}
	for _, td := range transMap {
		resp.Translations = append(resp.Translations, *td)
	}

	for _, group := range item.OptionGroups {
		grpEdit := dto.OptionGroupEditResponse{
			ID:            group.ID.String(),
			IsRequired:    group.IsRequired,
			MinSelections: group.MinSelections,
			MaxSelections: group.MaxSelections,
			SortOrder:     group.SortOrder,
			Translations:  []dto.OptionGroupTranslationData{},
			Values:        []dto.OptionValueEditResponse{},
		}

		for _, t := range group.Translations {
			if t.Field == "name" {
				grpEdit.Translations = append(grpEdit.Translations, dto.OptionGroupTranslationData{
					Lang: t.Lang,
					Name: t.Value,
				})
			}
		}

		for _, val := range group.Values {
			valEdit := dto.OptionValueEditResponse{
				ID:              val.ID.String(),
				PriceAdjustment: val.PriceAdjustment,
				IsAvailable:     val.IsAvailable,
				SortOrder:       val.SortOrder,
				Translations:    []dto.OptionValueTranslationData{},
			}
			for _, t := range val.Translations {
				if t.Field == "name" {
					valEdit.Translations = append(valEdit.Translations, dto.OptionValueTranslationData{
						Lang: t.Lang,
						Name: t.Value,
					})
				}
			}
			grpEdit.Values = append(grpEdit.Values, valEdit)
		}

		if group.IsRequired {
			resp.Variants = append(resp.Variants, grpEdit)
		} else {
			resp.Options = append(resp.Options, grpEdit)
		}
	}

	return resp, nil
}

func (s *ownerMenuService) ToggleItem(ctx context.Context, storeID, id uuid.UUID, req *dto.ToggleMenuItemRequest) (*dto.BulkToggleResponse, error) {
	if req.IsAvailable == nil && req.IsActive == nil {
		return nil, errors.NewAppError("menu_item.bulk_toggle_no_field", "At least one field (is_available or is_active) must be provided", 400, nil)
	}

	rowsAffected, err := s.repo.BulkToggle(ctx, storeID, []uuid.UUID{id}, req.IsAvailable, req.IsActive)
	if err != nil {
		return nil, errors.NewAppError("error.internal", "Failed to toggle menu item", 500, err)
	}
	if rowsAffected == 0 {
		return nil, errors.NewAppError("menu_item.not_found", "Menu item not found", 404, nil)
	}

	return &dto.BulkToggleResponse{UpdatedCount: int(rowsAffected)}, nil
}

func (s *ownerMenuService) Reorder(ctx context.Context, storeID uuid.UUID, req *dto.ReorderRequest) (*dto.ReorderResponse, error) {
	repoItems := make([]repository.SortOrderItem, len(req.Items))
	for i, item := range req.Items {
		parsed, err := uuid.Parse(item.ID)
		if err != nil {
			return nil, errors.NewAppError("error.bad_request", "Invalid UUID in items array", 400, err)
		}
		repoItems[i] = repository.SortOrderItem{ID: parsed, SortOrder: item.SortOrder}
	}

	count, err := s.repo.BulkUpdateSortOrder(ctx, storeID, repoItems)
	if err != nil {
		return nil, errors.NewAppError("error.internal", "Failed to reorder menu items", 500, err)
	}

	return &dto.ReorderResponse{UpdatedCount: int(count)}, nil
}
