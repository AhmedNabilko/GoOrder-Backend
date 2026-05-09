package dto

import (
	"time"

	"github.com/google/uuid"

	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
)

type UpdateProfileRequest struct {
	FirstName    *string  `json:"first_name,omitempty" form:"first_name" validate:"omitempty,min=2,max=100" example:"Ahmed"`
	LastName     *string  `json:"last_name,omitempty" form:"last_name" validate:"omitempty,min=2,max=100" example:"Hassan"`
	Phone        *string  `json:"phone,omitempty" form:"phone" validate:"omitempty,e164" example:"+201001234567"`
	DateOfBirth  *string  `json:"date_of_birth,omitempty" form:"date_of_birth" validate:"omitempty,datetime=2006-01-02" example:"1990-05-15"`
	Gender       *string  `json:"gender,omitempty" form:"gender" validate:"omitempty,oneof=male female" example:"male"`
	Language     *string  `json:"language,omitempty" form:"language" validate:"omitempty,oneof=en ar" example:"ar"`
	Street       *string  `json:"street,omitempty" form:"street" validate:"omitempty,max=255" example:"123 Main St"`
	City         *string  `json:"city,omitempty" form:"city" validate:"omitempty,max=100" example:"Cairo"`
	State        *string  `json:"state,omitempty" form:"state" validate:"omitempty,max=100" example:"Cairo Governorate"`
	PostalCode   *string  `json:"postal_code,omitempty" form:"postal_code" validate:"omitempty,max=20" example:"11511"`
	Country      *string  `json:"country,omitempty" form:"country" validate:"omitempty,max=100" example:"Egypt"`
	Latitude     *float64 `json:"latitude,omitempty" form:"latitude" validate:"omitempty,min=-90,max=90" example:"30.0444"`
	Longitude    *float64 `json:"longitude,omitempty" form:"longitude" validate:"omitempty,min=-180,max=180" example:"31.2357"`
	RemoveAvatar bool     `json:"remove_avatar,omitempty" form:"remove_avatar" example:"false"`
}

type UserResponse struct {
	ID               uuid.UUID  `json:"id"`
	Email            string     `json:"email"`
	FirstName        string     `json:"first_name"`
	LastName         string     `json:"last_name"`
	Phone            string     `json:"phone,omitempty"`
	Role             string     `json:"role"`
	Status           string     `json:"status"`
	EmailVerified    bool       `json:"email_verified"`
	Avatar           *string    `json:"avatar,omitempty"`
	Language         string     `json:"language"`
	ProfileCompleted *bool      `json:"profile_completed,omitempty"` // Only for drivers
	WalletID         *uuid.UUID `json:"wallet_id,omitempty"`         // Populated in admin list
	CreatedAt        time.Time  `json:"created_at"`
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

type UserListQueryRequest struct {
	Page             int    `query:"page" validate:"omitempty,min=1" example:"1"`
	Limit            int    `query:"limit" validate:"omitempty,min=1,max=100" example:"20"`
	Search           string `query:"search" validate:"omitempty,max=100" example:"ahmed"`
	Email            string `query:"email" validate:"omitempty,max=100" example:"ahmed@example.com"`
	Phone            string `query:"phone" validate:"omitempty,max=20" example:"+201001234567"`
	Name             string `query:"name" validate:"omitempty,max=100" example:"Ahmed Hassan"`
	Role             string `query:"role" validate:"omitempty,oneof=customer store_owner driver admin" example:"customer"`
	Status           string `query:"status" validate:"omitempty,oneof=active inactive suspended pending" example:"active"`
	ProfileCompleted *bool  `query:"profile_completed" validate:"omitempty" example:"true"`
	SortBy           string `query:"sort_by" validate:"omitempty,oneof=created_at email first_name role status" example:"created_at"`
	SortDir          string `query:"sort_dir" validate:"omitempty,oneof=asc desc ASC DESC" example:"desc"`
}

type PaginatedUserResponse struct {
	Metadata PaginationMeta `json:"metadata"`
	Users    []UserResponse `json:"users"`
}

type PaginationMeta struct {
	CurrentPage int   `json:"current_page"`
	PageSize    int   `json:"page_size"`
	TotalItems  int64 `json:"total_items"`
	TotalPages  int   `json:"total_pages"`
	HasNext     bool  `json:"has_next"`
	HasPrevious bool  `json:"has_previous"`
}
