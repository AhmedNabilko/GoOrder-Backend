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
	ActiveDiscountExistsForProducts(ctx context.Context, storeID uuid.UUID, productIDs []uuid.UUID) (bool, error)
	GetByID(ctx context.Context, id uuid.UUID) (*offermodels.Offer, error)
	// GetDetailByID returns an offer with the minimal related entities needed for the detail endpoint.
	GetDetailByID(ctx context.Context, id uuid.UUID, lang string) (*offermodels.Offer, error)
	UpdateOfferWithRelations(ctx context.Context, offer *offermodels.Offer, translations []offermodels.OfferTranslation, coupon *offermodels.Coupon, bundle *offermodels.Bundle, bundleProducts []offermodels.BundleProduct) error
	DeactivateOffer(ctx context.Context, id uuid.UUID) error
	// DeleteOffer performs a soft-delete of the offer and its related records
	DeleteOffer(ctx context.Context, id uuid.UUID) error
	// ActivateOffer sets offer status to active and updates start_at
	ActivateOffer(ctx context.Context, offerID uuid.UUID, startAt time.Time) error
	CreateOfferWithRelations(ctx context.Context, offer *offermodels.Offer, translations []offermodels.OfferTranslation, coupon *offermodels.Coupon, bundle *offermodels.Bundle, bundleProducts []offermodels.BundleProduct, productDiscounts []offermodels.ProductDiscount) error
	// Bundle products management
	AddBundleProducts(ctx context.Context, offerID uuid.UUID, products []offermodels.BundleProduct) error
	RemoveBundleProduct(ctx context.Context, offerID, productID uuid.UUID) error
	// ListOffers returns offers matching the provided filter and total count
	ListOffers(ctx context.Context, filter ListOffersFilter) ([]offermodels.Offer, int64, error)
}

// ListOffersFilter contains filtering and pagination options for listing offers
type ListOffersFilter struct {
	Lang              string
	ActorRole         string
	ActorID           *uuid.UUID
	Search            *string
	StoreID           *uuid.UUID
	Type              *offermodels.OfferType
	Status            *offermodels.OfferStatus
	DiscountType      *offermodels.DiscountType
	StartAtFrom       *time.Time
	StartAtTo         *time.Time
	EndAtFrom         *time.Time
	EndAtTo           *time.Time
	OnlyActiveBundles bool
	Limit             int
	Offset            int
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

func (r *gormOffersRepository) ActiveDiscountExistsForProducts(ctx context.Context, storeID uuid.UUID, productIDs []uuid.UUID) (bool, error) {
	if len(productIDs) == 0 {
		return false, nil
	}

	var count int64
	db := r.db.WithContext(ctx).Model(&offermodels.ProductDiscount{}).
		Joins("JOIN offers o ON o.id = product_discounts.offer_id").
		Where("o.store_id = ? AND o.type = ? AND o.status = ? AND o.deleted_at IS NULL", storeID, offermodels.OfferTypeDiscount, offermodels.OfferStatusActive).
		Where("product_discounts.product_id IN ?", productIDs).
		Count(&count)
	if db.Error != nil {
		return false, db.Error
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

func (r *gormOffersRepository) CreateOfferWithRelations(ctx context.Context, offer *offermodels.Offer, translations []offermodels.OfferTranslation, coupon *offermodels.Coupon, bundle *offermodels.Bundle, bundleProducts []offermodels.BundleProduct, productDiscounts []offermodels.ProductDiscount) error {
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
				bundleProducts[i].BundleID = bundle.ID
			}
			if len(bundleProducts) > 0 {
				if err := tx.Create(&bundleProducts).Error; err != nil {
					return err
				}
			}
		}

		if len(productDiscounts) > 0 {
			for i := range productDiscounts {
				productDiscounts[i].OfferID = offer.ID
			}
			if err := tx.Create(&productDiscounts).Error; err != nil {
				return err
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

func (r *gormOffersRepository) GetDetailByID(ctx context.Context, id uuid.UUID, lang string) (*offermodels.Offer, error) {
	var offer offermodels.Offer

	db := r.db.WithContext(ctx).Model(&offermodels.Offer{})

	// base filter
	db = db.Where("offers.id = ? AND offers.deleted_at IS NULL", id)

	// preload translations (preferred lang then en)
	db = db.Preload("Translations", "(lang = ? OR lang = 'en')", lang)

	// preload store and its translations
	db = db.Preload("Store").Preload("Store.Translations", "(lang = ? OR lang = 'en')", lang)

	// preload bundle and bundle products and product translations (for bundle offers)
	db = db.Preload("Bundle").Preload("Bundle.BundleProducts").Preload("Bundle.BundleProducts.Product").Preload("Bundle.BundleProducts.Product.Translations", "(lang = ? OR lang = 'en')", lang)

	if err := db.First(&offer).Error; err != nil {
		return nil, err
	}
	return &offer, nil
}

func (r *gormOffersRepository) ListOffers(ctx context.Context, filter ListOffersFilter) ([]offermodels.Offer, int64, error) {
	var offers []offermodels.Offer
	db := r.db.WithContext(ctx).Model(&offermodels.Offer{})

	// base: not deleted
	db = db.Where("offers.deleted_at IS NULL")

	now := time.Now().UTC()

	// role-based constraints: honor OnlyActiveBundles (set by service for public customers)
	if filter.OnlyActiveBundles {
		db = db.Where("offers.status = ?", offermodels.OfferStatusActive)
		db = db.Where("offers.type = ?", offermodels.OfferTypeBundle)
		db = db.Where("offers.type = ?", offermodels.OfferTypeDiscount)
		db = db.Where("offers.start_at <= ?", now)
		db = db.Where("(offers.end_at IS NULL OR offers.end_at >= ?)", now)
		if filter.StoreID != nil {
			db = db.Where("offers.store_id = ?", *filter.StoreID)
		}
	} else {
		switch filter.ActorRole {
		case "store_owner":
			// If ActorID specified, ensure offers belong to stores owned by actor.
			// Use join to stores table to filter by owner.
			if filter.ActorID != nil {
				db = db.Joins("JOIN stores s ON s.id = offers.store_id AND s.deleted_at IS NULL").Where("s.owner_id = ?", *filter.ActorID)
			}
		case "admin":
			// no extra constraints
		default:
			// treat unknown roles as admin (no extra constraints)
		}
	}

	// filters
	if filter.Type != nil {
		db = db.Where("offers.type = ?", *filter.Type)
	}
	if filter.Status != nil {
		db = db.Where("offers.status = ?", *filter.Status)
	}
	if filter.DiscountType != nil {
		db = db.Where("offers.discount_type = ?", *filter.DiscountType)
	}
	if filter.StartAtFrom != nil {
		db = db.Where("offers.start_at >= ?", *filter.StartAtFrom)
	}
	if filter.StartAtTo != nil {
		db = db.Where("offers.start_at <= ?", *filter.StartAtTo)
	}
	if filter.EndAtFrom != nil {
		db = db.Where("offers.end_at >= ?", *filter.EndAtFrom)
	}
	if filter.EndAtTo != nil {
		db = db.Where("offers.end_at <= ?", *filter.EndAtTo)
	}

	// search by translated name (admin and store_owner only)
	if filter.Search != nil && *filter.Search != "" && (filter.ActorRole == "admin" || filter.ActorRole == "store_owner") {
		// join best-effort: prefer requested lang first, but search both lang and en
		db = db.Joins("JOIN offer_translations t ON t.offer_id = offers.id AND t.field = 'name'")
		db = db.Where("(t.lang = ? OR t.lang = 'en') AND t.value ILIKE ?", filter.Lang, "%"+*filter.Search+"%")
	}

	// count total (use DISTINCT to avoid inflated counts when joins present)
	var total int64
	countDB := db.Session(&gorm.Session{})
	if err := countDB.Distinct("offers.id").Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// select only needed columns to reduce payload
	selectCols := "offers.id, offers.store_id, offers.type, offers.status, offers.discount_type, offers.value, offers.start_at, offers.end_at"

	// prepare fetch DB: clone base query, add select, preloads (limited to translations and store translations only)
	fetchDB := db.Session(&gorm.Session{}).Select(selectCols)
	fetchDB = fetchDB.Preload("Translations", "(lang = ? OR lang = 'en')", filter.Lang)
	fetchDB = fetchDB.Preload("Store").Preload("Store.Translations", "(lang = ? OR lang = 'en')", filter.Lang)

	// pagination
	if filter.Limit > 0 {
		fetchDB = fetchDB.Limit(filter.Limit)
	}
	if filter.Offset > 0 {
		fetchDB = fetchDB.Offset(filter.Offset)
	}

	// order by start_at desc then created_at
	if err := fetchDB.Order("offers.start_at DESC").Order("offers.created_at DESC").Find(&offers).Error; err != nil {
		return nil, 0, err
	}

	return offers, total, nil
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

// AddBundleProducts adds or upserts bundle products for the bundle associated with the given offer.
func (r *gormOffersRepository) AddBundleProducts(ctx context.Context, offerID uuid.UUID, products []offermodels.BundleProduct) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// find or create bundle for offer
		var bundle offermodels.Bundle
		if err := tx.Where("offer_id = ? AND deleted_at IS NULL", offerID).First(&bundle).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				// create bundle record
				bundle = offermodels.Bundle{OfferID: offerID}
				if err := tx.Create(&bundle).Error; err != nil {
					return err
				}
			} else {
				return err
			}
		}

		// prepare products: ensure BundleID is set to bundle.ID
		for i := range products {
			products[i].BundleID = bundle.ID
		}

		if len(products) == 0 {
			return nil
		}

		// upsert: on conflict update quantity
		if err := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "bundle_id"}, {Name: "product_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"quantity", "updated_at", "deleted_at"}),
		}).Create(&products).Error; err != nil {
			return err
		}

		return nil
	})
}

// RemoveBundleProduct performs a soft-delete of a single bundle product for the given offer.
func (r *gormOffersRepository) RemoveBundleProduct(ctx context.Context, offerID, productID uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var bundle offermodels.Bundle
		if err := tx.Where("offer_id = ? AND deleted_at IS NULL", offerID).First(&bundle).Error; err != nil {
			return err
		}

		if err := tx.Where("bundle_id = ? AND product_id = ?", bundle.ID, productID).Delete(&offermodels.BundleProduct{}).Error; err != nil {
			return err
		}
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
