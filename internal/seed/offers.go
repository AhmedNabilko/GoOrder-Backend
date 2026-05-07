package seed

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	offermodels "github.com/robaa12/goorder-backend/internal/modules/offers/models"
)

func SeedOffers(db *gorm.DB) (int, error) {
	offers, err := loadOffersFromJSON()
	if err != nil {
		return 0, err
	}

	adminID, err := findUserIDByEmail(db, DemoAdminEmail)
	if err != nil {
		return 0, err
	}

	created := 0
	now := time.Now().UTC()

	for _, offer := range offers {
		var existing offermodels.Offer
		err := db.Where("id = (?)", db.Table("offer_translations").
			Select("offer_id").
			Where("field = ? AND lang = ? AND value = ?", "name", "en", offer.Title).
			Limit(1)).
			First(&existing).Error
		if err == nil {
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return created, fmt.Errorf("failed checking offer %s: %w", offer.Title, err)
		}

		storeOwnerEmail := storeOwnerEmailForIndex(offer.StoreIndex)
		ownerUUID, err := findUserIDByEmail(db, storeOwnerEmail)
		if err != nil {
			return created, fmt.Errorf("failed finding store owner for offer %s: %w", offer.Title, err)
		}

		storeID, err := findStoreIDByOwner(db, ownerUUID)
		if err != nil {
			return created, fmt.Errorf("failed finding store for offer %s: %w", offer.Title, err)
		}

		offerType := offermodels.OfferTypeDiscount
		discountType := offermodels.DiscountTypePercentage
		if offer.Type == "buy_x_take_y_free" {
			offerType = offermodels.OfferTypeBundle
		}

		value := 0.0
		if offer.DiscountPercentage != nil {
			value = *offer.DiscountPercentage
		}

		startAt := now.AddDate(0, 0, offer.StartOffsetDays)
		var endAt *time.Time
		if offer.EndOffsetDays > 0 {
			t := now.AddDate(0, 0, offer.EndOffsetDays)
			endAt = &t
		}

		status := "active"
		if !offer.IsActive {
			status = "inactive"
		}

		offerModel := offermodels.Offer{
			StoreID:      storeID,
			Type:         offerType,
			DiscountType: discountType,
			Value:        value,
			StartAt:      startAt,
			EndAt:        endAt,
			Status:       status,
			CreatedBy:    adminID,
		}

		if err := db.Create(&offerModel).Error; err != nil {
			return created, fmt.Errorf("failed creating offer %s: %w", offer.Title, err)
		}

		translations := []offermodels.OfferTranslation{
			{OfferID: offerModel.ID, Field: "name", Lang: "en", Value: offer.Title},
			{OfferID: offerModel.ID, Field: "name", Lang: "ar", Value: offer.Title},
			{OfferID: offerModel.ID, Field: "description", Lang: "en", Value: offer.Description},
			{OfferID: offerModel.ID, Field: "description", Lang: "ar", Value: offer.Description},
		}

		for _, t := range translations {
			if err := db.Create(&t).Error; err != nil {
				return created, fmt.Errorf("failed creating translation for offer %s: %w", offer.Title, err)
			}
		}

		created++
	}

	return created, nil
}
