package services

import (
	"encoding/json"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	catService "github.com/robaa12/goorder-backend/internal/modules/categories/service"
	cityModels "github.com/robaa12/goorder-backend/internal/modules/cities/models"
	cityRepo "github.com/robaa12/goorder-backend/internal/modules/cities/repository"
	"github.com/robaa12/goorder-backend/internal/modules/store/dto"
	"github.com/robaa12/goorder-backend/internal/modules/store/models"
	"github.com/robaa12/goorder-backend/internal/modules/store/repository"
)

var supportedLanguages = []string{"en", "ar"}

type storeServiceBase struct {
	storeRepo   repository.StoreRepository
	categorySvc catService.CategoryService
	cityRepo    cityRepo.CityRepository
	validator   *StoreValidator
	distCalc    *DistanceCalculator
	userService UserService
	imageSvc    *ImageService
}

func NewAdminStoreService(
	storeRepo repository.StoreRepository,
	categorySvc catService.CategoryService,
	cityRepo cityRepo.CityRepository,
	userService UserService,
	imageSvc *ImageService,
) AdminStoreService {
	return &storeServiceBase{
		storeRepo:   storeRepo,
		categorySvc: categorySvc,
		cityRepo:    cityRepo,
		validator:   NewStoreValidator(),
		distCalc:    NewDistanceCalculator(),
		userService: userService,
		imageSvc:    imageSvc,
	}
}

func NewOwnerStoreService(
	storeRepo repository.StoreRepository,
	categorySvc catService.CategoryService,
	cityRepo cityRepo.CityRepository,
	userService UserService,
	imageSvc *ImageService,
) OwnerStoreService {
	return &storeServiceBase{
		storeRepo:   storeRepo,
		categorySvc: categorySvc,
		cityRepo:    cityRepo,
		validator:   NewStoreValidator(),
		distCalc:    NewDistanceCalculator(),
		userService: userService,
		imageSvc:    imageSvc,
	}
}

func NewPublicStoreService(
	storeRepo repository.StoreRepository,
	categorySvc catService.CategoryService,
	cityRepo cityRepo.CityRepository,
	userService UserService,
	imageSvc *ImageService,
) PublicStoreService {
	return &storeServiceBase{
		storeRepo:   storeRepo,
		categorySvc: categorySvc,
		cityRepo:    cityRepo,
		validator:   NewStoreValidator(),
		distCalc:    NewDistanceCalculator(),
		userService: userService,
		imageSvc:    imageSvc,
	}
}

func (s *storeServiceBase) validateTranslationCoverage(inputs []dto.TranslationInput) error {
	covered := map[string]bool{}
	for _, t := range inputs {
		covered[t.Lang] = true
	}
	for _, lang := range supportedLanguages {
		if !covered[lang] {
			return errors.BadRequest("Translations for all supported languages (en, ar) are required", nil)
		}
	}
	return nil
}

func inputToRows(storeID uuid.UUID, inputs []dto.TranslationInput) []models.StoreTranslation {
	var rows []models.StoreTranslation
	for _, t := range inputs {
		rows = append(rows, models.StoreTranslation{
			StoreID: storeID,
			Field:   "name",
			Lang:    t.Lang,
			Value:   t.Name,
		})
		rows = append(rows, models.StoreTranslation{
			StoreID: storeID,
			Field:   "description",
			Lang:    t.Lang,
			Value:   t.Description,
		})
	}
	return rows
}

func (s *storeServiceBase) toStoreResponse(store *models.Store, lang string, distance *float64) *dto.StoreResponse {
	name := s.getTranslation(store.Translations, "name", lang)
	description := s.getTranslation(store.Translations, "description", lang)

	categoryName := ""
	if store.Category != nil {
		for _, t := range store.Category.Translations {
			if t.Field == "name" && t.Lang == lang {
				categoryName = t.Value
				break
			}
		}
		if categoryName == "" {
			for _, t := range store.Category.Translations {
				if t.Field == "name" && t.Lang == "en" {
					categoryName = t.Value
					break
				}
			}
		}
	}

	cityName := ""
	if store.City != nil && len(store.City.Translations) > 0 {
		cityName = s.getCityTranslation(store.City.Translations, "name", lang)
	}

	var operatingHours map[string]interface{}
	if len(store.OperatingHours) > 0 {
		_ = json.Unmarshal(store.OperatingHours, &operatingHours)
	}

	return &dto.StoreResponse{
		ID:           store.ID,
		OwnerID:      store.OwnerID,
		CategoryID:   store.CategoryID,
		CategoryName: categoryName,
		Status:       string(store.Status),
		StoreUIType:  string(store.StoreUIType),
		IsOpen:       store.IsOpen,
		Name:         name,
		Description:  description,
		Phone:        store.Phone,
		Email:        store.Email,
		CityID:       store.CityID,
		CityName:     cityName,
		Address:      store.Address,
		State:        store.State,
		Country:      store.Country,
		PostalCode:   store.PostalCode,
		Latitude:     store.Latitude,
		Longitude:    store.Longitude,
		Distance:     distance,
		HasDelivery:  store.HasDelivery,
		DeliveryInfo: dto.DeliveryInfoResponse{
			Fee:                          store.DeliveryFee,
			MinimumOrder:                 store.MinimumOrder,
			EstimatedDeliveryTimeMinutes: store.EstimatedDeliveryTime,
		},
		Branding: dto.BrandingResponse{
			LogoURL:  store.LogoURL,
			CoverURL: store.CoverURL,
		},
		Stats: dto.StatsResponse{
			Rating:       store.Rating,
			TotalReviews: store.TotalReviews,
			TotalOrders:  store.TotalOrders,
			IsFeatured:   store.IsFeatured,
		},
		OperatingHours: operatingHours,
		CreatedAt:      store.CreatedAt,
		UpdatedAt:      store.UpdatedAt,
	}
}

func (s *storeServiceBase) toAdminStoreResponse(store *models.Store, lang string, distance *float64) *dto.StoreResponse {
	resp := s.toStoreResponse(store, lang, distance)
	resp.Translations = s.getAllTranslations(store.Translations)
	if store.Owner != nil {
		resp.Owner = &dto.OwnerResponse{
			ID:        store.Owner.ID,
			FirstName: store.Owner.FirstName,
			LastName:  store.Owner.LastName,
			Email:     store.Owner.Email,
			Phone:     store.Owner.Phone,
		}
	}
	return resp
}

func (s *storeServiceBase) getAllTranslations(rows []models.StoreTranslation) []dto.StoreLangTranslation {
	byLang := make(map[string]*dto.StoreLangTranslation)
	for _, t := range rows {
		if _, ok := byLang[t.Lang]; !ok {
			byLang[t.Lang] = &dto.StoreLangTranslation{Lang: t.Lang}
		}
		switch t.Field {
		case "name":
			byLang[t.Lang].Name = t.Value
		case "description":
			byLang[t.Lang].Description = t.Value
		}
	}
	result := make([]dto.StoreLangTranslation, 0, len(byLang))
	for _, tr := range byLang {
		result = append(result, *tr)
	}
	return result
}

func (s *storeServiceBase) getTranslation(translations []models.StoreTranslation, field, lang string) string {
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

func (s *storeServiceBase) getCityTranslation(translations []cityModels.CityTranslation, field, lang string) string {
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

func statusPtr(status models.StoreStatus) *models.StoreStatus {
	return &status
}
