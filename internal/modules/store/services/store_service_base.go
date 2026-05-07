package services

import (
	"context"
	"encoding/json"
	"errors"
	stdErrors "errors"
	"mime/multipart"
	"strings"

	"github.com/google/uuid"
	commonErrors "github.com/robaa12/goorder-backend/internal/common/errors"
	categoryModels "github.com/robaa12/goorder-backend/internal/modules/categories/models"
	catService "github.com/robaa12/goorder-backend/internal/modules/categories/service"
	cityModels "github.com/robaa12/goorder-backend/internal/modules/cities/models"
	cityRepo "github.com/robaa12/goorder-backend/internal/modules/cities/repository"
	favrepo "github.com/robaa12/goorder-backend/internal/modules/favorites/repository"
	"github.com/robaa12/goorder-backend/internal/modules/store/dto"
	"github.com/robaa12/goorder-backend/internal/modules/store/models"
	"github.com/robaa12/goorder-backend/internal/modules/store/repository"
	zoneRepo "github.com/robaa12/goorder-backend/internal/modules/zones/repository"
	"gorm.io/gorm"
)

var supportedLanguages = []string{"en", "ar"}

type storeServiceBase struct {
	storeRepo    repository.StoreRepository
	favoriteRepo favrepo.FavoriteRepository
	categorySvc  catService.CategoryService
	cityRepo     cityRepo.CityRepository
	zoneRepo     zoneRepo.ZoneRepository
	validator    *StoreValidator
	distCalc     *DistanceCalculator
	userService  UserService
	imageSvc     *ImageService
}

func NewAdminStoreService(
	storeRepo repository.StoreRepository,
	categorySvc catService.CategoryService,
	cityRepo cityRepo.CityRepository,
	zoneRepo zoneRepo.ZoneRepository,
	userService UserService,
	imageSvc *ImageService,
) AdminStoreService {
	return &storeServiceBase{
		storeRepo:   storeRepo,
		categorySvc: categorySvc,
		cityRepo:    cityRepo,
		zoneRepo:    zoneRepo,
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
	zoneRepo zoneRepo.ZoneRepository,
	userService UserService,
	imageSvc *ImageService,
) OwnerStoreService {
	return &storeServiceBase{
		storeRepo:   storeRepo,
		categorySvc: categorySvc,
		cityRepo:    cityRepo,
		zoneRepo:    zoneRepo,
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
	zoneRepo zoneRepo.ZoneRepository,
	userService UserService,
	imageSvc *ImageService,
	favoriteRepo favrepo.FavoriteRepository,
) PublicStoreService {
	return &storeServiceBase{
		storeRepo:    storeRepo,
		favoriteRepo: favoriteRepo,
		categorySvc:  categorySvc,
		cityRepo:     cityRepo,
		zoneRepo:     zoneRepo,
		validator:    NewStoreValidator(),
		distCalc:     NewDistanceCalculator(),
		userService:  userService,
		imageSvc:     imageSvc,
	}
}

func (s *storeServiceBase) GetCategories(ctx context.Context, lang string) ([]dto.StoreCategoryResponse, error) {
	params := catService.ListParams{
		Page:         1,
		Limit:        100,
		PublishedAll: false,
	}
	categories, _, err := s.categorySvc.List(ctx, params, lang)
	if err != nil {
		return nil, err
	}

	result := make([]dto.StoreCategoryResponse, 0, len(categories))
	for _, cat := range categories {
		result = append(result, dto.StoreCategoryResponse{
			ID:        uuid.MustParse(cat.ID),
			Slug:      cat.Slug,
			Name:      cat.Name,
			IconURL:   cat.ImageURL,
			SortOrder: cat.SortOrder,
			IsActive:  cat.IsPublished,
		})
	}
	return result, nil
}

func (s *storeServiceBase) validateTranslationCoverage(inputs []dto.TranslationInput) error {
	covered := map[string]bool{}
	for _, t := range inputs {
		covered[t.Lang] = true
	}
	for _, lang := range supportedLanguages {
		if !covered[lang] {
			return commonErrors.BadRequest("Translations for all supported languages (en, ar) are required", nil)
		}
	}
	return nil
}

func (s *storeServiceBase) validateCategoryIDs(ctx context.Context, categoryIDs []uuid.UUID, lang string) ([]uuid.UUID, error) {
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
			return nil, commonErrors.BadRequest("Invalid or inactive category", nil)
		}
		unique[id] = struct{}{}
		filtered = append(filtered, id)
	}

	return filtered, nil
}

func (s *storeServiceBase) AddStoreGalleryImage(ctx context.Context, storeID uuid.UUID, file *multipart.FileHeader, ownerID uuid.UUID, lang string) (*dto.GalleryImageResponse, error) {
	store, err := s.storeRepo.GetByOwnerID(ctx, ownerID)
	if err != nil {
		if stdErrors.Is(err, gorm.ErrRecordNotFound) {
			return nil, commonErrors.NotFound("Store not found", err)
		}
		return nil, commonErrors.InternalServerError("Failed to fetch store", err)
	}
	if store.ID != storeID {
		return nil, commonErrors.Forbidden("You do not own this store", nil)
	}

	count, err := s.storeRepo.CountGalleryImages(ctx, storeID)
	if err != nil {
		return nil, commonErrors.InternalServerError("Failed to count gallery images", err)
	}
	if count >= 20 {
		return nil, commonErrors.BadRequest("Store gallery can contain at most 20 images", nil)
	}

	imageURL, err := s.imageSvc.UploadStoreImage(ctx, file)
	if err != nil {
		return nil, err
	}

	image := &models.StoreGalleryImage{
		StoreID:   storeID,
		URL:       imageURL,
		SortOrder: int(count),
	}
	if err := s.storeRepo.CreateGalleryImage(ctx, image); err != nil {
		_ = s.imageSvc.DeleteStoreImage(ctx, imageURL)
		return nil, commonErrors.InternalServerError("Failed to save gallery image", err)
	}

	return &dto.GalleryImageResponse{ID: image.ID, URL: image.URL, SortOrder: image.SortOrder}, nil
}

func (s *storeServiceBase) AdminAddStoreGalleryImage(ctx context.Context, storeID uuid.UUID, file *multipart.FileHeader, lang string) (*dto.GalleryImageResponse, error) {
	if _, err := s.storeRepo.GetByID(ctx, storeID); err != nil {
		if stdErrors.Is(err, gorm.ErrRecordNotFound) {
			return nil, commonErrors.NotFound("Store not found", err)
		}
		return nil, commonErrors.InternalServerError("Failed to fetch store", err)
	}

	count, err := s.storeRepo.CountGalleryImages(ctx, storeID)
	if err != nil {
		return nil, commonErrors.InternalServerError("Failed to count gallery images", err)
	}
	if count >= 20 {
		return nil, commonErrors.BadRequest("Store gallery can contain at most 20 images", nil)
	}

	imageURL, err := s.imageSvc.UploadStoreImage(ctx, file)
	if err != nil {
		return nil, err
	}

	image := &models.StoreGalleryImage{
		StoreID:   storeID,
		URL:       imageURL,
		SortOrder: int(count),
	}
	if err := s.storeRepo.CreateGalleryImage(ctx, image); err != nil {
		_ = s.imageSvc.DeleteStoreImage(ctx, imageURL)
		return nil, commonErrors.InternalServerError("Failed to save gallery image", err)
	}

	return &dto.GalleryImageResponse{ID: image.ID, URL: image.URL, SortOrder: image.SortOrder}, nil
}

func (s *storeServiceBase) DeleteStoreGalleryImage(ctx context.Context, storeID uuid.UUID, imageID uuid.UUID, ownerID uuid.UUID, lang string) error {
	store, err := s.storeRepo.GetByOwnerID(ctx, ownerID)
	if err != nil {
		if stdErrors.Is(err, gorm.ErrRecordNotFound) {
			return commonErrors.NotFound("Store not found", err)
		}
		return commonErrors.InternalServerError("Failed to fetch store", err)
	}
	if store.ID != storeID {
		return commonErrors.Forbidden("You do not own this store", nil)
	}

	var image models.StoreGalleryImage
	err = s.storeRepo.GetDB().WithContext(ctx).
		Where("id = ? AND store_id = ?", imageID, storeID).
		First(&image).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return commonErrors.NotFound("Gallery image not found", err)
		}
		return commonErrors.InternalServerError("Failed to fetch gallery image", err)
	}

	if err := s.storeRepo.DeleteGalleryImage(ctx, imageID, storeID); err != nil {
		return commonErrors.InternalServerError("Failed to delete gallery image", err)
	}

	if image.URL != "" {
		go func() {
			_ = s.imageSvc.DeleteStoreImage(context.Background(), image.URL)
		}()
	}

	return nil
}

func (s *storeServiceBase) AdminDeleteStoreGalleryImage(ctx context.Context, storeID uuid.UUID, imageID uuid.UUID, lang string) error {
	if _, err := s.storeRepo.GetByID(ctx, storeID); err != nil {
		if stdErrors.Is(err, gorm.ErrRecordNotFound) {
			return commonErrors.NotFound("Store not found", err)
		}
		return commonErrors.InternalServerError("Failed to fetch store", err)
	}

	var image models.StoreGalleryImage
	err := s.storeRepo.GetDB().WithContext(ctx).
		Where("id = ? AND store_id = ?", imageID, storeID).
		First(&image).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return commonErrors.NotFound("Gallery image not found", err)
		}
		return commonErrors.InternalServerError("Failed to fetch gallery image", err)
	}

	if err := s.storeRepo.DeleteGalleryImage(ctx, imageID, storeID); err != nil {
		return commonErrors.InternalServerError("Failed to delete gallery image", err)
	}

	if image.URL != "" {
		go func() {
			_ = s.imageSvc.DeleteStoreImage(context.Background(), image.URL)
		}()
	}

	return nil
}

func (s *storeServiceBase) UpdateGalleryImageSortOrder(ctx context.Context, storeID uuid.UUID, imageID uuid.UUID, sortOrder int, ownerID uuid.UUID, lang string) error {
	store, err := s.storeRepo.GetByOwnerID(ctx, ownerID)
	if err != nil {
		if stdErrors.Is(err, gorm.ErrRecordNotFound) {
			return commonErrors.NotFound("Store not found", err)
		}
		return commonErrors.InternalServerError("Failed to fetch store", err)
	}
	if store.ID != storeID {
		return commonErrors.Forbidden("You do not own this store", nil)
	}

	// Check if the image exists and belongs to the store
	var image models.StoreGalleryImage
	err = s.storeRepo.GetDB().WithContext(ctx).
		Where("id = ? AND store_id = ?", imageID, storeID).
		First(&image).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return commonErrors.NotFound("Gallery image not found", err)
		}
		return commonErrors.InternalServerError("Failed to fetch gallery image", err)
	}

	// If the sort order is the same, no need to update
	if image.SortOrder == sortOrder {
		return nil
	}

	// Check if there's another image with the target sort order
	var conflictingImage models.StoreGalleryImage
	err = s.storeRepo.GetDB().WithContext(ctx).
		Where("store_id = ? AND sort_order = ? AND id != ?", storeID, sortOrder, imageID).
		First(&conflictingImage).Error

	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return commonErrors.InternalServerError("Failed to check for conflicting sort order", err)
	}

	// If there's a conflicting image, swap their sort orders
	if err == nil {
		// Swap: set conflicting image to current image's sort order
		if err := s.storeRepo.UpdateGalleryImageSortOrder(ctx, conflictingImage.ID, storeID, image.SortOrder); err != nil {
			return commonErrors.InternalServerError("Failed to update conflicting image sort order", err)
		}
	}

	// Update the target image's sort order
	if err := s.storeRepo.UpdateGalleryImageSortOrder(ctx, imageID, storeID, sortOrder); err != nil {
		return commonErrors.InternalServerError("Failed to update gallery image sort order", err)
	}

	return nil
}

func (s *storeServiceBase) CreateSocialLink(ctx context.Context, storeID uuid.UUID, linkType models.SocialLinkType, value string, customName *string, ownerID uuid.UUID, lang string) (*dto.SocialLinkResponse, error) {
	store, err := s.storeRepo.GetByOwnerID(ctx, ownerID)
	if err != nil {
		if stdErrors.Is(err, gorm.ErrRecordNotFound) {
			return nil, commonErrors.NotFound("Store not found", err)
		}
		return nil, commonErrors.InternalServerError("Failed to fetch store", err)
	}
	if store.ID != storeID {
		return nil, commonErrors.Forbidden("You do not own this store", nil)
	}

	// Validate link type
	switch linkType {
	case models.SocialLinkTypeFacebook, models.SocialLinkTypeInstagram, models.SocialLinkTypeTikTok, models.SocialLinkTypePhone, models.SocialLinkTypeCustom:
		// Valid type
	default:
		return nil, commonErrors.BadRequest("Invalid social link type", nil)
	}

	// Validate custom_name based on type
	if linkType == models.SocialLinkTypeCustom {
		if customName == nil || strings.TrimSpace(*customName) == "" {
			return nil, commonErrors.BadRequest("Custom name is required for custom social link type", nil)
		}
		if len(*customName) > 100 {
			return nil, commonErrors.BadRequest("Custom name cannot exceed 100 characters", nil)
		}
	} else {
		if customName != nil && strings.TrimSpace(*customName) != "" {
			return nil, commonErrors.BadRequest("Custom name can only be set for custom social link type", nil)
		}
		customName = nil // Ensure it's nil for non-custom types
	}

	// Validate value is not empty
	if strings.TrimSpace(value) == "" {
		return nil, commonErrors.BadRequest("Social link value cannot be empty", nil)
	}

	link := &models.StoreSocialLink{
		StoreID:    storeID,
		Type:       linkType,
		Value:      strings.TrimSpace(value),
		CustomName: customName,
	}

	if err := s.storeRepo.CreateSocialLink(ctx, link); err != nil {
		return nil, commonErrors.InternalServerError("Failed to create social link", err)
	}

	return &dto.SocialLinkResponse{
		ID:         link.ID,
		Type:       string(link.Type),
		Value:      link.Value,
		CustomName: link.CustomName,
	}, nil
}

func (s *storeServiceBase) UpdateSocialLink(ctx context.Context, storeID uuid.UUID, linkID uuid.UUID, linkType models.SocialLinkType, value string, customName *string, ownerID uuid.UUID, lang string) error {
	store, err := s.storeRepo.GetByOwnerID(ctx, ownerID)
	if err != nil {
		if stdErrors.Is(err, gorm.ErrRecordNotFound) {
			return commonErrors.NotFound("Store not found", err)
		}
		return commonErrors.InternalServerError("Failed to fetch store", err)
	}
	if store.ID != storeID {
		return commonErrors.Forbidden("You do not own this store", nil)
	}

	// Validate link type
	switch linkType {
	case models.SocialLinkTypeFacebook, models.SocialLinkTypeInstagram, models.SocialLinkTypeTikTok, models.SocialLinkTypePhone, models.SocialLinkTypeCustom:
		// Valid type
	default:
		return commonErrors.BadRequest("Invalid social link type", nil)
	}

	// Validate custom_name based on type
	if linkType == models.SocialLinkTypeCustom {
		if customName == nil || strings.TrimSpace(*customName) == "" {
			return commonErrors.BadRequest("Custom name is required for custom social link type", nil)
		}
		if len(*customName) > 100 {
			return commonErrors.BadRequest("Custom name cannot exceed 100 characters", nil)
		}
	} else {
		if customName != nil && strings.TrimSpace(*customName) != "" {
			return commonErrors.BadRequest("Custom name can only be set for custom social link type", nil)
		}
		customName = nil // Ensure it's nil for non-custom types
	}

	if err := s.storeRepo.UpdateSocialLink(ctx, linkID, storeID, linkType, strings.TrimSpace(value), customName); err != nil {
		return commonErrors.InternalServerError("Failed to update social link", err)
	}

	return nil
}

func (s *storeServiceBase) DeleteSocialLink(ctx context.Context, storeID uuid.UUID, linkID uuid.UUID, ownerID uuid.UUID, lang string) error {
	store, err := s.storeRepo.GetByOwnerID(ctx, ownerID)
	if err != nil {
		if stdErrors.Is(err, gorm.ErrRecordNotFound) {
			return commonErrors.NotFound("Store not found", err)
		}
		return commonErrors.InternalServerError("Failed to fetch store", err)
	}
	if store.ID != storeID {
		return commonErrors.Forbidden("You do not own this store", nil)
	}

	if err := s.storeRepo.DeleteSocialLink(ctx, linkID, storeID); err != nil {
		return commonErrors.InternalServerError("Failed to delete social link", err)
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

	cityName := ""
	if store.City != nil && len(store.City.Translations) > 0 {
		cityName = s.getCityTranslation(store.City.Translations, "name", lang)
	}

	var operatingHours map[string]interface{}
	if len(store.OperatingHours) > 0 {
		_ = json.Unmarshal(store.OperatingHours, &operatingHours)
	}

	gallery := make([]dto.GalleryImageResponse, 0, len(store.GalleryImages))
	for _, img := range store.GalleryImages {
		gallery = append(gallery, dto.GalleryImageResponse{
			ID:        img.ID,
			URL:       img.URL,
			SortOrder: img.SortOrder,
		})
	}

	socialLinks := make([]dto.SocialLinkResponse, 0, len(store.SocialLinks))
	for _, link := range store.SocialLinks {
		socialLinks = append(socialLinks, dto.SocialLinkResponse{
			ID:         link.ID,
			Type:       string(link.Type),
			Value:      link.Value,
			CustomName: link.CustomName,
		})
	}

	return &dto.StoreResponse{
		ID:          store.ID,
		OwnerID:     store.OwnerID,
		Categories:  s.extractCategories(store.Categories, lang),
		Status:      string(store.Status),
		StoreUIType: string(store.StoreUIType),
		IsOpen:      store.IsOpen,
		Name:        name,
		Description: description,
		Phone:       store.Phone,
		Email:       store.Email,
		CityID:      store.CityID,
		CityName:    cityName,
		Address:     store.Address,
		State:       store.State,
		Country:     store.Country,
		PostalCode:  store.PostalCode,
		Latitude:    store.Latitude,
		Longitude:   store.Longitude,
		Distance:    distance,
		HasDelivery: store.HasDelivery,
		ZoneID:      store.ZoneID,
		DeliveryInfo: dto.DeliveryInfoResponse{
			Fee:                          store.DeliveryFee,
			MinimumOrder:                 store.MinimumOrder,
			EstimatedDeliveryTimeMinutes: store.EstimatedDeliveryTime,
		},
		Branding: dto.BrandingResponse{
			LogoURL:     store.LogoURL,
			CoverURL:    store.CoverURL,
			Gallery:     gallery,
			SocialLinks: socialLinks,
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

func (s *storeServiceBase) extractCategories(categories []categoryModels.Category, lang string) []dto.StoreAssignedCategory {
	if len(categories) == 0 {
		return []dto.StoreAssignedCategory{}
	}
	items := make([]dto.StoreAssignedCategory, 0, len(categories))
	for _, category := range categories {
		name := s.getCategoryTranslation(category.Translations, "name", lang)
		items = append(items, dto.StoreAssignedCategory{
			ID:   category.ID,
			Slug: category.Slug,
			Name: name,
		})
	}
	return items
}

func (s *storeServiceBase) toAdminStoreResponse(store *models.Store, lang string, distance *float64) *dto.StoreResponse {
	resp := s.toStoreResponse(store, lang, distance)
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

func (s *storeServiceBase) getCategoryTranslation(translations []categoryModels.CategoryTranslation, field, lang string) string {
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
