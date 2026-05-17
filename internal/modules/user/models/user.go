package usermodels

import (
	"time"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/models"
)

// UserRole represents the role of a user in the system
type UserRole string

const (
	RoleCustomer   UserRole = "customer"
	RoleStoreOwner UserRole = "store_owner"
	RoleDriver     UserRole = "driver"
	RoleAdmin      UserRole = "admin"
)

// UserStatus represents the status of a user account
type UserStatus string

const (
	StatusActive    UserStatus = "active"
	StatusInactive  UserStatus = "inactive"
	StatusSuspended UserStatus = "suspended"
	StatusPending   UserStatus = "pending"
)

// AuthProvider represents the authentication provider
type AuthProvider string

const (
	ProviderLocal    AuthProvider = "local"
	ProviderGoogle   AuthProvider = "google"
	ProviderFacebook AuthProvider = "facebook"
	ProviderApple    AuthProvider = "apple"
)

// User represents a user in the system
type User struct {
	models.BaseModel

	// Basic Information
	Email        string `gorm:"uniqueIndex;not null;size:255" json:"email"`
	Phone        string `gorm:"uniqueIndex;size:20;not null" json:"phone"`
	PasswordHash string `gorm:"not null;size:255" json:"-"`
	FirstName    string `gorm:"not null;size:100" json:"first_name"`
	LastName     string `gorm:"not null;size:100" json:"last_name"`

	// Role and Status
	Role   UserRole   `gorm:"type:varchar(20);not null;index" json:"role"`
	Status UserStatus `gorm:"type:varchar(20);not null;default:'pending'" json:"status"`

	// Authentication
	Provider      AuthProvider `gorm:"type:varchar(20);not null;default:'local'" json:"provider"`
	ProviderID    *string      `gorm:"size:255" json:"-"`
	EmailVerified bool         `gorm:"not null;default:false" json:"email_verified"`
	PhoneVerified bool         `gorm:"not null;default:false" json:"phone_verified"`

	// Profile
	Avatar      *string    `gorm:"size:500" json:"avatar,omitempty"`
	DateOfBirth *time.Time `json:"date_of_birth,omitempty"`
	Gender      *string    `gorm:"size:10" json:"gender,omitempty"`

	// Address (for customers and drivers)
	Street     *string  `gorm:"size:255" json:"street,omitempty"`
	City       *string  `gorm:"size:100" json:"city,omitempty"`
	State      *string  `gorm:"size:100" json:"state,omitempty"`
	PostalCode *string  `gorm:"size:20" json:"postal_code,omitempty"`
	Country    *string  `gorm:"size:100" json:"country,omitempty"`
	Latitude   *float64 `json:"latitude,omitempty"`
	Longitude  *float64 `json:"longitude,omitempty"`

	// Additional Settings
	Language string `gorm:"size:10;not null;default:'en'" json:"language"`

	// Security
	LastLoginAt  *time.Time `json:"last_login_at,omitempty"`
	TokenVersion int        `gorm:"not null;default:1" json:"-"` // Incremented on role change to invalidate old tokens
	WalletID     *uuid.UUID `gorm:"column:wallet_id;->;-:migration" json:"-"`

	// Timestamps are inherited from BaseModel (CreatedAt, UpdatedAt, DeletedAt)
}

// TableName specifies the table name for the User model
func (User) TableName() string {
	return "users"
}

// IsActive checks if the user account is active
func (u *User) IsActive() bool {
	return u.Status == StatusActive
}

// IsVerified checks if the user has verified their email
func (u *User) IsVerified() bool {
	return u.EmailVerified
}

// FullName returns the user's full name
func (u *User) FullName() string {
	return u.FirstName + " " + u.LastName
}

// HasRole checks if the user has a specific role
func (u *User) HasRole(role UserRole) bool {
	return u.Role == role
}

// IsCustomer checks if the user is a customer
func (u *User) IsCustomer() bool {
	return u.Role == RoleCustomer
}

// IsStoreOwner checks if the user is a store owner
func (u *User) IsStoreOwner() bool {
	return u.Role == RoleStoreOwner
}

// IsDriver checks if the user is a driver
func (u *User) IsDriver() bool {
	return u.Role == RoleDriver
}

// IsAdmin checks if the user is an admin
func (u *User) IsAdmin() bool {
	return u.Role == RoleAdmin
}

// PublicUser represents a sanitized user object for public responses
type PublicUser struct {
	ID            uuid.UUID    `json:"id" example:"f47ac10b-58cc-4372-a567-0e02b2c3d479"`
	Email         string       `json:"email" example:"driver@example.com"`
	Phone         string       `json:"phone,omitempty" example:"+1234567890"`
	FirstName     string       `json:"first_name" example:"John"`
	LastName      string       `json:"last_name" example:"Doe"`
	Role          UserRole     `json:"role" example:"driver"`
	Status        UserStatus   `json:"status" example:"active"`
	Provider      AuthProvider `json:"provider" example:"local"`
	Avatar        *string      `json:"avatar,omitempty" example:"https://cdn.example.com/profiles/avatar.jpg"`
	EmailVerified bool         `json:"email_verified" example:"true"`
	PhoneVerified bool         `json:"phone_verified" example:"false"`
	DateOfBirth   *time.Time   `json:"date_of_birth,omitempty" example:"1990-05-15T00:00:00Z"`
	Gender        *string      `json:"gender,omitempty" example:"male"`
	Street        *string      `json:"street,omitempty" example:"123 Main St"`
	City          *string      `json:"city,omitempty" example:"Cairo"`
	State         *string      `json:"state,omitempty" example:"Cairo Governorate"`
	PostalCode    *string      `json:"postal_code,omitempty" example:"11511"`
	Country       *string      `json:"country,omitempty" example:"Egypt"`
	Latitude      *float64     `json:"latitude,omitempty" example:"30.0444"`
	Longitude     *float64     `json:"longitude,omitempty" example:"31.2357"`
	Language      string       `json:"language" example:"en"`
	LastLoginAt   *time.Time   `json:"last_login_at,omitempty" example:"2026-03-29T08:00:00Z"`
	CreatedAt     time.Time    `json:"created_at" example:"2026-03-15T10:30:00Z"`
	UpdatedAt     time.Time    `json:"updated_at" example:"2026-03-29T10:30:00Z"`
}

// ToPublic converts a User to a PublicUser (removes sensitive data)
func (u *User) ToPublic() *PublicUser {
	return &PublicUser{
		ID:            u.ID,
		Email:         u.Email,
		Phone:         u.Phone,
		FirstName:     u.FirstName,
		LastName:      u.LastName,
		Role:          u.Role,
		Status:        u.Status,
		Provider:      u.Provider,
		Avatar:        u.Avatar,
		EmailVerified: u.EmailVerified,
		PhoneVerified: u.PhoneVerified,
		DateOfBirth:   u.DateOfBirth,
		Gender:        u.Gender,
		Street:        u.Street,
		City:          u.City,
		State:         u.State,
		PostalCode:    u.PostalCode,
		Country:       u.Country,
		Latitude:      u.Latitude,
		Longitude:     u.Longitude,
		Language:      u.Language,
		LastLoginAt:   u.LastLoginAt,
		CreatedAt:     u.CreatedAt,
		UpdatedAt:     u.UpdatedAt,
	}
}
