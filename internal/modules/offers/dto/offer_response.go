package dto

import (
	"time"

	"github.com/google/uuid"
)

// BundleProductResponse describes a product inside a bundle
type BundleProductResponse struct {
	ProductID   uuid.UUID `json:"product_id"`
	ProductName string    `json:"product_name"`
	Quantity    int       `json:"quantity"`
}

// OfferResponse is the public representation of an offer
type OfferResponse struct {
	ID           uuid.UUID  `json:"id"`
	StoreID      uuid.UUID  `json:"store_id"`
	StoreName    string     `json:"store_name"`
	Type         string     `json:"type"`
	Status       string     `json:"status"`
	DiscountType string     `json:"discount_type"`
	Value        *float64   `json:"value,omitempty"`
	StartAt      time.Time  `json:"start_at"`
	EndAt        *time.Time `json:"end_at,omitempty"`
	MaxOfUsages  *int       `json:"max_of_usages,omitempty"`
	MaxPerUser   *int       `json:"max_per_user,omitempty"`

	// Translated fields resolved to preferred lang
	Name        string `json:"name"`
	Description string `json:"description"`
}

// OfferDetailResponse contains detailed offer info returned by GET /offers/{offer_id}
type OfferDetailResponse struct {
	ID             uuid.UUID               `json:"id"`
	StoreID        uuid.UUID               `json:"store_id"`
	StoreName      string                  `json:"store_name"`
	Type           string                  `json:"type"`
	Status         string                  `json:"status"`
	DiscountType   string                  `json:"discount_type"`
	Value          *float64                `json:"value,omitempty"`
	StartAt        time.Time               `json:"start_at"`
	EndAt          *time.Time              `json:"end_at,omitempty"`
	MaxOfUsages    *int                    `json:"max_of_usages,omitempty"`
	MaxPerUser     *int                    `json:"max_per_user,omitempty"`
	Name           string                  `json:"name"`
	Description    string                  `json:"description"`
	BundleProducts []BundleProductResponse `json:"bundle_products,omitempty"`
}
