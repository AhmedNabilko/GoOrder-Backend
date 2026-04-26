package dto

import "time"

// ActivateOfferRequest represents optional parameters for activating an offer
type ActivateOfferRequest struct {
	StartAt *time.Time `json:"start_at,omitempty"`
}
