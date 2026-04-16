package services

import (
	"context"
	"encoding/json"

	"strings"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/store/dto"
	"github.com/robaa12/goorder-backend/internal/modules/store/models"
	"github.com/robaa12/goorder-backend/internal/modules/store/repository"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// AdminUpdateStore updates any store data (admin only) via multipart/form-data.
// Admins can update all fields including owner, images, translations, contact info, delivery settings, location, and category.
func (s *storeServiceBase) AdminUpdateStore(ctx context.Context, storeID uuid.UUID, req *dto.AdminUpdateStoreRequest, lang string) (*dto.StoreResponse, error) {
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

	// Delivery settings handling
	if req.HasDelivery != nil {
		if !*req.HasDelivery {
			// Turn off delivery and clear fields
			store.HasDelivery = false
			store.DeliveryFee = nil
			store.MinimumOrder = nil
			store.EstimatedDeliveryTime = nil
		} else {
			// Enable delivery: require all three fields to be provided
			if req.DeliveryFee == nil || req.MinimumOrder == nil || req.EstimatedDeliveryTimeMinutes == nil {
				return nil, errors.BadRequest("When has_delivery=true, delivery_fee, minimum_order and estimated_delivery_time_minutes must be provided", nil)
			}
			// basic range validation
			if *req.DeliveryFee < 0 || *req.MinimumOrder < 0 || *req.EstimatedDeliveryTimeMinutes <= 0 {
				return nil, errors.BadRequest("Invalid delivery settings values", nil)
			}
			store.HasDelivery = true
			store.DeliveryFee = req.DeliveryFee
			store.MinimumOrder = req.MinimumOrder
			store.EstimatedDeliveryTime = req.EstimatedDeliveryTimeMinutes
		}
	} else {
		// HasDelivery not provided in request: apply provided delivery fields if present
		if req.DeliveryFee != nil {
			store.DeliveryFee = req.DeliveryFee
		}
		if req.MinimumOrder != nil {
			store.MinimumOrder = req.MinimumOrder
		}
		if req.EstimatedDeliveryTimeMinutes != nil {
			store.EstimatedDeliveryTime = req.EstimatedDeliveryTimeMinutes
		}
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
func (s *storeServiceBase) ToggleFeatured(ctx context.Context, storeID uuid.UUID, isFeatured bool, lang string) (*dto.StoreResponse, error) {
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

// AdminGetStoreByID fetches any store by ID regardless of status (admin)
func (s *storeServiceBase) AdminGetStoreByID(ctx context.Context, id uuid.UUID, lang string) (*dto.StoreResponse, error) {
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
func (s *storeServiceBase) ApproveStore(ctx context.Context, storeID uuid.UUID, req *dto.AdminApproveRequest, lang string) (*dto.StoreResponse, error) {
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
func (s *storeServiceBase) RejectStore(ctx context.Context, storeID uuid.UUID, req *dto.AdminRejectRequest, lang string) (*dto.StoreResponse, error) {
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
func (s *storeServiceBase) SuspendStore(ctx context.Context, storeID uuid.UUID, req *dto.AdminSuspendRequest, lang string) (*dto.StoreResponse, error) {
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
func (s *storeServiceBase) RestoreStore(ctx context.Context, storeID uuid.UUID, lang string) (*dto.StoreResponse, error) {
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
func (s *storeServiceBase) GetAllStores(ctx context.Context, filter repository.StoreFilter) ([]dto.StoreResponse, int64, error) {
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
// AdminToggleOpen toggles the is_open status of any store (admin bypass, no ownership check).
func (s *storeServiceBase) AdminToggleOpen(ctx context.Context, storeID uuid.UUID, isOpen bool, lang string) (*dto.StoreResponse, error) {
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

// GetStoreStatusReason returns the suspension or rejection reason for any store by ID (admin).
func (s *storeServiceBase) GetStoreStatusReason(ctx context.Context, storeID uuid.UUID) (*dto.StoreStatusReasonResponse, error) {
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

// CreateAdminStore creates a store with owner assignment (admin)
// This operation runs in a transaction that includes role upgrade
func (s *storeServiceBase) CreateAdminStore(ctx context.Context, req *dto.AdminStoreCreateRequest, lang string) (*dto.AdminStoreResponse, error) {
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
		// Validate and prepare delivery fields based on HasDelivery flag
		var df *float64
		var mo *float64
		var edt *int
		if req.HasDelivery {
			// require all fields
			if req.DeliveryFee == nil || req.MinimumOrder == nil || req.EstimatedDeliveryTimeMinutes == nil {
				return errors.BadRequest("when has_delivery=true, delivery_fee, minimum_order and estimated_delivery_time_minutes must be provided", nil)
			}
			if *req.DeliveryFee < 0 || *req.MinimumOrder < 0 || *req.EstimatedDeliveryTimeMinutes <= 0 {
				return errors.BadRequest("invalid delivery settings values", nil)
			}
			df = req.DeliveryFee
			mo = req.MinimumOrder
			edt = req.EstimatedDeliveryTimeMinutes
		} else {
			// explicitly nil fields when has_delivery is false
			df = nil
			mo = nil
			edt = nil
		}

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
			HasDelivery:           req.HasDelivery,
			DeliveryFee:           df,
			MinimumOrder:          mo,
			EstimatedDeliveryTime: edt,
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
