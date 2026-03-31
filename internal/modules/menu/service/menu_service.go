package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	categoryService "github.com/robaa12/goorder-backend/internal/modules/categories/service"
	"github.com/robaa12/goorder-backend/internal/modules/menu/dto"
	"github.com/robaa12/goorder-backend/internal/modules/menu/models"
	"github.com/robaa12/goorder-backend/internal/modules/menu/repository"
	"github.com/robaa12/goorder-backend/internal/pkg/s3"
)

type MenuService interface {
	Create(ctx context.Context, storeID uuid.UUID, req *dto.CreateMenuItemRequest, lang string) (*dto.MenuItemResponse, error)
	GetByID(ctx context.Context, id, storeID uuid.UUID, lang string) (*dto.MenuItemResponse, error)
	GetByIDForEdit(ctx context.Context, id, storeID uuid.UUID) (*dto.MenuItemEditResponse, error)
	Delete(ctx context.Context, storeID, id uuid.UUID, lang string) error
	List(ctx context.Context, storeID uuid.UUID, filter dto.ListMenuItemsFilter, isOwnerOrAdmin bool, lang string) ([]dto.MenuItemListResponse, int64, error)
	BulkToggle(ctx context.Context, storeID uuid.UUID, req *dto.BulkToggleRequest) (*dto.BulkToggleResponse, error)
	ToggleItem(ctx context.Context, storeID, id uuid.UUID, req *dto.ToggleMenuItemRequest) (*dto.BulkToggleResponse, error)
	Reorder(ctx context.Context, storeID uuid.UUID, req *dto.ReorderRequest) (*dto.ReorderResponse, error)
	Update(ctx context.Context, id, storeID uuid.UUID, req *dto.UpdateMenuItemRequest, lang string) (*dto.MenuItemResponse, error)
	ListAdmin(ctx context.Context, storeID uuid.UUID, filter dto.AdminListMenuItemsFilter, lang string) ([]dto.MenuItemListResponse, int64, error)
	HardDelete(ctx context.Context, id uuid.UUID) error
	GetStoreSectionedMenu(ctx context.Context, storeID uuid.UUID, lang string) (*dto.StoreSectionedMenuResponse, error)
}

type menuService struct {
	repo        repository.MenuRepository
	categorySvc categoryService.CategoryService
	s3Svc       *s3.S3Service
}

func NewMenuService(repo repository.MenuRepository, categorySvc categoryService.CategoryService, s3Svc *s3.S3Service) MenuService {
	return &menuService{
		repo:        repo,
		categorySvc: categorySvc,
		s3Svc:       s3Svc,
	}
}

func (s *menuService) resolveTranslation(translations []models.MenuItemTranslation, field, lang string) string {
	var fallback string
	for _, t := range translations {
		if t.Field == field && t.Lang == lang {
			return t.Value
		}
		if t.Field == field && t.Lang == "en" {
			fallback = t.Value
		}
	}
	return fallback
}

func (s *menuService) resolveGroupTranslation(translations []models.MenuItemOptionGroupTranslation, field, lang string) string {
	var fallback string
	for _, t := range translations {
		if t.Field == field && t.Lang == lang {
			return t.Value
		}
		if t.Field == field && t.Lang == "en" {
			fallback = t.Value
		}
	}
	return fallback
}

func (s *menuService) resolveValueTranslation(translations []models.MenuItemOptionValueTranslation, field, lang string) string {
	var fallback string
	for _, t := range translations {
		if t.Field == field && t.Lang == lang {
			return t.Value
		}
		if t.Field == field && t.Lang == "en" {
			fallback = t.Value
		}
	}
	return fallback
}

func (s *menuService) validateTranslationCoverage(inputs []dto.TranslationInput) error {
	hasEn, hasAr := false, false
	for _, t := range inputs {
		if t.Lang == "en" {
			hasEn = true
		} else if t.Lang == "ar" {
			hasAr = true
		}
	}
	if !hasEn || !hasAr {
		return errors.NewAppError("menu_item.translations_required", "Translations for all supported languages (en, ar) are required", 400, nil)
	}
	return nil
}

func (s *menuService) validateGroupTranslationCoverage(inputs []dto.OptionGroupTranslationInput) error {
	hasEn, hasAr := false, false
	for _, t := range inputs {
		if t.Lang == "en" {
			hasEn = true
		} else if t.Lang == "ar" {
			hasAr = true
		}
	}
	if !hasEn || !hasAr {
		return errors.NewAppError("menu_item.translations_required", "Translations for all supported languages (en, ar) are required", 400, nil)
	}
	return nil
}

func (s *menuService) validateValueTranslationCoverage(inputs []dto.OptionValueTranslationInput) error {
	hasEn, hasAr := false, false
	for _, t := range inputs {
		if t.Lang == "en" {
			hasEn = true
		} else if t.Lang == "ar" {
			hasAr = true
		}
	}
	if !hasEn || !hasAr {
		return errors.NewAppError("menu_item.translations_required", "Translations for all supported languages (en, ar) are required", 400, nil)
	}
	return nil
}

func (s *menuService) validateCategoryID(ctx context.Context, categoryID string, lang string) (*uuid.UUID, error) {
	parsed, err := uuid.Parse(categoryID)
	if err != nil {
		return nil, errors.NewAppError("menu_item.invalid_category", "Invalid category ID format", 400, err)
	}
	_, err = s.categorySvc.GetByID(ctx, parsed, lang)
	if err != nil {
		return nil, errors.NewAppError("menu_item.invalid_category", "Category not found or invalid", 400, err)
	}
	return &parsed, nil
}

func (s *menuService) validateOptionGroups(groups []dto.OptionGroupInput, isRequired bool) error {
	for _, g := range groups {
		if len(g.Values) == 0 {
			return errors.NewAppError("menu_item.empty_option_group", "Option group must have at least one value", 400, nil)
		}
		if err := s.validateGroupTranslationCoverage(g.Translations); err != nil {
			return err
		}
		for _, v := range g.Values {
			if err := s.validateValueTranslationCoverage(v.Translations); err != nil {
				return err
			}
		}
		if isRequired && g.MinSelections < 1 {
			return errors.NewAppError("menu_item.invalid_selections", "Required groups must have min >= 1", 400, nil)
		}
		if g.MaxSelections != nil && *g.MaxSelections < g.MinSelections {
			return errors.NewAppError("menu_item.invalid_selections", "max_selections cannot be less than min_selections", 400, nil)
		}
	}
	return nil
}

func (s *menuService) validateNoDuplicateGroups(variants, options []dto.OptionGroupInput) error {
	// Check for duplicate group names across variants and options
	groupNames := make(map[string]bool)

	for _, group := range variants {
		for _, t := range group.Translations {
			key := t.Lang + ":" + t.Name
			if groupNames[key] {
				return errors.NewAppError("menu_item.duplicate_option_group", "Duplicate option group found in variants and options", 400, nil)
			}
			groupNames[key] = true
		}
	}

	for _, group := range options {
		for _, t := range group.Translations {
			key := t.Lang + ":" + t.Name
			if groupNames[key] {
				return errors.NewAppError("menu_item.duplicate_option_group", "Duplicate option group found in variants and options", 400, nil)
			}
			groupNames[key] = true
		}
	}

	return nil
}

func (s *menuService) buildGroupModels(itemID uuid.UUID, inputs []dto.OptionGroupInput, isRequired bool) []models.MenuItemOptionGroup {
	groups := make([]models.MenuItemOptionGroup, len(inputs))
	for i, in := range inputs {
		groupID := uuid.New()
		if in.ID != nil {
			parsed, err := uuid.Parse(*in.ID)
			if err == nil {
				groupID = parsed
			}
		}

		g := models.MenuItemOptionGroup{
			MenuItemID:    itemID,
			IsRequired:    isRequired,
			MinSelections: in.MinSelections,
			MaxSelections: in.MaxSelections,
			SortOrder:     in.SortOrder,
		}
		g.ID = groupID

		g.Translations = make([]models.MenuItemOptionGroupTranslation, len(in.Translations))
		for j, tr := range in.Translations {
			transID := uuid.New()
			g.Translations[j] = models.MenuItemOptionGroupTranslation{
				OptionGroupID: groupID,
				Field:         "name",
				Lang:          tr.Lang,
				Value:         tr.Name,
			}
			g.Translations[j].ID = transID
		}

		g.Values = make([]models.MenuItemOptionValue, len(in.Values))
		for j, v := range in.Values {
			valID := uuid.New()
			if v.ID != nil {
				parsed, err := uuid.Parse(*v.ID)
				if err == nil {
					valID = parsed
				}
			}

			val := models.MenuItemOptionValue{
				OptionGroupID:   groupID,
				PriceAdjustment: v.PriceAdjustment,
				IsAvailable:     v.IsAvailable,
				SortOrder:       v.SortOrder,
			}
			val.ID = valID

			val.Translations = make([]models.MenuItemOptionValueTranslation, len(v.Translations))
			for k, tr := range v.Translations {
				transID := uuid.New()
				val.Translations[k] = models.MenuItemOptionValueTranslation{
					OptionValueID: valID,
					Field:         "name",
					Lang:          tr.Lang,
					Value:         tr.Name,
				}
				val.Translations[k].ID = transID
			}
			g.Values[j] = val
		}

		groups[i] = g
	}
	return groups
}

func (s *menuService) Create(ctx context.Context, storeID uuid.UUID, req *dto.CreateMenuItemRequest, lang string) (*dto.MenuItemResponse, error) {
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

	// Validate no duplicate option groups between variants and options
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

	return s.buildMenuItemResponse(freshItem, lang), nil
}

func (s *menuService) buildMenuItemResponse(item *models.MenuItem, lang string) *dto.MenuItemResponse {
	resp := &dto.MenuItemResponse{
		ID:      item.ID.String(),
		StoreID: item.StoreID.String(),
		Name:    s.resolveTranslation(item.Translations, "name", lang),
		Price: dto.PriceResponse{
			Base:      item.BasePrice,
			CompareAt: item.CompareAtPrice,
		},
		IsAvailable: item.IsAvailable,
		IsActive:    item.IsActive,
		SortOrder:   item.SortOrder,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
		Images:      []dto.ImageResponse{},
		Variants:    []dto.OptionGroupResponse{},
		Options:     []dto.OptionGroupResponse{},
	}

	if item.CategoryID != nil {
		catID := item.CategoryID.String()
		resp.CategoryID = &catID
	}

	desc := s.resolveTranslation(item.Translations, "description", lang)
	if desc != "" {
		resp.Description = &desc
	}

	for _, img := range item.Images {
		resp.Images = append(resp.Images, dto.ImageResponse{
			ID:        img.ID.String(),
			URL:       img.URL,
			IsPrimary: img.IsPrimary,
			SortOrder: img.SortOrder,
		})
	}

	for _, group := range item.OptionGroups {
		grpResp := dto.OptionGroupResponse{
			ID:            group.ID.String(),
			Name:          s.resolveGroupTranslation(group.Translations, "name", lang),
			IsRequired:    group.IsRequired,
			MinSelections: group.MinSelections,
			MaxSelections: group.MaxSelections,
			SortOrder:     group.SortOrder,
			Values:        []dto.OptionValueResponse{},
		}

		for _, val := range group.Values {
			grpResp.Values = append(grpResp.Values, dto.OptionValueResponse{
				ID:              val.ID.String(),
				Name:            s.resolveValueTranslation(val.Translations, "name", lang),
				PriceAdjustment: val.PriceAdjustment,
				IsAvailable:     val.IsAvailable,
				SortOrder:       val.SortOrder,
			})
		}

		if group.IsRequired {
			resp.Variants = append(resp.Variants, grpResp)
		} else {
			resp.Options = append(resp.Options, grpResp)
		}
	}

	return resp
}

func (s *menuService) GetByID(ctx context.Context, id, storeID uuid.UUID, lang string) (*dto.MenuItemResponse, error) {
	item, err := s.repo.GetByID(ctx, id, storeID)
	if err != nil {
		return nil, errors.NewAppError("menu_item.not_found", "Menu item not found", 404, err)
	}
	return s.buildMenuItemResponse(item, lang), nil
}

func (s *menuService) Delete(ctx context.Context, storeID, id uuid.UUID, lang string) error {
	err := s.repo.Delete(ctx, id, storeID)
	if err != nil {
		return errors.NewAppError("menu_item.not_found", "Menu item not found", 404, err)
	}
	return nil
}

func (s *menuService) List(ctx context.Context, storeID uuid.UUID, filter dto.ListMenuItemsFilter, isOwnerOrAdmin bool, lang string) ([]dto.MenuItemListResponse, int64, error) {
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
		resp := dto.MenuItemListResponse{
			ID:      item.ID.String(),
			StoreID: item.StoreID.String(),
			Name:    s.resolveTranslation(item.Translations, "name", lang),
			Price: dto.PriceResponse{
				Base:      item.BasePrice,
				CompareAt: item.CompareAtPrice,
			},
			IsAvailable: item.IsAvailable,
			IsActive:    item.IsActive,
			SortOrder:   item.SortOrder,
			CreatedAt:   item.CreatedAt,
			UpdatedAt:   item.UpdatedAt,
		}

		if item.CategoryID != nil {
			catID := item.CategoryID.String()
			resp.CategoryID = &catID
		}

		desc := s.resolveTranslation(item.Translations, "description", lang)
		if desc != "" {
			resp.Description = &desc
		}

		for _, img := range item.Images {
			if img.IsPrimary {
				resp.PrimaryImage = &dto.ImageResponse{
					ID:        img.ID.String(),
					URL:       img.URL,
					IsPrimary: true,
					SortOrder: img.SortOrder,
				}
				break
			}
		}

		responses[i] = resp
	}

	return responses, total, nil
}

func (s *menuService) BulkToggle(ctx context.Context, storeID uuid.UUID, req *dto.BulkToggleRequest) (*dto.BulkToggleResponse, error) {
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

func (s *menuService) Update(ctx context.Context, id, storeID uuid.UUID, req *dto.UpdateMenuItemRequest, lang string) (*dto.MenuItemResponse, error) {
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

	return s.buildMenuItemResponse(freshItem, lang), nil
}

func (s *menuService) ListAdmin(ctx context.Context, storeID uuid.UUID, filter dto.AdminListMenuItemsFilter, lang string) ([]dto.MenuItemListResponse, int64, error) {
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
		resp := dto.MenuItemListResponse{
			ID:      item.ID.String(),
			StoreID: item.StoreID.String(),
			Name:    s.resolveTranslation(item.Translations, "name", lang),
			Price: dto.PriceResponse{
				Base:      item.BasePrice,
				CompareAt: item.CompareAtPrice,
			},
			IsAvailable: item.IsAvailable,
			IsActive:    item.IsActive,
			SortOrder:   item.SortOrder,
			CreatedAt:   item.CreatedAt,
			UpdatedAt:   item.UpdatedAt,
		}

		if item.CategoryID != nil {
			catID := item.CategoryID.String()
			resp.CategoryID = &catID
		}

		desc := s.resolveTranslation(item.Translations, "description", lang)
		if desc != "" {
			resp.Description = &desc
		}

		for _, img := range item.Images {
			if img.IsPrimary {
				resp.PrimaryImage = &dto.ImageResponse{
					ID:        img.ID.String(),
					URL:       img.URL,
					IsPrimary: true,
					SortOrder: img.SortOrder,
				}
				break
			}
		}

		responses[i] = resp
	}

	return responses, total, nil
}

func (s *menuService) GetByIDForEdit(ctx context.Context, id, storeID uuid.UUID) (*dto.MenuItemEditResponse, error) {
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

	// Collect all translations grouped by lang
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

func (s *menuService) ToggleItem(ctx context.Context, storeID, id uuid.UUID, req *dto.ToggleMenuItemRequest) (*dto.BulkToggleResponse, error) {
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

func (s *menuService) Reorder(ctx context.Context, storeID uuid.UUID, req *dto.ReorderRequest) (*dto.ReorderResponse, error) {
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

func (s *menuService) HardDelete(ctx context.Context, id uuid.UUID) error {
	err := s.repo.HardDelete(ctx, id)
	if err != nil {
		return errors.NewAppError("error.internal", "Failed to hard delete menu item", 500, err)
	}
	return nil
}

func (s *menuService) GetStoreSectionedMenu(ctx context.Context, storeID uuid.UUID, lang string) (*dto.StoreSectionedMenuResponse, error) {
	trueVal := true
	repoFilter := repository.ListFilter{
		StoreID:     storeID,
		IsAvailable: &trueVal,
		IsActive:    &trueVal,
		Page:        1,
		Limit:       1000,
	}

	items, _, err := s.repo.List(ctx, repoFilter)
	if err != nil {
		return nil, errors.NewAppError("error.internal", "Failed to fetch store menu", 500, err)
	}

	// Resolve category names (cache to avoid N+1 queries)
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

	// Group items into sections preserving category order
	type sectionKey struct {
		id   string
		name string
	}
	sectionMap := make(map[string]*dto.MenuSection)
	var sectionOrder []sectionKey
	var uncategorized *dto.MenuSection

	for _, item := range items {
		resp := s.buildMenuItemListResponse(&item, lang)

		if item.CategoryID == nil {
			if uncategorized == nil {
				uncategorized = &dto.MenuSection{
					CategoryID:   nil,
					CategoryName: "Other",
					Items:        []dto.MenuItemListResponse{},
				}
			}
			uncategorized.Items = append(uncategorized.Items, resp)
			continue
		}

		catIDStr := item.CategoryID.String()
		if _, ok := sectionMap[catIDStr]; !ok {
			catName := categoryNames[*item.CategoryID]
			sectionMap[catIDStr] = &dto.MenuSection{
				CategoryID:   &catIDStr,
				CategoryName: catName,
				Items:        []dto.MenuItemListResponse{},
			}
			sectionOrder = append(sectionOrder, sectionKey{id: catIDStr, name: catName})
		}
		sectionMap[catIDStr].Items = append(sectionMap[catIDStr].Items, resp)
	}

	// Assemble sections in order; uncategorized last
	sections := make([]dto.MenuSection, 0, len(sectionOrder)+1)
	for _, key := range sectionOrder {
		sections = append(sections, *sectionMap[key.id])
	}
	if uncategorized != nil {
		sections = append(sections, *uncategorized)
	}

	return &dto.StoreSectionedMenuResponse{Sections: sections}, nil
}

func (s *menuService) buildMenuItemListResponse(item *models.MenuItem, lang string) dto.MenuItemListResponse {
	resp := dto.MenuItemListResponse{
		ID:      item.ID.String(),
		StoreID: item.StoreID.String(),
		Name:    s.resolveTranslation(item.Translations, "name", lang),
		Price: dto.PriceResponse{
			Base:      item.BasePrice,
			CompareAt: item.CompareAtPrice,
		},
		IsAvailable: item.IsAvailable,
		IsActive:    item.IsActive,
		SortOrder:   item.SortOrder,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}

	if item.CategoryID != nil {
		catID := item.CategoryID.String()
		resp.CategoryID = &catID
	}

	desc := s.resolveTranslation(item.Translations, "description", lang)
	if desc != "" {
		resp.Description = &desc
	}

	for _, img := range item.Images {
		if img.IsPrimary {
			resp.PrimaryImage = &dto.ImageResponse{
				ID:        img.ID.String(),
				URL:       img.URL,
				IsPrimary: true,
				SortOrder: img.SortOrder,
			}
			break
		}
	}

	return resp
}
