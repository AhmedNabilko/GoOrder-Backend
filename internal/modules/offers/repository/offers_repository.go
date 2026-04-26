package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/database"
	offermodels "github.com/robaa12/goorder-backend/internal/modules/offers/models"
	storemodels "github.com/robaa12/goorder-backend/internal/modules/store/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type OffersRepository interface {
	CouponExistsForStore(ctx context.Context, storeID uuid.UUID, code string) (bool, error)
	CouponExistsForStoreExcept(ctx context.Context, storeID uuid.UUID, code string, exceptOfferID uuid.UUID) (bool, error)
	StoreExists(ctx context.Context, storeID uuid.UUID) (bool, error)
	// StoreOwnedBy checks whether the given store is owned by the provided owner id
	StoreOwnedBy(ctx context.Context, storeID, ownerID uuid.UUID) (bool, error)
	GetByID(ctx context.Context, id uuid.UUID) (*offermodels.Offer, error)
	UpdateOfferWithRelations(ctx context.Context, offer *offermodels.Offer, translations []offermodels.OfferTranslation, coupon *offermodels.Coupon, bundle *offermodels.Bundle, bundleProducts []offermodels.BundleProduct) error
	DeactivateOffer(ctx context.Context, id uuid.UUID) error
	// DeleteOffer performs a soft-delete of the offer and its related records
	DeleteOffer(ctx context.Context, id uuid.UUID) error
	// ActivateOffer sets offer status to active and updates start_at
	ActivateOffer(ctx context.Context, offerID uuid.UUID, startAt time.Time) error
	CreateOfferWithRelations(ctx context.Context, offer *offermodels.Offer, translations []offermodels.OfferTranslation, coupon *offermodels.Coupon, bundle *offermodels.Bundle, bundleProducts []offermodels.BundleProduct) error
}

type gormOffersRepository struct {
	db *gorm.DB
}

func NewGORMOffersRepository(db *gorm.DB) OffersRepository {
	return &gormOffersRepository{db: db}
}

func (r *gormOffersRepository) CouponExistsForStore(ctx context.Context, storeID uuid.UUID, code string) (bool, error) {
	var count int64
	// Use raw SQL to avoid GORM adding implicit soft-delete checks on the coupon model
	// (some legacy tables may not have deleted_at). Count coupons joined to offers
	row := r.db.WithContext(ctx).Raw(
		`SELECT COUNT(1) FROM offers_coupons c
		 JOIN offers o ON o.id = c.offer_id
		 WHERE o.store_id = ? AND c.code = ? AND o.deleted_at IS NULL`,
		storeID, code,
	).Row()
	if err := row.Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *gormOffersRepository) CouponExistsForStoreExcept(ctx context.Context, storeID uuid.UUID, code string, exceptOfferID uuid.UUID) (bool, error) {
	var count int64
	row := r.db.WithContext(ctx).Raw(
		`SELECT COUNT(1) FROM offers_coupons c
		 JOIN offers o ON o.id = c.offer_id
		 WHERE o.store_id = ? AND c.code = ? AND o.deleted_at IS NULL AND o.id != ?`,
		storeID, code, exceptOfferID,
	).Row()
	if err := row.Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *gormOffersRepository) StoreExists(ctx context.Context, storeID uuid.UUID) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&storemodels.Store{}).Where("id = ? AND deleted_at IS NULL", storeID).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *gormOffersRepository) CreateOfferWithRelations(ctx context.Context, offer *offermodels.Offer, translations []offermodels.OfferTranslation, coupon *offermodels.Coupon, bundle *offermodels.Bundle, bundleProducts []offermodels.BundleProduct) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(offer).Error; err != nil {
			return err
		}

		// attach translations
		for i := range translations {
			translations[i].OfferID = offer.ID
		}
		if len(translations) > 0 {
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "offer_id"}, {Name: "field"}, {Name: "lang"}},
				DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at", "deleted_at"}),
			}).Create(&translations).Error; err != nil {
				return err
			}
		}

		if coupon != nil {
			coupon.OfferID = offer.ID
			if err := tx.Create(coupon).Error; err != nil {
				return err
			}
		}
		if bundle != nil {
			bundle.OfferID = offer.ID
			if err := tx.Create(bundle).Error; err != nil {
				return err
			}
			for i := range bundleProducts {
				bundleProducts[i].BundleID = bundle.OfferID // bundle table uses offer id? model uses BundleID field; ensure correct
				// Note: BundleProduct.BundleID maps to offers_bundle_products.bundle_id — we set to bundle.OfferID (bundle has OfferID)
				// but bundle model's ID is generated; ensure we set to bundle.ID if using BaseModel
			}
			// The Bundle model embeds BaseModel so bundle.ID is the bundle primary key; however the join table naming uses BundleID field to reference bundle. Use bundle.ID
			for i := range bundleProducts {
				bundleProducts[i].BundleID = bundle.ID
			}
			if len(bundleProducts) > 0 {
				if err := tx.Create(&bundleProducts).Error; err != nil {
					return err
				}
			}
		}

		return nil
	})
}

func (r *gormOffersRepository) GetByID(ctx context.Context, id uuid.UUID) (*offermodels.Offer, error) {
	var offer offermodels.Offer
	if err := r.db.WithContext(ctx).
		// Preload("Translations").
		// Preload("Coupon").
		// Preload("Bundle").
		// Preload("Bundle.BundleProducts").
		First(&offer, "id = ? AND deleted_at IS NULL", id).Error; err != nil {
		return nil, err
	}
	return &offer, nil
}

func (r *gormOffersRepository) UpdateOfferWithRelations(ctx context.Context, offer *offermodels.Offer, translations []offermodels.OfferTranslation, coupon *offermodels.Coupon, bundle *offermodels.Bundle, bundleProducts []offermodels.BundleProduct) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Save main offer fields
		if err := tx.Save(offer).Error; err != nil {
			return err
		}

		// Upsert translations
		for i := range translations {
			translations[i].OfferID = offer.ID
		}
		if len(translations) > 0 {
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "offer_id"}, {Name: "field"}, {Name: "lang"}},
				DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at", "deleted_at"}),
			}).Create(&translations).Error; err != nil {
				return err
			}
		}

		// Only act on coupon when an explicit coupon struct is provided.
		// Do not delete existing coupon when coupon == nil (preserve existing coupon on partial update).
		if coupon != nil {
			coupon.OfferID = offer.ID
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "offer_id"}},
				DoUpdates: clause.AssignmentColumns([]string{"code", "updated_at", "deleted_at"}),
			}).Create(coupon).Error; err != nil {
				return err
			}
		}

		// Bundles are not modified by UpdateOfferWithRelations as bundle updates
		// are managed separately. Preserve any existing bundle and products.

		return nil
	})
}

func (r *gormOffersRepository) DeactivateOffer(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&offermodels.Offer{}).Where("id = ?", id).Updates(map[string]interface{}{"status": offermodels.OfferStatusDraft}).Error
}

func (r *gormOffersRepository) ActivateOffer(ctx context.Context, offerID uuid.UUID, startAt time.Time) error {
	return r.db.WithContext(ctx).Model(&offermodels.Offer{}).
		Where("id = ? AND deleted_at IS NULL", offerID).
		Updates(map[string]interface{}{"status": offermodels.OfferStatusActive, "start_at": startAt}).Error
}

func (r *gormOffersRepository) StoreOwnedBy(ctx context.Context, storeID, ownerID uuid.UUID) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&storemodels.Store{}).
		Where("id = ? AND owner_id = ? AND deleted_at IS NULL", storeID, ownerID).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *gormOffersRepository) DeleteOffer(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Soft-delete translations
		if err := tx.Where("offer_id = ?", id).Delete(&offermodels.OfferTranslation{}).Error; err != nil {
			return err
		}

		// Soft-delete coupon
		if err := tx.Where("offer_id = ?", id).Delete(&offermodels.Coupon{}).Error; err != nil {
			return err
		}

		// Find bundles for this offer
		var bundles []offermodels.Bundle
		if err := tx.Where("offer_id = ?", id).Find(&bundles).Error; err != nil {
			return err
		}
		var bundleIDs []uuid.UUID
		for _, b := range bundles {
			bundleIDs = append(bundleIDs, b.ID)
		}

		// Soft-delete bundle products
		if len(bundleIDs) > 0 {
			if err := tx.Where("bundle_id IN ?", bundleIDs).Delete(&offermodels.BundleProduct{}).Error; err != nil {
				return err
			}
		}

		// Soft-delete bundles
		if err := tx.Where("offer_id = ?", id).Delete(&offermodels.Bundle{}).Error; err != nil {
			return err
		}

		// Finally soft-delete the offer itself
		if err := tx.Where("id = ?", id).Delete(&offermodels.Offer{}).Error; err != nil {
			return err
		}

		return nil
	})
}

// convenience constructor used by setup in main
func NewDefaultOffersRepository() OffersRepository {
	return NewGORMOffersRepository(database.GetDB())
}
