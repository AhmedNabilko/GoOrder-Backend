package services

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	cityModels "github.com/robaa12/goorder-backend/internal/modules/cities/models"
	cityRepo "github.com/robaa12/goorder-backend/internal/modules/cities/repository"
	"github.com/robaa12/goorder-backend/internal/modules/store/dto"
	"github.com/robaa12/goorder-backend/internal/modules/store/models"
	"github.com/robaa12/goorder-backend/internal/modules/store/repository"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// Supported languages for translations
var supportedLanguages = []string{"en", "ar"}

// StoreService defines the business logic interface for stores
type StoreService interface {
	// Store owner operations
	CreateStore(ctx context.Context, req *dto.CreateStoreRequest, ownerID uuid.UUID, lang string) (*dto.StoreResponse, error)
	UpdateStore(ctx context.Context, storeID uuid.UUID, req *dto.UpdateStoreRequest, ownerID uuid.UUID, lang string) (*dto.StoreResponse, error)
	GetMyStore(ctx context.Context, ownerID uuid.UUID, lang string) (*dto.StoreResponse, error)
	ToggleOpen(ctx context.Context, storeID uuid.UUID, ownerID uuid.UUID, isOpen bool, lang string) (*dto.StoreResponse, error)
	DeleteStore(ctx context.Context, storeID uuid.UUID, ownerID uuid.UUID) error

	// Public operations
	GetStoreByID(ctx context.Context, id uuid.UUID, lang string, userLat, userLng *float64) (*dto.StoreResponse, error)
	ListStores(ctx context.Context, req *dto.StoreSearchRequest) (*dto.StoreListResponse, error)

	// Admin operations
	ApproveStore(ctx context.Context, storeID uuid.UUID, req *dto.AdminApproveRequest, lang string) (*dto.StoreResponse, error)
	RejectStore(ctx context.Context, storeID uuid.UUID, req *dto.AdminRejectRequest, lang string) (*dto.StoreResponse, error)
	SuspendStore(ctx context.Context, storeID uuid.UUID, req *dto.AdminSuspendRequest, lang string) (*dto.StoreResponse, error)
	RestoreStore(ctx context.Context, storeID uuid.UUID, lang string) (*dto.StoreResponse, error)
	GetAllStores(ctx context.Context, filter repository.StoreFilter) ([]dto.StoreResponse, int64, error)
}

// storeService is the concrete implementation
type storeService struct {
	storeRepo    repository.StoreRepository
	categoryRepo repository.CategoryRepository
	cityRepo     cityRepo.CityRepository
	validator    *StoreValidator
	distCalc     *DistanceCalculator
}

// NewStoreService creates a new storeService
func NewStoreService(
	storeRepo repository.StoreRepository,
	categoryRepo repository.CategoryRepository,
	cityRepository cityRepo.CityRepository,
) StoreService {
	return &storeService{
		storeRepo:    storeRepo,
		categoryRepo: categoryRepo,
		cityRepo:     cityRepository,
		validator:    NewStoreValidator(),
		distCalc:     NewDistanceCalculator(),
	}
}

// ──────────────────────────────────────────────────────────────────────────────
// Store Owner Operations
// ──────────────────────────────────────────────────────────────────────────────

// CreateStore creates a new store (store owner)
func (s *storeService) CreateStore(ctx context.Context, req *dto.CreateStoreRequest, ownerID uuid.UUID, lang string) (*dto.StoreResponse, error) {
	// Validate all supported languages are present
	if err := s.validateTranslationCoverage(req.Translations); err != nil {
		return nil, err
	}

	// Check if owner already has a store
	hasStore, err := s.storeRepo.OwnerHasStore(ctx, ownerID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to check existing store", err)
	}
	if hasStore {
		return nil, errors.Conflict("You already have a registered store", nil)
	}

	// Validate category exists and is active
	isActive, err := s.categoryRepo.IsActive(ctx, req.CategoryID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to validate category", err)
	}
	if !isActive {
		return nil, errors.BadRequest("Invalid or inactive category", nil)
	}

	// Validate city exists and is active
	city, err := s.cityRepo.GetByID(ctx, req.CityID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.BadRequest("Invalid city", err)
		}
		return nil, errors.InternalServerError("Failed to validate city", err)
	}
	if !city.Status {
		return nil, errors.BadRequest("City is not active", nil)
	}

	// Validate coordinates
	if err := s.validator.ValidateCoordinates(req.Latitude, req.Longitude); err != nil {
		return nil, err
	}

	// Validate operating hours
	if err := s.validator.ValidateOperatingHours(req.OperatingHours); err != nil {
		return nil, err
	}

	// Convert operating hours to JSON
	var operatingHoursJSON datatypes.JSON
	if req.OperatingHours != nil {
		ohBytes, err := json.Marshal(req.OperatingHours)
		if err != nil {
			return nil, errors.InternalServerError("Failed to process operating hours", err)
		}
		operatingHoursJSON = datatypes.JSON(ohBytes)
	}

	// Create store model
	store := &models.Store{
		OwnerID:               ownerID,
		CategoryID:            req.CategoryID,
		CityID:                req.CityID,
		Status:                models.StatusPending,
		IsOpen:                false,
		Phone:                 req.Phone,
		Email:                 req.Email,
		Address:               req.Address,
		State:                 req.State,
		Country:               req.Country,
		PostalCode:            req.PostalCode,
		Latitude:              req.Latitude,
		Longitude:             req.Longitude,
		DeliveryRadius:        req.DeliveryRadiusKM,
		DeliveryFee:           req.DeliveryFee,
		MinimumOrder:          req.MinimumOrder,
		EstimatedDeliveryTime: req.EstimatedDeliveryTimeMinutes,
		OperatingHours:        operatingHoursJSON,
		LogoURL:               req.LogoURL,
		CoverURL:              req.CoverURL,
	}

	// Build EAV translation rows from input
	translations := inputToRows(uuid.Nil, req.Translations)

	// Save to database
	if err := s.storeRepo.Create(ctx, store, translations); err != nil {
		return nil, errors.InternalServerError("Failed to create store", err)
	}

	// Fetch created store with preloads
	createdStore, err := s.storeRepo.GetByID(ctx, store.ID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to fetch created store", err)
	}

	return s.toStoreResponse(createdStore, lang, nil), nil
}

// UpdateStore updates store information (store owner)
func (s *storeService) UpdateStore(ctx context.Context, storeID uuid.UUID, req *dto.UpdateStoreRequest, ownerID uuid.UUID, lang string) (*dto.StoreResponse, error) {
	// Fetch store
	store, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NotFound("Store not found", err)
		}
		return nil, errors.InternalServerError("Failed to fetch store", err)
	}

	// Verify ownership
	if store.OwnerID != ownerID {
		return nil, errors.Forbidden("You do not own this store", nil)
	}

	// Validate store can be updated
	if err := s.validator.ValidateStoreUpdate(store); err != nil {
		return nil, err
	}

	// Update fields
	if req.CityID != nil {
		// Validate city exists and is active
		city, err := s.cityRepo.GetByID(ctx, *req.CityID)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil, errors.BadRequest("Invalid city", err)
			}
			return nil, errors.InternalServerError("Failed to validate city", err)
		}
		if !city.Status {
			return nil, errors.BadRequest("City is not active", nil)
		}
		store.CityID = *req.CityID
	}
	if req.Phone != nil {
		store.Phone = *req.Phone
	}
	if req.Email != nil {
		store.Email = req.Email
	}
	if req.Address != nil {
		store.Address = *req.Address
	}
	if req.State != nil {
		store.State = req.State
	}
	if req.Country != nil {
		store.Country = *req.Country
	}
	if req.PostalCode != nil {
		store.PostalCode = req.PostalCode
	}
	if req.Latitude != nil && req.Longitude != nil {
		if err := s.validator.ValidateCoordinates(*req.Latitude, *req.Longitude); err != nil {
			return nil, err
		}
		store.Latitude = *req.Latitude
		store.Longitude = *req.Longitude
	}
	if req.DeliveryRadiusKM != nil {
		store.DeliveryRadius = *req.DeliveryRadiusKM
	}
	if req.DeliveryFee != nil {
		store.DeliveryFee = *req.DeliveryFee
	}
	if req.MinimumOrder != nil {
		store.MinimumOrder = *req.MinimumOrder
	}
	if req.EstimatedDeliveryTimeMinutes != nil {
		store.EstimatedDeliveryTime = *req.EstimatedDeliveryTimeMinutes
	}
	if req.OperatingHours != nil {
		if err := s.validator.ValidateOperatingHours(req.OperatingHours); err != nil {
			return nil, err
		}
		ohBytes, err := json.Marshal(req.OperatingHours)
		if err != nil {
			return nil, errors.InternalServerError("Failed to process operating hours", err)
		}
		store.OperatingHours = datatypes.JSON(ohBytes)
	}

	// Save store updates
	if err := s.storeRepo.Update(ctx, store); err != nil {
		return nil, errors.InternalServerError("Failed to update store", err)
	}

	// Upsert provided translation rows
	if len(req.Translations) > 0 {
		translations := inputToRows(storeID, req.Translations)
		if err := s.storeRepo.UpsertTranslations(ctx, translations); err != nil {
			return nil, errors.InternalServerError("Failed to update translations", err)
		}
	}

	// Fetch updated store
	updatedStore, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to fetch updated store", err)
	}

	return s.toStoreResponse(updatedStore, lang, nil), nil
}

// GetMyStore fetches the authenticated owner's store
func (s *storeService) GetMyStore(ctx context.Context, ownerID uuid.UUID, lang string) (*dto.StoreResponse, error) {
	store, err := s.storeRepo.GetByOwnerID(ctx, ownerID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NotFound("You do not have a registered store", err)
		}
		return nil, errors.InternalServerError("Failed to fetch store", err)
	}

	return s.toStoreResponse(store, lang, nil), nil
}

// ToggleOpen toggles the is_open status of a store
func (s *storeService) ToggleOpen(ctx context.Context, storeID uuid.UUID, ownerID uuid.UUID, isOpen bool, lang string) (*dto.StoreResponse, error) {
	// Fetch store
	store, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NotFound("Store not found", err)
		}
		return nil, errors.InternalServerError("Failed to fetch store", err)
	}

	// Verify ownership
	if store.OwnerID != ownerID {
		return nil, errors.Forbidden("You do not own this store", nil)
	}

	// Validate toggle is allowed
	if err := s.validator.ValidateToggleOpen(store); err != nil {
		return nil, err
	}

	// Toggle open status
	if err := s.storeRepo.ToggleOpen(ctx, storeID, isOpen); err != nil {
		return nil, errors.InternalServerError("Failed to toggle store status", err)
	}

	// Fetch updated store
	updatedStore, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to fetch updated store", err)
	}

	return s.toStoreResponse(updatedStore, lang, nil), nil
}

// DeleteStore soft-deletes a store
func (s *storeService) DeleteStore(ctx context.Context, storeID uuid.UUID, ownerID uuid.UUID) error {
	// Fetch store
	store, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.NotFound("Store not found", err)
		}
		return errors.InternalServerError("Failed to fetch store", err)
	}

	// Verify ownership
	if store.OwnerID != ownerID {
		return errors.Forbidden("You do not own this store", nil)
	}

	// Soft delete
	if err := s.storeRepo.Delete(ctx, storeID); err != nil {
		return errors.InternalServerError("Failed to delete store", err)
	}

	return nil
}

// ──────────────────────────────────────────────────────────────────────────────
// Public Operations
// ──────────────────────────────────────────────────────────────────────────────

// GetStoreByID fetches a store by ID (public, with optional distance calculation)
func (s *storeService) GetStoreByID(ctx context.Context, id uuid.UUID, lang string, userLat, userLng *float64) (*dto.StoreResponse, error) {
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

	// Calculate distance if user location provided
	var distance *float64
	if userLat != nil && userLng != nil {
		dist := s.distCalc.HaversineDistance(*userLat, *userLng, store.Latitude, store.Longitude)
		distance = &dist
	}

	return s.toStoreResponse(store, lang, distance), nil
}

// ListStores lists stores with filters (public)
func (s *storeService) ListStores(ctx context.Context, req *dto.StoreSearchRequest) (*dto.StoreListResponse, error) {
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

	// Proximity search
	if req.Latitude != nil && req.Longitude != nil && req.RadiusKM != nil {
		filter := repository.StoreFilter{
			CategoryID: req.CategoryID,
			CityID:     req.CityID,
			Status:     statusPtr(models.StatusApproved),
			IsFeatured: req.IsFeatured,
			Query:      req.Query,
			Lang:       req.Lang,
			Page:       req.Page,
			Limit:      req.PageSize,
		}
		stores, total, err = s.storeRepo.SearchByLocation(ctx, *req.Latitude, *req.Longitude, *req.RadiusKM, filter)
	} else {
		// Regular list
		filter := repository.StoreFilter{
			CategoryID: req.CategoryID,
			CityID:     req.CityID,
			Status:     statusPtr(models.StatusApproved),
			IsFeatured: req.IsFeatured,
			Query:      req.Query,
			Lang:       req.Lang,
			Page:       req.Page,
			Limit:      req.PageSize,
		}
		stores, total, err = s.storeRepo.List(ctx, filter)
	}

	if err != nil {
		return nil, errors.InternalServerError("Failed to fetch stores", err)
	}

	// Convert to responses
	storeResponses := make([]dto.StoreResponse, len(stores))
	for i, store := range stores {
		var distance *float64
		if req.Latitude != nil && req.Longitude != nil {
			dist := s.distCalc.HaversineDistance(*req.Latitude, *req.Longitude, store.Latitude, store.Longitude)
			distance = &dist
		}
		storeResponses[i] = *s.toStoreResponse(&store, req.Lang, distance)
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

// ──────────────────────────────────────────────────────────────────────────────
// Admin Operations
// ──────────────────────────────────────────────────────────────────────────────

// ApproveStore approves a pending store (admin)
func (s *storeService) ApproveStore(ctx context.Context, storeID uuid.UUID, req *dto.AdminApproveRequest, lang string) (*dto.StoreResponse, error) {
	store, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NotFound("Store not found", err)
		}
		return nil, errors.InternalServerError("Failed to fetch store", err)
	}

	// Validate transition
	if err := s.validator.ValidateStatusTransition(store.Status, models.StatusApproved); err != nil {
		return nil, err
	}

	// Update status
	if err := s.storeRepo.UpdateStatus(ctx, storeID, models.StatusApproved, nil); err != nil {
		return nil, errors.InternalServerError("Failed to approve store", err)
	}

	// Fetch updated store
	updatedStore, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to fetch updated store", err)
	}

	return s.toStoreResponse(updatedStore, lang, nil), nil
}

// RejectStore rejects a pending store (admin)
func (s *storeService) RejectStore(ctx context.Context, storeID uuid.UUID, req *dto.AdminRejectRequest, lang string) (*dto.StoreResponse, error) {
	store, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NotFound("Store not found", err)
		}
		return nil, errors.InternalServerError("Failed to fetch store", err)
	}

	// Validate transition
	if err := s.validator.ValidateStatusTransition(store.Status, models.StatusRejected); err != nil {
		return nil, err
	}

	// Update status with reason
	if err := s.storeRepo.UpdateStatus(ctx, storeID, models.StatusRejected, &req.Reason); err != nil {
		return nil, errors.InternalServerError("Failed to reject store", err)
	}

	// Fetch updated store
	updatedStore, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to fetch updated store", err)
	}

	return s.toStoreResponse(updatedStore, lang, nil), nil
}

// SuspendStore suspends an approved store (admin)
func (s *storeService) SuspendStore(ctx context.Context, storeID uuid.UUID, req *dto.AdminSuspendRequest, lang string) (*dto.StoreResponse, error) {
	store, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NotFound("Store not found", err)
		}
		return nil, errors.InternalServerError("Failed to fetch store", err)
	}

	// Validate transition
	if err := s.validator.ValidateStatusTransition(store.Status, models.StatusSuspended); err != nil {
		return nil, err
	}

	// Update status with reason
	if err := s.storeRepo.UpdateStatus(ctx, storeID, models.StatusSuspended, &req.Reason); err != nil {
		return nil, errors.InternalServerError("Failed to suspend store", err)
	}

	// Fetch updated store
	updatedStore, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to fetch updated store", err)
	}

	return s.toStoreResponse(updatedStore, lang, nil), nil
}

// RestoreStore restores a suspended store (admin)
func (s *storeService) RestoreStore(ctx context.Context, storeID uuid.UUID, lang string) (*dto.StoreResponse, error) {
	store, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NotFound("Store not found", err)
		}
		return nil, errors.InternalServerError("Failed to fetch store", err)
	}

	// Validate transition
	if err := s.validator.ValidateStatusTransition(store.Status, models.StatusApproved); err != nil {
		return nil, err
	}

	// Update status
	if err := s.storeRepo.UpdateStatus(ctx, storeID, models.StatusApproved, nil); err != nil {
		return nil, errors.InternalServerError("Failed to restore store", err)
	}

	// Fetch updated store
	updatedStore, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to fetch updated store", err)
	}

	return s.toStoreResponse(updatedStore, lang, nil), nil
}

// GetAllStores fetches all stores with admin filter (admin)
func (s *storeService) GetAllStores(ctx context.Context, filter repository.StoreFilter) ([]dto.StoreResponse, int64, error) {
	stores, total, err := s.storeRepo.List(ctx, filter)
	if err != nil {
		return nil, 0, errors.InternalServerError("Failed to fetch stores", err)
	}

	responses := make([]dto.StoreResponse, len(stores))
	for i, store := range stores {
		responses[i] = *s.toStoreResponse(&store, filter.Lang, nil)
	}

	return responses, total, nil
}

// ──────────────────────────────────────────────────────────────────────────────
// Helper Methods
// ──────────────────────────────────────────────────────────────────────────────

// validateTranslationCoverage ensures every supported language has a translation entry
func (s *storeService) validateTranslationCoverage(inputs []dto.TranslationInput) error {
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

// inputToRows converts TranslationInput slice to EAV StoreTranslation rows
// storeID can be uuid.Nil when called before insertion; repo.Create sets the real ID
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

// toStoreResponse converts a store model to DTO response
func (s *storeService) toStoreResponse(store *models.Store, lang string, distance *float64) *dto.StoreResponse {
	// Get translations
	name := s.getTranslation(store.Translations, "name", lang)
	description := s.getTranslation(store.Translations, "description", lang)

	// Get category name
	categoryName := ""
	if store.Category != nil {
		if lang == "ar" {
			categoryName = store.Category.NameAr
		} else {
			categoryName = store.Category.NameEn
		}
	}

	// Get city name from City.Translations
	cityName := ""
	if store.City != nil && len(store.City.Translations) > 0 {
		cityName = s.getCityTranslation(store.City.Translations, "name", lang)
	}

	// Parse operating hours
	var operatingHours map[string]interface{}
	if len(store.OperatingHours) > 0 {
		json.Unmarshal(store.OperatingHours, &operatingHours)
	}

	return &dto.StoreResponse{
		ID:           store.ID,
		OwnerID:      store.OwnerID,
		CategoryID:   store.CategoryID,
		CategoryName: categoryName,
		Status:       string(store.Status),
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
		DeliveryInfo: dto.DeliveryInfoResponse{
			RadiusKM:                     store.DeliveryRadius,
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

// getTranslation extracts translation value for a field and language
func (s *storeService) getTranslation(translations []models.StoreTranslation, field, lang string) string {
	for _, t := range translations {
		if t.Field == field && t.Lang == lang {
			return t.Value
		}
	}
	// Fallback to English
	for _, t := range translations {
		if t.Field == field && t.Lang == "en" {
			return t.Value
		}
	}
	return ""
}

// getCityTranslation extracts translation value from city translations
func (s *storeService) getCityTranslation(translations []cityModels.CityTranslation, field, lang string) string {
	for _, t := range translations {
		if t.Field == field && t.Lang == lang {
			return t.Value
		}
	}
	// Fallback to English
	for _, t := range translations {
		if t.Field == field && t.Lang == "en" {
			return t.Value
		}
	}
	return ""
}

// statusPtr returns a pointer to a StoreStatus
func statusPtr(status models.StoreStatus) *models.StoreStatus {
	return &status
}
