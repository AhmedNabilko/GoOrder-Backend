package dto

type UpdateOfferStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=inactive" example:"inactive"`
}
