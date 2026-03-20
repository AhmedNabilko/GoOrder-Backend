package dto

import "github.com/robaa12/goorder-backend/internal/modules/driver/models"

// UpdateStatusRequest is the request body for PATCH /api/v1/driver/status.
type UpdateStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=online offline" example:"online" enums:"online,offline"`
}

// ToAvailabilityStatus converts the validated string to the model enum.
func (r *UpdateStatusRequest) ToAvailabilityStatus() models.AvailabilityStatus {
	return models.AvailabilityStatus(r.Status)
}

// StatusResponse is the response payload for status toggle endpoints.
type StatusResponse struct {
	Status string `json:"status" example:"online"`
}
