package services

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	catService "github.com/robaa12/goorder-backend/internal/modules/categories/service"
	cityModels "github.com/robaa12/goorder-backend/internal/modules/cities/models"
	cityRepo "github.com/robaa12/goorder-backend/internal/modules/cities/repository"
	"github.com/robaa12/goorder-backend/internal/modules/store/dto"
	"github.com/robaa12/goorder-backend/internal/modules/store/models"
	"github.com/robaa12/goorder-backend/internal/modules/store/repository"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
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
	AdminToggleOpen(ctx context.Context, storeID uuid.UUID, isOpen bool, lang string) (*dto.StoreResponse, error)
	DeleteStore(ctx context.Context, storeID uuid.UUID, ownerID uuid.UUID) error

	GetMyStoreStatusReason(ctx context.Context, ownerID uuid.UUID) (*dto.StoreStatusReasonResponse, error)
	GetStoreStatusReason(ctx context.Context, storeID uuid.UUID) (*dto.StoreStatusReasonResponse, error)

	// Admin store update
	AdminUpdateStore(ctx context.Context, storeID uuid.UUID, req *dto.AdminUpdateStoreRequest, lang string) (*dto.StoreResponse, error)

	// Admin store creation with owner assignment
	CreateAdminStore(ctx context.Context, req *dto.AdminStoreCreateRequest, lang string) (*dto.AdminStoreResponse, error)

	// Public operations
	GetStoreByID(ctx context.Context, id uuid.UUID, lang string, userLat, userLng *float64) (*dto.StoreResponse, error)
	ListStores(ctx context.Context, req *dto.StoreSearchRequest) (*dto.StoreListResponse, error)

	// Admin operations
	AdminGetStoreByID(ctx context.Context, id uuid.UUID, lang string) (*dto.StoreResponse, error)
	ApproveStore(ctx context.Context, storeID uuid.UUID, req *dto.AdminApproveRequest, lang string) (*dto.StoreResponse, error)
	RejectStore(ctx context.Context, storeID uuid.UUID, req *dto.AdminRejectRequest, lang string) (*dto.StoreResponse, error)
	SuspendStore(ctx context.Context, storeID uuid.UUID, req *dto.AdminSuspendRequest, lang string) (*dto.StoreResponse, error)
	RestoreStore(ctx context.Context, storeID uuid.UUID, lang string) (*dto.StoreResponse, error)
	GetAllStores(ctx context.Context, filter repository.StoreFilter) ([]dto.StoreResponse, int64, error)
	ToggleFeatured(ctx context.Context, storeID uuid.UUID, isFeatured bool, lang string) (*dto.StoreResponse, error)
}

// storeService is the concrete implementation
type storeService struct {
	storeRepo   repository.StoreRepository
	categorySvc catService.CategoryService
	cityRepo    cityRepo.CityRepository
	validator   *StoreValidator
	distCalc    *DistanceCalculator
	userService UserService
	imageSvc    *ImageService
}

// NewStoreService creates a new storeService
func NewStoreService(
	storeRepo repository.StoreRepository,
	categorySvc catService.CategoryService,
	cityRepository cityRepo.CityRepository,
	userService UserService,
	imageService *ImageService,
) StoreService {
	return &storeService{
		storeRepo:   storeRepo,
		categorySvc: categorySvc,
		cityRepo:    cityRepository,
		validator:   NewStoreValidator(),
		distCalc:    NewDistanceCalculator(),
		userService: userService,
		imageSvc:    imageService,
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

	// Validate category exists and is published
	_, err = s.categorySvc.GetByID(ctx, req.CategoryID, lang)
	if err != nil {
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

	// Validate coordinates if provided
	if req.Latitude != nil && req.Longitude != nil {
		if err := s.validator.ValidateCoordinates(*req.Latitude, *req.Longitude); err != nil {
			return nil, err
		}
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

	// Resolve UI type (default to normal)
	uiType := models.StoreUITypeNormal
	if req.StoreUIType != "" {
		uiType = models.StoreUIType(req.StoreUIType)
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
		StoreUIType:           uiType,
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

// CreateAdminStore creates a store with owner assignment (admin)
// This operation runs in a transaction that includes role upgrade
func (s *storeService) CreateAdminStore(ctx context.Context, req *dto.AdminStoreCreateRequest, lang string) (*dto.AdminStoreResponse, error) {
	// Parse translations from JSON string if provided
	var translations []dto.TranslationInput
	if req.Translations != "" {
		if err := json.Unmarshal([]byte(req.Translations), &translations); err != nil {
			return nil, errors.BadRequest("Invalid translations format - must be valid JSON array", err)
		}
	}

	// Validate translations
	if err := s.validateTranslationCoverage(translations); err != nil {
		return nil, err
	}

	// Get user by owner_id
	user, err := s.userService.GetUserByID(ctx, req.OwnerID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NotFound("User not found", nil)
		}
		return nil, errors.InternalServerError("Failed to fetch user", err)
	}

	// Check if user already has a store
	hasStore, err := s.storeRepo.OwnerHasStore(ctx, req.OwnerID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to check existing store", err)
	}
	if hasStore {
		return nil, errors.Conflict("User already owns a store", nil)
	}

	// Validate role compatibility
	roleUpgraded := false
	previousRole := string(user.Role)
	newRole := string(usermodels.RoleStoreOwner)

	if user.Role == usermodels.RoleDriver || user.Role == usermodels.RoleAdmin {
		return nil, errors.UnprocessableEntity("User with driver or admin role cannot be assigned as store owner", nil)
	}

	// Determine status - default to approved for admin
	status := models.StatusApproved
	if req.Status != "" {
		status = models.StoreStatus(strings.ToLower(req.Status))
	}

	// Validate category exists
	_, err = s.categorySvc.GetByID(ctx, req.CategoryID, lang)
	if err != nil {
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

	// Validate coordinates if provided
	if req.Latitude != nil && req.Longitude != nil {
		if err := s.validator.ValidateCoordinates(*req.Latitude, *req.Longitude); err != nil {
			return nil, err
		}
	}

	// Use the database from storeRepo for transaction
	// Get DB from repository - we need to run transaction manually
	db := s.storeRepo.GetDB()

	var createdStore *models.Store
	var store *models.Store

	err = db.Transaction(func(tx *gorm.DB) error {
		// Upgrade role if user is customer
		if user.Role == usermodels.RoleCustomer {
			roleUpgraded = true
			if err := s.userService.UpdateUserRoleAndIncrementToken(ctx, tx, req.OwnerID, usermodels.RoleStoreOwner); err != nil {
				return err
			}
		} else if user.Role == usermodels.RoleStoreOwner {
			// User is already store_owner, no upgrade needed
			newRole = string(usermodels.RoleStoreOwner)
		}

		// Create store model
		store = &models.Store{
			OwnerID:               req.OwnerID,
			CategoryID:            req.CategoryID,
			CityID:                req.CityID,
			Status:                status,
			IsOpen:                false,
			Phone:                 req.Phone,
			Email:                 req.Email,
			Address:               req.Address,
			State:                 req.State,
			Country:               req.Country,
			PostalCode:            req.PostalCode,
			Latitude:              req.Latitude,
			Longitude:             req.Longitude,
			StoreUIType:           models.StoreUIType(req.StoreUIType),
			DeliveryFee:           req.DeliveryFee,
			MinimumOrder:          req.MinimumOrder,
			EstimatedDeliveryTime: req.EstimatedDeliveryTimeMinutes,
		}

		// Handle file uploads if provided
		var logoURL, coverURL *string
		if req.Logo != nil {
			if err := s.imageSvc.ValidateImage(req.Logo); err != nil {
				return err
			}
			uploadedURL, err := s.imageSvc.UploadImage(ctx, req.Logo, "store/logos")
			if err != nil {
				return err
			}
			logoURL = &uploadedURL
			store.LogoURL = logoURL
		}
		if req.Cover != nil {
			if err := s.imageSvc.ValidateImage(req.Cover); err != nil {
				return err
			}
			uploadedURL, err := s.imageSvc.UploadImage(ctx, req.Cover, "store/covers")
			if err != nil {
				return err
			}
			coverURL = &uploadedURL
			store.CoverURL = coverURL
		}

		// Build translations
		translationsRows := inputToRows(uuid.Nil, translations)

		// Create store with translations
		if err := s.storeRepo.CreateWithTx(ctx, tx, store, translationsRows); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, errors.InternalServerError("Failed to create store", err)
	}

	// Fetch after transaction commits so the main connection can see the record
	createdStore, err = s.storeRepo.GetByID(ctx, store.ID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to fetch created store", err)
	}

	// Build response
	storeResponse := s.toStoreResponse(createdStore, lang, nil)

	var meta *dto.RoleUpgradeMeta
	if roleUpgraded {
		meta = &dto.RoleUpgradeMeta{
			RoleUpgraded: true,
			PreviousRole: previousRole,
			NewRole:      newRole,
		}
	}

	return &dto.AdminStoreResponse{
		Store: *storeResponse,
		Meta:  meta,
	}, nil
}

// UpdateStore updates representational store data (store owner only).
// Owners can update: translations, phone, email, delivery settings, UI type, operating hours.
// Operational/location data is managed exclusively by admins via AdminUpdateStore.
func (s *storeService) UpdateStore(ctx context.Context, storeID uuid.UUID, req *dto.UpdateStoreRequest, ownerID uuid.UUID, lang string) (*dto.StoreResponse, error) {
	store, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NotFound("Store not found", err)
		}
		return nil, errors.InternalServerError("Failed to fetch store", err)
	}

	if store.OwnerID != ownerID {
		return nil, errors.Forbidden("You do not own this store", nil)
	}

	if err := s.validator.ValidateStoreUpdate(store); err != nil {
		return nil, err
	}

	if req.Phone != nil {
		store.Phone = *req.Phone
	}
	if req.Email != nil {
		store.Email = req.Email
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
	if req.StoreUIType != nil {
		store.StoreUIType = models.StoreUIType(*req.StoreUIType)
	}
	if req.LogoURL != nil {
		store.LogoURL = req.LogoURL
	}
	if req.CoverURL != nil {
		store.CoverURL = req.CoverURL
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

	if err := s.storeRepo.Update(ctx, store); err != nil {
		return nil, errors.InternalServerError("Failed to update store", err)
	}

	if len(req.Translations) > 0 {
		translations := inputToRows(storeID, req.Translations)
		if err := s.storeRepo.UpsertTranslations(ctx, translations); err != nil {
			return nil, errors.InternalServerError("Failed to update translations", err)
		}
	}

	updatedStore, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to fetch updated store", err)
	}

	resp := s.toStoreResponse(updatedStore, lang, nil)
	resp.Translations = s.getAllTranslations(updatedStore.Translations)
	return resp, nil
}

// AdminUpdateStore updates any store data (admin only) via multipart/form-data.
// Admins can update all fields including owner, images, translations, contact info, delivery settings, location, and category.
func (s *storeService) AdminUpdateStore(ctx context.Context, storeID uuid.UUID, req *dto.AdminUpdateStoreRequest, lang string) (*dto.StoreResponse, error) {
	store, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NotFound("Store not found", err)
		}
		return nil, errors.InternalServerError("Failed to fetch store", err)
	}

	// Owner reassignment
	if req.OwnerID != nil && *req.OwnerID != store.OwnerID {
		newOwner, err := s.userService.GetUserByID(ctx, *req.OwnerID)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil, errors.NotFound("New owner user not found", nil)
			}
			return nil, errors.InternalServerError("Failed to fetch new owner", err)
		}
		if newOwner.Role == usermodels.RoleDriver || newOwner.Role == usermodels.RoleAdmin {
			return nil, errors.UnprocessableEntity("User with driver or admin role cannot be assigned as store owner", nil)
		}
		// Check new owner doesn't already own a different store
		hasStore, err := s.storeRepo.OwnerHasStore(ctx, *req.OwnerID)
		if err != nil {
			return nil, errors.InternalServerError("Failed to check existing store", err)
		}
		if hasStore {
			return nil, errors.Conflict("New owner already owns a store", nil)
		}
		// Upgrade role if customer
		if newOwner.Role == usermodels.RoleCustomer {
			db := s.storeRepo.GetDB()
			if err := s.userService.UpdateUserRoleAndIncrementToken(ctx, db, *req.OwnerID, usermodels.RoleStoreOwner); err != nil {
				return nil, errors.InternalServerError("Failed to upgrade owner role", err)
			}
		}
		store.OwnerID = *req.OwnerID
	}

	if req.CategoryID != nil {
		_, err := s.categorySvc.GetByID(ctx, *req.CategoryID, lang)
		if err != nil {
			return nil, errors.BadRequest("Invalid or inactive category", nil)
		}
		store.CategoryID = *req.CategoryID
	}
	if req.CityID != nil {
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
		store.Latitude = req.Latitude
		store.Longitude = req.Longitude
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
	if req.StoreUIType != nil {
		store.StoreUIType = models.StoreUIType(*req.StoreUIType)
	}
	if req.OperatingHours != "" {
		var oh map[string]interface{}
		if err := json.Unmarshal([]byte(req.OperatingHours), &oh); err != nil {
			return nil, errors.BadRequest("Invalid operating_hours JSON format", err)
		}
		if err := s.validator.ValidateOperatingHours(oh); err != nil {
			return nil, err
		}
		store.OperatingHours = datatypes.JSON([]byte(req.OperatingHours))
	}
	if req.IsFeatured != nil {
		store.IsFeatured = *req.IsFeatured
	}

	// Image uploads — upload first, then save URLs
	if req.Logo != nil {
		if err := s.imageSvc.ValidateImage(req.Logo); err != nil {
			return nil, err
		}
		oldLogoURL := store.LogoURL
		logoURL, err := s.imageSvc.UploadImage(ctx, req.Logo, "store/logos")
		if err != nil {
			return nil, errors.InternalServerError("Failed to upload logo", err)
		}
		store.LogoURL = &logoURL
		if oldLogoURL != nil {
			go func() { _ = s.imageSvc.DeleteStoreImage(context.Background(), *oldLogoURL) }()
		}
	}
	if req.Cover != nil {
		if err := s.imageSvc.ValidateImage(req.Cover); err != nil {
			return nil, err
		}
		oldCoverURL := store.CoverURL
		coverURL, err := s.imageSvc.UploadImage(ctx, req.Cover, "store/covers")
		if err != nil {
			return nil, errors.InternalServerError("Failed to upload cover", err)
		}
		store.CoverURL = &coverURL
		if oldCoverURL != nil {
			go func() { _ = s.imageSvc.DeleteStoreImage(context.Background(), *oldCoverURL) }()
		}
	}

	if err := s.storeRepo.Update(ctx, store); err != nil {
		return nil, errors.InternalServerError("Failed to update store", err)
	}

	// Upsert translations if provided
	if req.Translations != "" {
		var translations []dto.TranslationInput
		if err := json.Unmarshal([]byte(req.Translations), &translations); err != nil {
			return nil, errors.BadRequest("Invalid translations JSON format", err)
		}
		if len(translations) > 0 {
			rows := inputToRows(storeID, translations)
			if err := s.storeRepo.UpsertTranslations(ctx, rows); err != nil {
				return nil, errors.InternalServerError("Failed to update translations", err)
			}
		}
	}

	updatedStore, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to fetch updated store", err)
	}

	return s.toAdminStoreResponse(updatedStore, lang, nil), nil
}

// ToggleFeatured sets the featured status of a store (admin only).
func (s *storeService) ToggleFeatured(ctx context.Context, storeID uuid.UUID, isFeatured bool, lang string) (*dto.StoreResponse, error) {
	store, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NotFound("Store not found", err)
		}
		return nil, errors.InternalServerError("Failed to fetch store", err)
	}

	store.IsFeatured = isFeatured
	if err := s.storeRepo.Update(ctx, store); err != nil {
		return nil, errors.InternalServerError("Failed to update store", err)
	}

	updatedStore, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to fetch updated store", err)
	}

	return s.toAdminStoreResponse(updatedStore, lang, nil), nil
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

	resp := s.toStoreResponse(store, lang, nil)
	resp.Translations = s.getAllTranslations(store.Translations)
	return resp, nil
}

// GetMyStoreStatusReason returns the suspension or rejection reason for the owner's store.
func (s *storeService) GetMyStoreStatusReason(ctx context.Context, ownerID uuid.UUID) (*dto.StoreStatusReasonResponse, error) {
	store, err := s.storeRepo.GetByOwnerID(ctx, ownerID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NotFound("You do not have a registered store", err)
		}
		return nil, errors.InternalServerError("Failed to fetch store", err)
	}

	if store.Status != models.StatusSuspended && store.Status != models.StatusRejected {
		return nil, errors.BadRequest("Store is not suspended or rejected", nil)
	}

	reason := ""
	if store.RejectionReason != nil {
		reason = *store.RejectionReason
	}

	return &dto.StoreStatusReasonResponse{
		Status: string(store.Status),
		Reason: reason,
	}, nil
}

// GetStoreStatusReason returns the suspension or rejection reason for any store by ID (admin).
func (s *storeService) GetStoreStatusReason(ctx context.Context, storeID uuid.UUID) (*dto.StoreStatusReasonResponse, error) {
	store, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NotFound("Store not found", err)
		}
		return nil, errors.InternalServerError("Failed to fetch store", err)
	}

	if store.Status != models.StatusSuspended && store.Status != models.StatusRejected {
		return nil, errors.BadRequest("Store is not suspended or rejected", nil)
	}

	reason := ""
	if store.RejectionReason != nil {
		reason = *store.RejectionReason
	}

	return &dto.StoreStatusReasonResponse{
		Status: string(store.Status),
		Reason: reason,
	}, nil
}

// AdminToggleOpen toggles the is_open status of any store (admin bypass, no ownership check).
func (s *storeService) AdminToggleOpen(ctx context.Context, storeID uuid.UUID, isOpen bool, lang string) (*dto.StoreResponse, error) {
	store, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NotFound("Store not found", err)
		}
		return nil, errors.InternalServerError("Failed to fetch store", err)
	}

	if err := s.validator.ValidateToggleOpen(store); err != nil {
		return nil, err
	}

	if err := s.storeRepo.ToggleOpen(ctx, storeID, isOpen); err != nil {
		return nil, errors.InternalServerError("Failed to toggle store status", err)
	}

	updatedStore, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to fetch updated store", err)
	}

	return s.toStoreResponse(updatedStore, lang, nil), nil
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

	// Calculate distance if user location and store coordinates are available
	var distance *float64
	if userLat != nil && userLng != nil && store.Latitude != nil && store.Longitude != nil {
		dist := s.distCalc.HaversineDistance(*userLat, *userLng, *store.Latitude, *store.Longitude)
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

	baseFilter := repository.StoreFilter{
		CategoryID:     req.CategoryID,
		CityID:         req.CityID,
		CityName:       req.CityName,
		Status:         statusPtr(models.StatusApproved),
		IsFeatured:     req.IsFeatured,
		IsOpen:         req.IsOpen,
		DeliveryFeeMax: req.DeliveryFeeMax,
		Query:          req.Query,
		Lang:           req.Lang,
		Sort:           req.Sort,
		Order:          req.Order,
		Page:           req.Page,
		Limit:          req.PageSize,
	}

	// Proximity search
	if req.Latitude != nil && req.Longitude != nil && req.RadiusKM != nil {
		stores, total, err = s.storeRepo.SearchByLocation(ctx, *req.Latitude, *req.Longitude, *req.RadiusKM, baseFilter)
	} else {
		stores, total, err = s.storeRepo.List(ctx, baseFilter)
	}

	if err != nil {
		return nil, errors.InternalServerError("Failed to fetch stores", err)
	}

	// Convert to responses
	storeResponses := make([]dto.StoreResponse, len(stores))
	for i, store := range stores {
		var distance *float64
		if req.Latitude != nil && req.Longitude != nil && store.Latitude != nil && store.Longitude != nil {
			dist := s.distCalc.HaversineDistance(*req.Latitude, *req.Longitude, *store.Latitude, *store.Longitude)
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

// AdminGetStoreByID fetches any store by ID regardless of status (admin)
func (s *storeService) AdminGetStoreByID(ctx context.Context, id uuid.UUID, lang string) (*dto.StoreResponse, error) {
	store, err := s.storeRepo.GetByID(ctx, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NotFound("Store not found", err)
		}
		return nil, errors.InternalServerError("Failed to fetch store", err)
	}
	return s.toAdminStoreResponse(store, lang, nil), nil
}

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

	return s.toAdminStoreResponse(updatedStore, lang, nil), nil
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

	// Update status with reason and force store closed
	if err := s.storeRepo.UpdateStatus(ctx, storeID, models.StatusRejected, &req.Reason); err != nil {
		return nil, errors.InternalServerError("Failed to reject store", err)
	}
	if err := s.storeRepo.ToggleOpen(ctx, storeID, false); err != nil {
		return nil, errors.InternalServerError("Failed to close store", err)
	}

	// Fetch updated store
	updatedStore, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to fetch updated store", err)
	}

	return s.toAdminStoreResponse(updatedStore, lang, nil), nil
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

	// Update status with reason and force store closed
	if err := s.storeRepo.UpdateStatus(ctx, storeID, models.StatusSuspended, &req.Reason); err != nil {
		return nil, errors.InternalServerError("Failed to suspend store", err)
	}
	if err := s.storeRepo.ToggleOpen(ctx, storeID, false); err != nil {
		return nil, errors.InternalServerError("Failed to close store", err)
	}

	// Fetch updated store
	updatedStore, err := s.storeRepo.GetByID(ctx, storeID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to fetch updated store", err)
	}

	return s.toAdminStoreResponse(updatedStore, lang, nil), nil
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

	return s.toAdminStoreResponse(updatedStore, lang, nil), nil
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

	// Get category name from EAV translations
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

// toAdminStoreResponse builds a StoreResponse that includes all language translations and owner data.
// Use this for admin single-store endpoints so admins can see and edit every language.
func (s *storeService) toAdminStoreResponse(store *models.Store, lang string, distance *float64) *dto.StoreResponse {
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

// getAllTranslations groups EAV translation rows into StoreLangTranslation per language.
func (s *storeService) getAllTranslations(rows []models.StoreTranslation) []dto.StoreLangTranslation {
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
