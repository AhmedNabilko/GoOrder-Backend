package services

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/store/dto"
	"github.com/robaa12/goorder-backend/internal/modules/store/models"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// CreateStore creates a new store (store owner)
func (s *storeServiceBase) CreateStore(ctx context.Context, req *dto.CreateStoreRequest, ownerID uuid.UUID, lang string) (*dto.StoreResponse, error) {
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

	categoryIDs, err := s.validateCategoryIDs(ctx, req.Categories, lang)
	if err != nil {
		return nil, err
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

	// Validate zone if provided
	if req.ZoneID != nil {
		z, err := s.zoneRepo.GetByID(ctx, *req.ZoneID)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil, errors.BadRequest("Invalid zone", err)
			}
			return nil, errors.InternalServerError("Failed to validate zone", err)
		}
		if z.CityID != req.CityID {
			return nil, errors.BadRequest("Zone does not belong to the specified city", nil)
		}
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

	// Create base store (delivery fields handled via helper)
	store := &models.Store{
		OwnerID:        ownerID,
		CityID:         req.CityID,
		Status:         models.StatusPending,
		IsOpen:         false,
		Phone:          req.Phone,
		Email:          req.Email,
		Address:        req.Address,
		State:          req.State,
		Country:        req.Country,
		PostalCode:     req.PostalCode,
		Latitude:       req.Latitude,
		Longitude:      req.Longitude,
		StoreUIType:    uiType,
		OperatingHours: operatingHoursJSON,
		ZoneID:         req.ZoneID,
		LogoURL:        req.LogoURL,
		CoverURL:       req.CoverURL,
	}

	// Apply delivery settings (owner create uses non-pointer values)
	df := &req.DeliveryFee
	mo := &req.MinimumOrder
	edt := &req.EstimatedDeliveryTimeMinutes
	if err := s.applyDeliverySettingsToStore(store, &req.HasDelivery, df, mo, edt); err != nil {
		return nil, err
	}

	// Build EAV translation rows from input
	translations := inputToRows(uuid.Nil, req.Translations)

	// Save to database
	if err := s.storeRepo.Create(ctx, store, translations, categoryIDs); err != nil {
		return nil, errors.InternalServerError("Failed to create store", err)
	}

	// Fetch created store with preloads
	createdStore, err := s.storeRepo.GetByID(ctx, store.ID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to fetch created store", err)
	}

	return s.toStoreResponse(createdStore, lang, nil), nil
}

// UpdateStore updates representational store data (store owner only).
// Owners can update: translations, phone, email, address, location, delivery settings, UI type, operating hours.
func (s *storeServiceBase) UpdateStore(ctx context.Context, storeID uuid.UUID, req *dto.UpdateStoreRequest, ownerID uuid.UUID, lang string) (*dto.StoreResponse, error) {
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
		// Reset zone when city changes, unless zone is also being updated
		if req.ZoneID == nil {
			store.ZoneID = nil
		}
	}
	if req.ZoneID != nil {
		z, err := s.zoneRepo.GetByID(ctx, *req.ZoneID)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil, errors.BadRequest("Invalid zone", err)
			}
			return nil, errors.InternalServerError("Failed to validate zone", err)
		}
		if z.CityID != store.CityID {
			return nil, errors.BadRequest("Zone does not belong to the store's city", nil)
		}
		store.ZoneID = req.ZoneID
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
	if req.Latitude != nil {
		store.Latitude = req.Latitude
	}
	if req.Longitude != nil {
		store.Longitude = req.Longitude
	}
	// Apply delivery settings for owner update
	if err := s.applyDeliverySettingsToStore(store, req.HasDelivery, req.DeliveryFee, req.MinimumOrder, req.EstimatedDeliveryTimeMinutes); err != nil {
		return nil, err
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

	if req.CategoriesProvided {
		categoryIDs, err := s.validateCategoryIDs(ctx, req.Categories, lang)
		if err != nil {
			return nil, err
		}
		if err := s.storeRepo.ReplaceCategories(ctx, storeID, categoryIDs); err != nil {
			return nil, errors.InternalServerError("Failed to update categories", err)
		}
	}

	if err := s.storeRepo.Update(ctx, store); err != nil {
		return nil, errors.InternalServerError("Failed to update store", err)
	}

	if req.CityID != nil && req.ZoneID == nil {
		if err := s.storeRepo.GetDB().WithContext(ctx).
			Model(&models.Store{}).
			Where("id = ?", storeID).
			Updates(map[string]any{"zone_id": nil}).Error; err != nil {
			return nil, errors.InternalServerError("Failed to reset zone after city update", err)
		}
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

	return s.toStoreResponse(updatedStore, lang, nil), nil
}

// GetMyStore fetches the authenticated owner's store
func (s *storeServiceBase) GetMyStore(ctx context.Context, ownerID uuid.UUID, lang string) (*dto.StoreResponse, error) {
	store, err := s.storeRepo.GetByOwnerID(ctx, ownerID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NotFound("You do not have a registered store", err)
		}
		return nil, errors.InternalServerError("Failed to fetch store", err)
	}

	resp := s.toStoreResponse(store, lang, nil)
	return resp, nil
}

// GetMyStoreStatusReason returns the suspension or rejection reason for the owner's store.
func (s *storeServiceBase) GetMyStoreStatusReason(ctx context.Context, ownerID uuid.UUID) (*dto.StoreStatusReasonResponse, error) {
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

// ToggleOpen toggles the is_open status of a store
func (s *storeServiceBase) ToggleOpen(ctx context.Context, storeID uuid.UUID, ownerID uuid.UUID, isOpen bool, lang string) (*dto.StoreResponse, error) {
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
func (s *storeServiceBase) DeleteStore(ctx context.Context, storeID uuid.UUID, ownerID uuid.UUID) error {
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
