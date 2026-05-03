package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/offers/models"
	"gorm.io/gorm"
)

type OfferCouponRepository interface {
	Create(ctx context.Context, coupon *models.OfferCoupon) error
	CreateWithTx(ctx context.Context, tx *gorm.DB, coupon *models.OfferCoupon) error
	ExistsByCodeAndStoreID(ctx context.Context, storeID uuid.UUID, code string) (bool, error)
	GetByCodeAndStoreID(ctx context.Context, storeID uuid.UUID, code string) (*models.OfferCoupon, error)
}

type GORMOfferCouponRepository struct {
	db *gorm.DB
}

func NewOfferCouponRepository(db *gorm.DB) OfferCouponRepository {
	return &GORMOfferCouponRepository{db: db}
}

func (r *GORMOfferCouponRepository) Create(ctx context.Context, coupon *models.OfferCoupon) error {
	return r.db.WithContext(ctx).Create(coupon).Error
}

func (r *GORMOfferCouponRepository) CreateWithTx(ctx context.Context, tx *gorm.DB, coupon *models.OfferCoupon) error {
	return tx.WithContext(ctx).Create(coupon).Error
}

func (r *GORMOfferCouponRepository) ExistsByCodeAndStoreID(ctx context.Context, storeID uuid.UUID, code string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.OfferCoupon{}).
		Joins("JOIN offers ON offers.id = offer_coupons.offer_id").
		Where("offer_coupons.code = ? AND offers.store_id = ?", code, storeID).
		Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *GORMOfferCouponRepository) GetByCodeAndStoreID(ctx context.Context, storeID uuid.UUID, code string) (*models.OfferCoupon, error) {
	coupon := &models.OfferCoupon{}
	err := r.db.WithContext(ctx).
		Preload("Offer").
		Joins("JOIN offers ON offers.id = offer_coupons.offer_id").
		Where("offer_coupons.code = ? AND offers.store_id = ?", code, storeID).
		First(coupon).Error
	if err != nil {
		return nil, err
	}
	return coupon, nil
}
