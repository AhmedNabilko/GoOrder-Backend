package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	categoryService "github.com/robaa12/goorder-backend/internal/modules/categories/service"
	"github.com/robaa12/goorder-backend/internal/modules/menu/dto"
	"github.com/robaa12/goorder-backend/internal/modules/menu/models"
	"github.com/robaa12/goorder-backend/internal/modules/menu/repository"
	offersService "github.com/robaa12/goorder-backend/internal/modules/offers/service"
	"github.com/robaa12/goorder-backend/internal/pkg/storage"
)

type menuServiceBase struct {
	repo        repository.MenuRepository
	categorySvc categoryService.CategoryService
	storage     storage.StorageBackend
}

func NewMenuServiceBase(repo repository.MenuRepository, categorySvc categoryService.CategoryService, storageBackend storage.StorageBackend) *menuServiceBase {
	return &menuServiceBase{
		repo:        repo,
		categorySvc: categorySvc,
		storage:     storageBackend,
	}
}

func (s *menuServiceBase) resolveTranslation(translations []models.MenuItemTranslation, field, lang string) string {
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

func (s *menuServiceBase) resolveGroupTranslation(translations []models.MenuItemOptionGroupTranslation, field, lang string) string {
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

func (s *menuServiceBase) resolveValueTranslation(translations []models.MenuItemOptionValueTranslation, field, lang string) string {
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

func (s *menuServiceBase) validateTranslationCoverage(inputs []dto.TranslationInput) error {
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

func (s *menuServiceBase) validateGroupTranslationCoverage(inputs []dto.OptionGroupTranslationInput) error {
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

func (s *menuServiceBase) validateValueTranslationCoverage(inputs []dto.OptionValueTranslationInput) error {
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

func (s *menuServiceBase) validateCategoryID(ctx context.Context, categoryID string, lang string) (*uuid.UUID, error) {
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

func (s *menuServiceBase) validateOptionGroups(groups []dto.OptionGroupInput, isRequired bool) error {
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

func (s *menuServiceBase) validateNoDuplicateGroups(variants, options []dto.OptionGroupInput) error {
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

func (s *menuServiceBase) buildGroupModels(itemID uuid.UUID, inputs []dto.OptionGroupInput, isRequired bool) []models.MenuItemOptionGroup {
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

func (s *menuServiceBase) buildMenuItemResponse(item *models.MenuItem, lang string, discount *offersService.MenuItemDiscountPrice) *dto.MenuItemResponse {
	priceBefore := item.BasePrice
	priceAfter := item.BasePrice
	var discountOfferID *string
	if discount != nil {
		priceBefore = discount.PriceBefore
		priceAfter = discount.PriceAfter
		if discount.OfferID != uuid.Nil {
			offerID := discount.OfferID.String()
			discountOfferID = &offerID
		}
	}

	resp := &dto.MenuItemResponse{
		ID:      item.ID.String(),
		StoreID: item.StoreID.String(),
		Name:    s.resolveTranslation(item.Translations, "name", lang),
		Price: dto.PriceResponse{
			Base:      item.BasePrice,
			CompareAt: &priceAfter,
		},
		PriceBefore:     priceBefore,
		PriceAfter:      priceAfter,
		DiscountOfferID: discountOfferID,
		IsAvailable:     item.IsAvailable,
		IsActive:        item.IsActive,
		SortOrder:       item.SortOrder,
		CreatedAt:       item.CreatedAt,
		UpdatedAt:       item.UpdatedAt,
		Images:          []dto.ImageResponse{},
		Variants:        []dto.OptionGroupResponse{},
		Options:         []dto.OptionGroupResponse{},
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

func (s *menuServiceBase) buildMenuItemListResponse(item *models.MenuItem, lang string, discount *offersService.MenuItemDiscountPrice) dto.MenuItemListResponse {
	priceBefore := item.BasePrice
	priceAfter := item.BasePrice
	var discountOfferID *string
	if discount != nil {
		priceBefore = discount.PriceBefore
		priceAfter = discount.PriceAfter
		if discount.OfferID != uuid.Nil {
			offerID := discount.OfferID.String()
			discountOfferID = &offerID
		}
	}

	resp := dto.MenuItemListResponse{
		ID:      item.ID.String(),
		StoreID: item.StoreID.String(),
		Name:    s.resolveTranslation(item.Translations, "name", lang),
		Price: dto.PriceResponse{
			Base:      item.BasePrice,
			CompareAt: &priceAfter,
		},
		PriceBefore:     priceBefore,
		PriceAfter:      priceAfter,
		DiscountOfferID: discountOfferID,
		IsAvailable:     item.IsAvailable,
		IsActive:        item.IsActive,
		SortOrder:       item.SortOrder,
		CreatedAt:       item.CreatedAt,
		UpdatedAt:       item.UpdatedAt,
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
