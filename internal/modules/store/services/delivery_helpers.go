package services

import (
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/store/models"
)

// applyDeliverySettingsToStore applies delivery settings to the given store according to the
// hasDelivery flag and provided values. If requireAllWhenHas is true then when hasDelivery is
// true all three values must be non-nil and valid.
func (s *storeServiceBase) applyDeliverySettingsToStore(store *models.Store, hasDelivery *bool, deliveryFee *float64, minimumOrder *float64, estimatedDeliveryTimeMinutes *int) error {
	// If has_delivery is explicitly set to false, clear all delivery settings
	if hasDelivery != nil && !*hasDelivery {
		store.HasDelivery = false
		store.DeliveryFee = nil
		store.MinimumOrder = nil
		store.EstimatedDeliveryTime = nil
		return nil
	}

	// If has_delivery is explicitly true, all three delivery fields must be provided
	if hasDelivery != nil && *hasDelivery {
		if deliveryFee == nil || minimumOrder == nil || estimatedDeliveryTimeMinutes == nil {
			return errors.BadRequest("When has_delivery=true, delivery_fee, minimum_order and estimated_delivery_time_minutes must be provided", nil)
		}
		// Validate ranges
		if *deliveryFee < 0 {
			return errors.BadRequest("delivery_fee must be >= 0", nil)
		}
		if *minimumOrder < 0 {
			return errors.BadRequest("minimum_order must be >= 0", nil)
		}
		if *estimatedDeliveryTimeMinutes <= 0 {
			return errors.BadRequest("estimated_delivery_time_minutes must be > 0", nil)
		}
		store.HasDelivery = true
		store.DeliveryFee = deliveryFee
		store.MinimumOrder = minimumOrder
		store.EstimatedDeliveryTime = estimatedDeliveryTimeMinutes
		return nil
	}

	// If has_delivery is not provided, allow partial updates to individual delivery fields
	// (for existing stores that have delivery enabled)
	if deliveryFee != nil {
		if *deliveryFee < 0 {
			return errors.BadRequest("delivery_fee must be >= 0", nil)
		}
		store.DeliveryFee = deliveryFee
	}
	if minimumOrder != nil {
		if *minimumOrder < 0 {
			return errors.BadRequest("minimum_order must be >= 0", nil)
		}
		store.MinimumOrder = minimumOrder
	}
	if estimatedDeliveryTimeMinutes != nil {
		if *estimatedDeliveryTimeMinutes <= 0 {
			return errors.BadRequest("estimated_delivery_time_minutes must be > 0", nil)
		}
		store.EstimatedDeliveryTime = estimatedDeliveryTimeMinutes
	}

	return nil
}
