package dto

import (
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
)

type RegisterRequest struct {
	Email     string `json:"email,omitempty" validate:"required_without=Phone,omitempty,email" example:"driver@example.com"`
	Phone     string `json:"phone,omitempty" validate:"required_without=Email,omitempty,e164" example:"+201001234567"`
	Password  string `json:"password" validate:"required,min=8" example:"Driver@123"`
	FirstName string `json:"first_name" validate:"required,min=2,max=100" example:"John"`
	LastName  string `json:"last_name" validate:"required,min=2,max=100" example:"Doe"`
	Language  string `json:"language,omitempty" validate:"omitempty,oneof=en ar" example:"en"`
}

type RegisterResponse struct {
	Message string                           `json:"message" example:"Driver registered successfully"`
	User    *usermodels.PublicUser           `json:"user,omitempty"`
}
