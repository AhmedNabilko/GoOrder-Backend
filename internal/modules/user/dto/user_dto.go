package dto

import (
	"time"

	"github.com/google/uuid"

	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
)

type UpdateProfileRequest struct {
	FirstName   *string `json:"first_name,omitempty" validate:"omitempty,min=2,max=100" example:"Ahmed"`
	LastName    *string `json:"last_name,omitempty" validate:"omitempty,min=2,max=100" example:"Hassan"`
	Phone       *string `json:"phone,omitempty" validate:"omitempty,e164" example:"+201001234567"`
	Avatar      *string `json:"avatar,omitempty" validate:"omitempty,url" example:"https://s3.amazonaws.com/avatars/user123.jpg"`
	DateOfBirth *string `json:"date_of_birth,omitempty" validate:"omitempty,datetime=2006-01-02" example:"1990-05-15"`
	Gender      *string `json:"gender,omitempty" validate:"omitempty,oneof=male female other" example:"male"`
	Language    *string `json:"language,omitempty" validate:"omitempty,oneof=en ar" example:"ar"`
}

type UserResponse struct {
	ID            uuid.UUID `json:"id"`
	Email         string    `json:"email"`
	FirstName     string    `json:"first_name"`
	LastName      string    `json:"last_name"`
	Phone         *string   `json:"phone,omitempty"`
	Role          string    `json:"role"`
	Status        string    `json:"status"`
	EmailVerified bool      `json:"email_verified"`
	Avatar        *string   `json:"avatar,omitempty"`
	Language      string    `json:"language"`
	CreatedAt     time.Time `json:"created_at"`
}

type UpgradeRoleRequest struct {
	Role usermodels.UserRole `json:"role" validate:"required,oneof=driver store_owner" example:"driver"`
}

type RoleUpgradeResponse struct {
	AccessToken  string                 `json:"access_token"`
	RefreshToken string                 `json:"refresh_token"`
	TokenType    string                 `json:"token_type"`
	ExpiresIn    int64                  `json:"expires_in"`
	User         *usermodels.PublicUser `json:"user"`
}
