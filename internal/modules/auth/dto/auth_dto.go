package dto

import (
	"time"

	"github.com/google/uuid"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
)

// RegisterRequest represents the registration request payload.
// Role is intentionally absent — registrations always create a customer account.
type RegisterRequest struct {
	Email     string `json:"email" validate:"required,email" example:"ahmed.hassan@example.com"`
	Password  string `json:"password" validate:"required,min=8" example:"SecurePassword123"`
	FirstName string `json:"first_name" validate:"required,min=2,max=100" example:"Ahmed"`
	LastName  string `json:"last_name" validate:"required,min=2,max=100" example:"Hassan"`
	Phone     string `json:"phone,omitempty" validate:"omitempty,e164" example:"+201001234567"`
	Language  string `json:"language,omitempty" validate:"omitempty,oneof=en ar" example:"ar"`
}

// LoginRequest represents the login request payload
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email" example:"ahmed.hassan@example.com"`
	Password string `json:"password" validate:"required" example:"SecurePassword123"`
}

// RefreshTokenRequest represents refresh token request payload
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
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
	CurrentPassword string `json:"current_password" validate:"required" example:"OldPassword123"`
	NewPassword     string `json:"new_password" validate:"required,min=8" example:"NewSecurePassword456"`
}

// UpdateProfileRequest represents update profile request payload
type UpdateProfileRequest struct {
	FirstName   *string `json:"first_name,omitempty" validate:"omitempty,min=2,max=100" example:"Ahmed"`
	LastName    *string `json:"last_name,omitempty" validate:"omitempty,min=2,max=100" example:"Hassan"`
	Phone       *string `json:"phone,omitempty" validate:"omitempty,e164" example:"+201001234567"`
	Avatar      *string `json:"avatar,omitempty" validate:"omitempty,url" example:"https://s3.amazonaws.com/avatars/user123.jpg"`
	DateOfBirth *string `json:"date_of_birth,omitempty" validate:"omitempty,datetime=2006-01-02" example:"1990-05-15"`
	Gender      *string `json:"gender,omitempty" validate:"omitempty,oneof=male female other" example:"male"`
	Language    *string `json:"language,omitempty" validate:"omitempty,oneof=en ar" example:"ar"`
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
	RefreshToken string                 `json:"refresh_token,omitempty"`
	TokenType    string                 `json:"token_type"`
	ExpiresIn    int64                  `json:"expires_in"`
	User         *usermodels.PublicUser `json:"user"`
}

// TokenResponse represents token refresh response
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token,omitempty"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
}

// ProfileResponse is a type alias for PublicUser, used by swagger annotations.
type ProfileResponse = usermodels.PublicUser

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
	Provider string `json:"provider" validate:"required,oneof=google facebook" example:"google"`
	Code     string `json:"code" validate:"required" example:"4/0AX4XfWj..."`
}

// SessionMetadata holds device/client info extracted from the HTTP request
type SessionMetadata struct {
	IPAddress  string
	UserAgent  string
	ClientType string // "web", "mobile", "unknown"
}

// SessionResponse represents a single session in API responses
type SessionResponse struct {
	ID         uuid.UUID `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	IPAddress  string    `json:"ip_address" example:"192.168.1.1"`
	UserAgent  string    `json:"user_agent" example:"Mozilla/5.0"`
	ClientType string    `json:"client_type" example:"web"`
	LastUsedAt time.Time `json:"last_used_at"`
	CreatedAt  time.Time `json:"created_at"`
	IsCurrent  bool      `json:"is_current" example:"true"`
}

// SessionListResponse wraps a list of sessions
type SessionListResponse struct {
	Sessions []SessionResponse `json:"sessions"`
}
