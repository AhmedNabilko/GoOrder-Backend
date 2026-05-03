package service

import (
	"context"

	"github.com/robaa12/goorder-backend/internal/modules/offers/dto"
	"github.com/robaa12/goorder-backend/internal/modules/offers/models"
	"gorm.io/gorm"
)

type OfferTypeHandler interface {
	Type() models.OfferType
	Validate(ctx context.Context, req *dto.CreateOfferRequest) error
	Persist(ctx context.Context, tx *gorm.DB, req *dto.CreateOfferRequest, offer *models.Offer) error
}
