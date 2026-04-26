package dto

import (
	"time"

	"github.com/google/uuid"
	offermodels "github.com/robaa12/goorder-backend/internal/modules/offers/models"
)

// ListOffersRequest holds query parameters for listing offers
type ListOffersRequest struct {
	Search       string                    `query:"search"`
	StoreID      *uuid.UUID                `query:"store_id"`
	Type         *offermodels.OfferType    `query:"type"`
	Status       *offermodels.OfferStatus  `query:"status"`
	DiscountType *offermodels.DiscountType `query:"discount_type"`

	StartAtFrom *time.Time `query:"start_at_from"`
	StartAtTo   *time.Time `query:"start_at_to"`
	EndAtFrom   *time.Time `query:"end_at_from"`
	EndAtTo     *time.Time `query:"end_at_to"`

	Limit  int `query:"limit"`
	Offset int `query:"offset"`
}
