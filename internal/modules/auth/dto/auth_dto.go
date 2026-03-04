package dto

import (
	"github.com/robaa12/goorder-backend/internal/modules/user/models"
)

// RegisterRequest represents the registration request payload
type RegisterRequest struct {
	Email     string              `json:"email" validate:"required,email"`
	Password  string              `json:"password" validate:"required,min=8"`
	FirstName string              `json:"first_name" validate:"required,min=2,max=100"`
	LastName  string              `json:"last_name" validate:"required,min=2,max=100"`
	Phone     string              `json:"phone,omitempty" validate:"omitempty,e164"`
	Role      usermodels.UserRole `json:"role" validate:"required,oneof=customer store_owner driver"`
	Language  string              `json:"language,omitempty" validate:"omitempty,oneof=en ar"`
}

// LoginRequest represents the login request payload
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// OAuthLoginRequest represents OAuth login request payload
type OAuthLoginRequest struct {
	Provider    string              `json:"provider" validate:"required,oneof=google facebook"`
	AccessToken string              `json:"access_token" validate:"required"`
	ProviderID  string              `json:"provider_id" validate:"required"`
	Email       string              `json:"email" validate:"required,email"`
	FirstName   string              `json:"first_name" validate:"required"`
	LastName    string              `json:"last_name" validate:"required"`
	Avatar      string              `json:"avatar,omitempty"`
	Role        usermodels.UserRole `json:"role" validate:"required,oneof=customer store_owner driver"`
}

// RefreshTokenRequest represents refresh token request payload
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// ForgotPasswordRequest represents forgot password request payload
type ForgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}

// ResetPasswordRequest represents reset password request payload
type ResetPasswordRequest struct {
	Token       string `json:"token" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=8"`
}

// ChangePasswordRequest represents change password request payload
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=8"`
}

// UpdateProfileRequest represents update profile request payload
type UpdateProfileRequest struct {
	FirstName   *string `json:"first_name,omitempty" validate:"omitempty,min=2,max=100"`
	LastName    *string `json:"last_name,omitempty" validate:"omitempty,min=2,max=100"`
	Phone       *string `json:"phone,omitempty" validate:"omitempty,e164"`
	Avatar      *string `json:"avatar,omitempty" validate:"omitempty,url"`
	DateOfBirth *string `json:"date_of_birth,omitempty"`
	Gender      *string `json:"gender,omitempty" validate:"omitempty,oneof=male female other"`
	Language    *string `json:"language,omitempty" validate:"omitempty,oneof=en ar"`
}

// UpdateAddressRequest represents update address request payload
type UpdateAddressRequest struct {
	Street     *string  `json:"street,omitempty"`
	City       *string  `json:"city,omitempty"`
	State      *string  `json:"state,omitempty"`
	PostalCode *string  `json:"postal_code,omitempty"`
	Country    *string  `json:"country,omitempty"`
	Latitude   *float64 `json:"latitude,omitempty" validate:"omitempty,latitude"`
	Longitude  *float64 `json:"longitude,omitempty" validate:"omitempty,longitude"`
}

// VerifyEmailRequest represents email verification request payload
type VerifyEmailRequest struct {
	Token string `json:"token" validate:"required"`
}

// VerifyPhoneRequest represents phone verification request payload
type VerifyPhoneRequest struct {
	Code string `json:"code" validate:"required,len=6"`
}

// UpdateFCMTokenRequest represents FCM token update request payload
type UpdateFCMTokenRequest struct {
	FCMToken string `json:"fcm_token" validate:"required"`
}

// AuthResponse represents the authentication response
type AuthResponse struct {
	AccessToken  string                 `json:"access_token"`
	RefreshToken string                 `json:"refresh_token"`
	TokenType    string                 `json:"token_type"`
	ExpiresIn    int64                  `json:"expires_in"`
	User         *usermodels.PublicUser `json:"user"`
}

// TokenResponse represents token refresh response
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
}

// MessageResponse represents a simple message response
type MessageResponse struct {
	Message string `json:"message"`
}

// OAuthCallbackRequest represents the query parameters sent by the OAuth provider on callback
type OAuthCallbackRequest struct {
	Code  string `query:"code" validate:"required"`
	State string `query:"state" validate:"required"`
}

// OAuthLinkRequest is used to link an OAuth provider to an already-authenticated account
type OAuthLinkRequest struct {
	Provider string `json:"provider" validate:"required,oneof=google facebook"`
	Code     string `json:"code" validate:"required"`
}
