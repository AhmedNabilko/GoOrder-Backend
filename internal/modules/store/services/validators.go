package services

import (
	"fmt"

	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/store/models"
)

// StoreValidator provides validation functions for store business logic
type StoreValidator struct{}

// NewStoreValidator creates a new StoreValidator
func NewStoreValidator() *StoreValidator {
	return &StoreValidator{}
}

// ValidateStatusTransition validates if a status transition is allowed
func (v *StoreValidator) ValidateStatusTransition(currentStatus, newStatus models.StoreStatus) error {
	// Define allowed transitions
	allowedTransitions := map[models.StoreStatus][]models.StoreStatus{
		models.StatusPending: {
			models.StatusApproved,
			models.StatusRejected,
		},
		models.StatusApproved: {
			models.StatusSuspended,
		},
		models.StatusSuspended: {
			models.StatusApproved,
		},
		models.StatusRejected: {
			// Rejected stores cannot change status (must create new store)
		},
	}

	allowed, exists := allowedTransitions[currentStatus]
	if !exists {
		return errors.BadRequest(
			fmt.Sprintf("Invalid current status: %s", currentStatus),
			nil,
		)
	}

	// Check if transition is allowed
	for _, allowedStatus := range allowed {
		if allowedStatus == newStatus {
			return nil
		}
	}

	return errors.BadRequest(
		fmt.Sprintf("Cannot transition from %s to %s", currentStatus, newStatus),
		nil,
	)
}

// ValidateToggleOpen validates if a store can toggle its open status
func (v *StoreValidator) ValidateToggleOpen(store *models.Store) error {
	// Only approved stores can toggle open status
	if store.Status != models.StatusApproved {
		return errors.BadRequest(
			"Only approved stores can toggle open status",
			nil,
		)
	}
	return nil
}

// ValidateStoreUpdate validates if a store can be updated
func (v *StoreValidator) ValidateStoreUpdate(store *models.Store) error {
	// Rejected stores cannot be updated
	if store.Status == models.StatusRejected {
		return errors.BadRequest(
			"Rejected stores cannot be updated. Please register a new store.",
			nil,
		)
	}
	return nil
}

// ValidateImageUpload validates if a store can upload images
func (v *StoreValidator) ValidateImageUpload(store *models.Store) error {
	// Rejected stores cannot upload images
	if store.Status == models.StatusRejected {
		return errors.BadRequest(
			"Rejected stores cannot upload images",
			nil,
		)
	}
	return nil
}

// ValidateOperatingHours validates the operating hours structure
func (v *StoreValidator) ValidateOperatingHours(hours map[string]interface{}) error {
	if hours == nil {
		return nil // Optional field
	}

	requiredDays := []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}

	for _, day := range requiredDays {
		if _, exists := hours[day]; !exists {
			return errors.BadRequest(
				fmt.Sprintf("Operating hours must include '%s'", day),
				nil,
			)
		}

		dayData, ok := hours[day].(map[string]interface{})
		if !ok {
			return errors.BadRequest(
				fmt.Sprintf("Invalid operating hours format for '%s'", day),
				nil,
			)
		}

		// Check required fields
		if _, hasOpen := dayData["open"]; !hasOpen {
			return errors.BadRequest(
				fmt.Sprintf("Operating hours for '%s' must include 'open' field", day),
				nil,
			)
		}
		if _, hasClose := dayData["close"]; !hasClose {
			return errors.BadRequest(
				fmt.Sprintf("Operating hours for '%s' must include 'close' field", day),
				nil,
			)
		}
		if _, hasClosed := dayData["closed"]; !hasClosed {
			return errors.BadRequest(
				fmt.Sprintf("Operating hours for '%s' must include 'closed' field", day),
				nil,
			)
		}
	}

	return nil
}

// ValidateCoordinates validates latitude and longitude
func (v *StoreValidator) ValidateCoordinates(lat, lng float64) error {
	if lat < -90 || lat > 90 {
		return errors.BadRequest(
			"Latitude must be between -90 and 90",
			nil,
		)
	}
	if lng < -180 || lng > 180 {
		return errors.BadRequest(
			"Longitude must be between -180 and 180",
			nil,
		)
	}
	return nil
}
