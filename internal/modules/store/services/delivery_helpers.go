package services

import (
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/store/models"
)

// applyDeliverySettingsToStore applies delivery settings to the given store according to the
// hasDelivery flag and provided values. If requireAllWhenHas is true then when hasDelivery is
// true all three values must be non-nil and valid.
func (s *storeServiceBase) applyDeliverySettingsToStore(store *models.Store, hasDelivery *bool, deliveryFee *float64, minimumOrder *float64, estimatedDeliveryTimeMinutes *int) error {
	if hasDelivery != nil {

		if !*hasDelivery {
			store.HasDelivery = false
			store.DeliveryFee = nil
			store.MinimumOrder = nil
			store.EstimatedDeliveryTime = nil
			return nil
		}

		// hasDelivery == true
		if *hasDelivery {
			if deliveryFee == nil || minimumOrder == nil || estimatedDeliveryTimeMinutes == nil {
				return errors.BadRequest("When has_delivery=true, delivery_fee, minimum_order and estimated_delivery_time_minutes must be provided", nil)
			}
		}

		// If any provided, validate ranges
		if deliveryFee != nil && *deliveryFee < 0 {
			return errors.BadRequest("delivery_fee must be >= 0", nil)
		}
		if minimumOrder != nil && *minimumOrder < 0 {
			return errors.BadRequest("minimum_order must be >= 0", nil)
		}
		if estimatedDeliveryTimeMinutes != nil && *estimatedDeliveryTimeMinutes <= 0 {
			return errors.BadRequest("estimated_delivery_time_minutes must be > 0", nil)
		}

		store.HasDelivery = true
		store.DeliveryFee = deliveryFee
		store.MinimumOrder = minimumOrder
		store.EstimatedDeliveryTime = estimatedDeliveryTimeMinutes
		return nil
	}

	return errors.BadRequest("has_delivery must be provided", nil)
}
