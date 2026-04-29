package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	categorymodels "github.com/robaa12/goorder-backend/internal/modules/categories/models"
	catservice "github.com/robaa12/goorder-backend/internal/modules/categories/service"
	citymodels "github.com/robaa12/goorder-backend/internal/modules/cities/models"
	favmodels "github.com/robaa12/goorder-backend/internal/modules/favorites/models"
	favrepo "github.com/robaa12/goorder-backend/internal/modules/favorites/repository"
	malldto "github.com/robaa12/goorder-backend/internal/modules/malls/dto"
	mallmodels "github.com/robaa12/goorder-backend/internal/modules/malls/models"
	mallrepo "github.com/robaa12/goorder-backend/internal/modules/malls/repository"
	storemodels "github.com/robaa12/goorder-backend/internal/modules/store/models"
	zonerepo "github.com/robaa12/goorder-backend/internal/modules/zones/repository"
)

type MallService struct {
	repo         mallrepo.MallRepository
	favoriteRepo favrepo.FavoriteRepository
	categorySvc  catservice.CategoryService
	zoneRepo     zonerepo.ZoneRepository
}

func NewMallService(repo mallrepo.MallRepository, categorySvc catservice.CategoryService, zoneRepo zonerepo.ZoneRepository, favoriteRepo favrepo.FavoriteRepository) *MallService {
	return &MallService{repo: repo, favoriteRepo: favoriteRepo, categorySvc: categorySvc, zoneRepo: zoneRepo}
}

func (s *MallService) Create(ctx context.Context, lang string, mall *mallmodels.Mall, translations []mallmodels.MallTranslation, images []mallmodels.MallImage, socialLinks []mallmodels.MallSocialLink, categoryIDs []uuid.UUID) (*malldto.MallResponse, error) {
	validatedCategoryIDs, err := s.validateCategoryIDs(ctx, lang, categoryIDs)
	if err != nil {
		return nil, err
	}
	if err := s.validateZoneID(ctx, mall); err != nil {
		return nil, err
	}

	if err := s.repo.Create(ctx, mall, translations, images, socialLinks, validatedCategoryIDs); err != nil {
		return nil, apperrors.InternalServerError("Failed to create mall", err)
	}

	created, err := s.repo.GetByID(ctx, mall.ID)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to load created mall", err)
	}

	metrics, err := s.repo.GetMallMetrics(ctx, []uuid.UUID{mall.ID})
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to load mall metrics", err)
	}

	return toResponse(created, lang, mallMetricsFor(metrics, mall.ID), false), nil
}

func (s *MallService) Update(ctx context.Context, lang string, mall *mallmodels.Mall, translations []mallmodels.MallTranslation, images []mallmodels.MallImage, socialLinks []mallmodels.MallSocialLink, categoryIDs []uuid.UUID, replaceImages bool, replaceSocialLinks bool, upsertTranslations bool, replaceCategories bool) (*malldto.MallResponse, error) {
	validatedCategoryIDs := []uuid.UUID{}
	if replaceCategories {
		var err error
		validatedCategoryIDs, err = s.validateCategoryIDs(ctx, lang, categoryIDs)
		if err != nil {
			return nil, err
		}
	}
	if err := s.validateZoneID(ctx, mall); err != nil {
		return nil, err
	}

	if err := s.repo.Update(ctx, mall, translations, images, socialLinks, validatedCategoryIDs, replaceImages, replaceSocialLinks, upsertTranslations, replaceCategories); err != nil {
		return nil, apperrors.InternalServerError("Failed to update mall", err)
	}

	updated, err := s.repo.GetByID(ctx, mall.ID)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to load updated mall", err)
	}

	metrics, err := s.repo.GetMallMetrics(ctx, []uuid.UUID{mall.ID})
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to load mall metrics", err)
	}

	return toResponse(updated, lang, mallMetricsFor(metrics, mall.ID), false), nil
}

func (s *MallService) GetByID(ctx context.Context, id uuid.UUID, lang string, userID uuid.UUID) (*malldto.MallResponse, error) {
	mall, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apperrors.NotFound("Mall not found", err)
	}

	metrics, err := s.repo.GetMallMetrics(ctx, []uuid.UUID{id})
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to load mall metrics", err)
	}

	isFavorite := false
	if userID != uuid.Nil && s.favoriteRepo != nil {
		exists, err := s.favoriteRepo.Exists(ctx, userID, id, favmodels.FavoriteTypeMall)
		if err != nil {
			return nil, apperrors.InternalServerError("Failed to load favorite status", err)
		}
		isFavorite = exists
	}

	return toResponse(mall, lang, mallMetricsFor(metrics, id), isFavorite), nil
}

func (s *MallService) AdminGetByID(ctx context.Context, id uuid.UUID, lang string) (*malldto.AdminMallResponse, error) {
	mall, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apperrors.NotFound("Mall not found", err)
	}

	metrics, err := s.repo.GetMallMetrics(ctx, []uuid.UUID{id})
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to load mall metrics", err)
	}

	return toAdminResponse(mall, lang, mallMetricsFor(metrics, id)), nil
}

func (s *MallService) List(ctx context.Context, lang string, req *malldto.MallListRequest, userID uuid.UUID) ([]malldto.MallResponse, int64, error) {
	filter := mallrepo.MallFilter{Lang: lang, Sort: "created_at", Order: "desc"}
	if req != nil {
		filter.Query = req.Query
		filter.CategoryID = req.CategoryID
		filter.CityID = req.CityID
		filter.ZoneID = req.ZoneID
		filter.Page = req.Page
		filter.Limit = req.Limit
		if req.Sort != "" {
			filter.Sort = req.Sort
		}
		if req.Order != "" {
			filter.Order = req.Order
		}
	}

	malls, total, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, 0, apperrors.InternalServerError("Failed to list malls", err)
	}

	mallIDs := make([]uuid.UUID, 0, len(malls))
	for i := range malls {
		mallIDs = append(mallIDs, malls[i].ID)
	}

	metrics, err := s.repo.GetMallMetrics(ctx, mallIDs)
	if err != nil {
		return nil, 0, apperrors.InternalServerError("Failed to load mall metrics", err)
	}

	favoriteMap := map[uuid.UUID]bool{}
	if userID != uuid.Nil && s.favoriteRepo != nil {
		favoriteMap, err = s.favoriteRepo.GetFavoriteIDs(ctx, userID, favmodels.FavoriteTypeMall, mallIDs)
		if err != nil {
			return nil, 0, apperrors.InternalServerError("Failed to load mall favorites", err)
		}
	}

	fmt.Println("TEST: ", favoriteMap)

	out := make([]malldto.MallResponse, 0, len(malls))
	for i := range malls {
		out = append(out, *toResponse(&malls[i], lang, mallMetricsFor(metrics, malls[i].ID), favoriteMap[malls[i].ID]))
	}
	return out, total, nil
}

func (s *MallService) Overview(ctx context.Context, id uuid.UUID, lang string) (*malldto.MallOverviewResponse, error) {
	mall, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apperrors.NotFound("Mall not found", err)
	}

	stores, err := s.repo.ListStores(ctx, id)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to load mall stores", err)
	}

	mallMetrics, err := s.repo.GetMallMetrics(ctx, []uuid.UUID{id})
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to load mall metrics", err)
	}

	storeIDs := make([]uuid.UUID, 0, len(stores))
	for _, store := range stores {
		storeIDs = append(storeIDs, store.ID)
	}

	storeRatings, err := s.repo.GetStoreAverageRatings(ctx, storeIDs)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to load store ratings", err)
	}

	result := &malldto.MallOverviewResponse{
		Mall:   *toResponse(mall, lang, mallMetricsFor(mallMetrics, id), false),
		Stores: make([]malldto.MallStoreResponse, 0, len(stores)),
		Summary: malldto.MallStoresSummary{
			ByCategory: make(map[string]int),
		},
	}

	for _, store := range stores {
		name := getStoreTranslation(store.Translations, "name", lang)
		description := getStoreTranslation(store.Translations, "description", lang)
		categories := extractCategories(store.Categories, lang)

		result.Stores = append(result.Stores, malldto.MallStoreResponse{
			ID:          store.ID,
			Name:        name,
			Description: description,
			AvgRating:   storeRatings[store.ID],
			Categories:  categories,
			IsOpen:      store.IsOpen,
			IsFeatured:  store.IsFeatured,
			LogoURL:     store.LogoURL,
			CoverURL:    store.CoverURL,
		})

		result.Summary.TotalStores++
		if store.IsOpen {
			result.Summary.OpenStores++
		}
		if store.IsFeatured {
			result.Summary.FeaturedCount++
		}
		if len(store.Categories) == 0 {
			result.Summary.ByCategory["uncategorized"]++
		}
		for _, c := range store.Categories {
			key := getCategoryTranslation(c.Translations, "name", lang)
			if key == "" {
				key = "uncategorized"
			}
			result.Summary.ByCategory[key]++
		}
	}

	return result, nil
}

func (s *MallService) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return apperrors.NotFound("Mall not found", err)
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return apperrors.InternalServerError("Failed to delete mall", err)
	}

	return nil
}

func toResponse(mall *mallmodels.Mall, lang string, metrics mallrepo.MallMetrics, isFavorite bool) *malldto.MallResponse {
	name := getTranslation(mall.Translations, "name", lang)

	descValue := getTranslation(mall.Translations, "description", lang)
	if descValue == "" && mall.Description != nil {
		descValue = *mall.Description
	}

	var description *string
	if descValue != "" {
		description = &descValue
	}

	cityName := ""
	if mall.City.ID != uuid.Nil && len(mall.City.Translations) > 0 {
		cityName = getCityTranslation(mall.City.Translations, "name", lang)
	}

	res := &malldto.MallResponse{
		ID:          mall.ID,
		Name:        name,
		Description: description,
		CityID:      mall.CityID,
		ZoneID:      mall.ZoneID,
		CityName:    cityName,
		StoresCount: metrics.StoresCount,
		AvgRating:   metrics.AvgRating,
		IsFavorite:  isFavorite,
		Categories:  extractCategories(mall.Categories, lang),
		MapURL:      mall.MapURL,
		Address:     mall.Address,
		Images:      make([]malldto.MallImageResponse, 0, len(mall.Images)),
		SocialLinks: make([]malldto.SocialLinkResponse, 0, len(mall.SocialLinks)),
	}

	if len(mall.OpeningHours) > 0 {
		var opening map[string]interface{}
		_ = json.Unmarshal(mall.OpeningHours, &opening)
		res.OpeningHours = opening
	}

	for _, img := range mall.Images {
		res.Images = append(res.Images, malldto.MallImageResponse{
			ID:        img.ID,
			ImageURL:  img.ImageURL,
			IsDefault: img.IsDefault,
			SortOrder: img.SortOrder,
		})
	}

	for _, link := range mall.SocialLinks {
		res.SocialLinks = append(res.SocialLinks, malldto.SocialLinkResponse{
			ID:         link.ID,
			Type:       string(link.Type),
			Value:      link.Value,
			CustomName: link.CustomName,
		})
	}

	return res
}

func toAdminResponse(mall *mallmodels.Mall, lang string, metrics mallrepo.MallMetrics) *malldto.AdminMallResponse {
	res := &malldto.AdminMallResponse{
		ID:           mall.ID,
		CityID:       mall.CityID,
		ZoneID:       mall.ZoneID,
		StoresCount:  metrics.StoresCount,
		AvgRating:    metrics.AvgRating,
		Categories:   extractCategories(mall.Categories, lang),
		MapURL:       mall.MapURL,
		Address:      mall.Address,
		Images:       make([]malldto.MallImageResponse, 0, len(mall.Images)),
		SocialLinks:  make([]malldto.SocialLinkResponse, 0, len(mall.SocialLinks)),
		Translations: mapTranslations(mall.Translations),
		CreatedAt:    mall.CreatedAt,
		UpdatedAt:    mall.UpdatedAt,
	}

	if len(mall.OpeningHours) > 0 {
		var opening map[string]interface{}
		_ = json.Unmarshal(mall.OpeningHours, &opening)
		res.OpeningHours = opening
	}

	for _, img := range mall.Images {
		res.Images = append(res.Images, malldto.MallImageResponse{
			ID:        img.ID,
			ImageURL:  img.ImageURL,
			IsDefault: img.IsDefault,
			SortOrder: img.SortOrder,
		})
	}

	for _, link := range mall.SocialLinks {
		res.SocialLinks = append(res.SocialLinks, malldto.SocialLinkResponse{
			ID:         link.ID,
			Type:       string(link.Type),
			Value:      link.Value,
			CustomName: link.CustomName,
		})
	}

	return res
}

func mallMetricsFor(metrics map[uuid.UUID]mallrepo.MallMetrics, mallID uuid.UUID) mallrepo.MallMetrics {
	if metric, ok := metrics[mallID]; ok {
		return metric
	}
	return mallrepo.MallMetrics{}
}

func (s *MallService) validateCategoryIDs(ctx context.Context, lang string, categoryIDs []uuid.UUID) ([]uuid.UUID, error) {
	if len(categoryIDs) == 0 {
		return []uuid.UUID{}, nil
	}

	unique := make(map[uuid.UUID]struct{}, len(categoryIDs))
	filtered := make([]uuid.UUID, 0, len(categoryIDs))
	for _, id := range categoryIDs {
		if id == uuid.Nil {
			continue
		}
		if _, exists := unique[id]; exists {
			continue
		}
		if _, err := s.categorySvc.GetByID(ctx, id, lang); err != nil {
			return nil, apperrors.BadRequest("Invalid or inactive category", nil)
		}
		unique[id] = struct{}{}
		filtered = append(filtered, id)
	}
	return filtered, nil
}

func (s *MallService) validateZoneID(ctx context.Context, mall *mallmodels.Mall) error {
	if mall == nil || mall.ZoneID == nil {
		return nil
	}
	if s.zoneRepo == nil {
		return apperrors.InternalServerError("Zone repository is not configured", nil)
	}
	zone, err := s.zoneRepo.GetByID(ctx, *mall.ZoneID)
	if err != nil {
		return apperrors.BadRequest("Invalid zone", err)
	}
	if zone.CityID != mall.CityID {
		return apperrors.BadRequest("Zone must belong to the same city as the mall", nil)
	}
	return nil
}

func extractCategories(categories []categorymodels.Category, lang string) []malldto.MallAssignedCategory {
	if len(categories) == 0 {
		return []malldto.MallAssignedCategory{}
	}
	items := make([]malldto.MallAssignedCategory, 0, len(categories))
	for _, category := range categories {
		items = append(items, malldto.MallAssignedCategory{
			ID:   category.ID,
			Slug: category.Slug,
			Name: getCategoryTranslation(category.Translations, "name", lang),
		})
	}
	return items
}

func getTranslation(translations []mallmodels.MallTranslation, field, lang string) string {
	for _, t := range translations {
		if t.Field == field && t.Lang == lang {
			return t.Value
		}
	}
	for _, t := range translations {
		if t.Field == field && t.Lang == "en" {
			return t.Value
		}
	}
	return ""
}

func mapTranslations(translations []mallmodels.MallTranslation) []malldto.MallLangTranslation {
	byLang := make(map[string]*malldto.MallLangTranslation)
	ordered := make([]string, 0)

	for _, row := range translations {
		item, exists := byLang[row.Lang]
		if !exists {
			item = &malldto.MallLangTranslation{Lang: row.Lang}
			byLang[row.Lang] = item
			ordered = append(ordered, row.Lang)
		}

		switch row.Field {
		case "name":
			item.Name = row.Value
		case "description":
			item.Description = row.Value
		}
	}

	result := make([]malldto.MallLangTranslation, 0, len(ordered))
	for _, lang := range ordered {
		result = append(result, *byLang[lang])
	}

	return result
}

func getStoreTranslation(translations []storemodels.StoreTranslation, field, lang string) string {
	for _, t := range translations {
		if t.Field == field && t.Lang == lang {
			return t.Value
		}
	}
	for _, t := range translations {
		if t.Field == field && t.Lang == "en" {
			return t.Value
		}
	}
	return ""
}

func getCityTranslation(translations []citymodels.CityTranslation, field, lang string) string {
	for _, t := range translations {
		if t.Field == field && t.Lang == lang {
			return t.Value
		}
	}
	for _, t := range translations {
		if t.Field == field && t.Lang == "en" {
			return t.Value
		}
	}
	return ""
}

func getCategoryTranslation(translations []categorymodels.CategoryTranslation, field, lang string) string {
	for _, t := range translations {
		if t.Field == field && t.Lang == lang {
			return t.Value
		}
	}
	for _, t := range translations {
		if t.Field == field && t.Lang == "en" {
			return t.Value
		}
	}
	return ""
}
