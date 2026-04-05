package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/promotions/models"
	"gorm.io/gorm"
)

// VoucherRepository handles database operations for voucher codes
type VoucherRepository interface {
	Create(ctx context.Context, voucher *models.VoucherCode) error
	CreateBatch(ctx context.Context, vouchers []models.VoucherCode) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.VoucherCode, error)
	GetByCode(ctx context.Context, campaignID uuid.UUID, normalizedCode string) (*models.VoucherCode, error)
	GetByCampaignID(ctx context.Context, campaignID uuid.UUID) ([]models.VoucherCode, error)
	GetByCustomerID(ctx context.Context, customerID uuid.UUID) ([]models.VoucherCode, error)
	Update(ctx context.Context, voucher *models.VoucherCode) error
	IncrementRedemptionCount(ctx context.Context, id uuid.UUID) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status models.VoucherCodeStatus) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type voucherRepository struct {
	db *gorm.DB
}

func NewVoucherRepository(db *gorm.DB) VoucherRepository {
	return &voucherRepository{db: db}
}

func (r *voucherRepository) Create(ctx context.Context, voucher *models.VoucherCode) error {
	return r.db.WithContext(ctx).Create(voucher).Error
}

func (r *voucherRepository) CreateBatch(ctx context.Context, vouchers []models.VoucherCode) error {
	if len(vouchers) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&vouchers).Error
}

func (r *voucherRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.VoucherCode, error) {
	var voucher models.VoucherCode
	err := r.db.WithContext(ctx).
		Where("id = ?", id).
		Where("deleted_at IS NULL").
		First(&voucher).Error
	if err != nil {
		return nil, err
	}
	return &voucher, nil
}

func (r *voucherRepository) GetByCode(ctx context.Context, campaignID uuid.UUID, normalizedCode string) (*models.VoucherCode, error) {
	var voucher models.VoucherCode
	err := r.db.WithContext(ctx).
		Where("campaign_id = ?", campaignID).
		Where("code_normalized = ?", normalizedCode).
		Where("deleted_at IS NULL").
		First(&voucher).Error
	if err != nil {
		return nil, err
	}
	return &voucher, nil
}

func (r *voucherRepository) GetByCampaignID(ctx context.Context, campaignID uuid.UUID) ([]models.VoucherCode, error) {
	var vouchers []models.VoucherCode
	err := r.db.WithContext(ctx).
		Where("campaign_id = ?", campaignID).
		Where("deleted_at IS NULL").
		Find(&vouchers).Error
	if err != nil {
		return nil, err
	}
	return vouchers, nil
}

func (r *voucherRepository) GetByCustomerID(ctx context.Context, customerID uuid.UUID) ([]models.VoucherCode, error) {
	var vouchers []models.VoucherCode
	err := r.db.WithContext(ctx).
		Where("assigned_customer_id = ?", customerID).
		Where("deleted_at IS NULL").
		Find(&vouchers).Error
	if err != nil {
		return nil, err
	}
	return vouchers, nil
}

func (r *voucherRepository) Update(ctx context.Context, voucher *models.VoucherCode) error {
	return r.db.WithContext(ctx).Save(voucher).Error
}

func (r *voucherRepository) IncrementRedemptionCount(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).
		Model(&models.VoucherCode{}).
		Where("id = ?", id).
		UpdateColumn("redeemed_count", gorm.Expr("redeemed_count + ?", 1)).
		Error
}

func (r *voucherRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status models.VoucherCodeStatus) error {
	return r.db.WithContext(ctx).
		Model(&models.VoucherCode{}).
		Where("id = ?", id).
		Update("status", status).
		Error
}

func (r *voucherRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.VoucherCode{}, id).Error
}
