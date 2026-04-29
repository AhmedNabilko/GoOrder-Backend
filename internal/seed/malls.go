package seed

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"

	mallmodels "github.com/robaa12/goorder-backend/internal/modules/malls/models"
)

type mallSeed struct {
	NameEn        string
	NameAr        string
	CityNameEn    string
	ZoneNameEn    string
	DescriptionEn string
	DescriptionAr string
	MapURL        string
	Address       string
	OpeningHours  datatypes.JSON
	CategorySlugs []string
	ImageURLs     []string
	SocialLinks   []mallSocialLinkSeed
}

type mallSocialLinkSeed struct {
	Type       mallmodels.SocialLinkType
	Value      string
	CustomName *string
}

var demoMalls = []mallSeed{
	{
		NameEn:        "Nile City Mall",
		NameAr:        "نايل سيتي مول",
		CityNameEn:    "Cairo",
		ZoneNameEn:    "Downtown Cairo",
		DescriptionEn: "Premium urban mall with dining and lifestyle stores",
		DescriptionAr: "مول حضري مميز يضم مطاعم ومتاجر نمط حياة",
		MapURL:        "https://maps.google.com/?q=30.0766,31.2338",
		Address:       "Nile Corniche, Cairo, Egypt",
		OpeningHours:  mustJSON(weekdayHours("10:00", "23:00", "13:00", "00:00", "10:00", "23:00")),
		CategorySlugs: []string{"food-beverages", "health-wellness", "groceries-essentials"},
		ImageURLs: []string{
			"https://via.placeholder.com/1200x600?text=Nile+City+Mall+Facade",
			"https://via.placeholder.com/1200x600?text=Nile+City+Mall+Interior",
		},
		SocialLinks: []mallSocialLinkSeed{
			{Type: mallmodels.SocialLinkTypeFacebook, Value: "https://facebook.com/nilecitymall"},
			{Type: mallmodels.SocialLinkTypeInstagram, Value: "https://instagram.com/nilecitymall"},
			{Type: mallmodels.SocialLinkTypePhone, Value: "+20211112222"},
		},
	},
	{
		NameEn:        "Mall of Arabia",
		NameAr:        "مول العرب",
		CityNameEn:    "Giza",
		ZoneNameEn:    "6th of October",
		DescriptionEn: "Large family-focused destination with shopping and entertainment",
		DescriptionAr: "وجهة عائلية كبيرة للتسوق والترفيه",
		MapURL:        "https://maps.google.com/?q=30.0129,31.0056",
		Address:       "26th of July Corridor, 6th of October, Giza, Egypt",
		OpeningHours:  mustJSON(weekdayHours("10:00", "00:00", "14:00", "01:00", "10:00", "00:00")),
		CategorySlugs: []string{"food-beverages", "groceries-essentials"},
		ImageURLs: []string{
			"https://via.placeholder.com/1200x600?text=Mall+of+Arabia+Facade",
			"https://via.placeholder.com/1200x600?text=Mall+of+Arabia+Atrium",
		},
		SocialLinks: []mallSocialLinkSeed{
			{Type: mallmodels.SocialLinkTypeFacebook, Value: "https://facebook.com/mallarabia"},
			{Type: mallmodels.SocialLinkTypeInstagram, Value: "https://instagram.com/mallarabia"},
			{Type: mallmodels.SocialLinkTypePhone, Value: "+20222223333"},
		},
	},
}

func SeedMalls(db *gorm.DB) (int, error) {
	created := 0

	for _, mallData := range demoMalls {
		cityID, err := findCityIDByEnglishName(db, mallData.CityNameEn)
		if err != nil {
			return created, fmt.Errorf("failed resolving city for mall %s: %w", mallData.NameEn, err)
		}
		zoneID, err := findZoneIDByEnglishName(db, mallData.CityNameEn, mallData.ZoneNameEn)
		if err != nil {
			return created, fmt.Errorf("failed resolving zone for mall %s: %w", mallData.NameEn, err)
		}

		mall, mallExists, err := findMallForSeed(db, mallData)
		if err != nil {
			return created, err
		}

		desc := mallData.DescriptionEn
		mapURL := mallData.MapURL

		if !mallExists {
			mall = mallmodels.Mall{
				Description:  &desc,
				MapURL:       &mapURL,
				CityID:       cityID,
				ZoneID:       &zoneID,
				Address:      mallData.Address,
				OpeningHours: mallData.OpeningHours,
			}
			if err := db.Create(&mall).Error; err != nil {
				return created, fmt.Errorf("failed creating mall %s: %w", mallData.NameEn, err)
			}
			created++
		} else if mall.CityID == uuid.Nil {
			if err := db.Model(&mall).Update("city_id", cityID).Error; err != nil {
				return created, fmt.Errorf("failed backfilling city_id for mall %s: %w", mallData.NameEn, err)
			}
			mall.CityID = cityID
		}
		if mall.ZoneID == nil || *mall.ZoneID != zoneID {
			if err := db.Model(&mall).Update("zone_id", zoneID).Error; err != nil {
				return created, fmt.Errorf("failed backfilling zone_id for mall %s: %w", mallData.NameEn, err)
			}
			mall.ZoneID = &zoneID
		}

		categoryIDs, err := findCategoryIDsBySlugs(db, mallData.CategorySlugs)
		if err != nil {
			return created, fmt.Errorf("failed resolving categories for mall %s: %w", mallData.NameEn, err)
		}

		for _, categoryID := range categoryIDs {
			var link mallmodels.MallCategory
			err := db.Where("mall_id = ? AND category_id = ?", mall.ID, categoryID).First(&link).Error
			if err == nil {
				continue
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return created, fmt.Errorf("failed checking mall category link for %s: %w", mallData.NameEn, err)
			}

			link = mallmodels.MallCategory{MallID: mall.ID, CategoryID: categoryID}
			if err := db.Create(&link).Error; err != nil {
				return created, fmt.Errorf("failed creating mall category link for %s: %w", mallData.NameEn, err)
			}
		}

		for idx, imageURL := range mallData.ImageURLs {
			var image mallmodels.MallImage
			err := db.Where("mall_id = ? AND image_url = ?", mall.ID, imageURL).First(&image).Error
			if err == nil {
				continue
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return created, fmt.Errorf("failed checking mall image for %s: %w", mallData.NameEn, err)
			}

			image = mallmodels.MallImage{
				MallID:    mall.ID,
				ImageURL:  imageURL,
				IsDefault: idx == 0,
				SortOrder: idx,
			}
			if err := db.Create(&image).Error; err != nil {
				return created, fmt.Errorf("failed creating mall image for %s: %w", mallData.NameEn, err)
			}
		}

		for _, social := range mallData.SocialLinks {
			var link mallmodels.MallSocialLink
			err := db.Where("mall_id = ? AND type = ? AND value = ?", mall.ID, social.Type, social.Value).First(&link).Error
			if err == nil {
				continue
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return created, fmt.Errorf("failed checking mall social link for %s: %w", mallData.NameEn, err)
			}

			link = mallmodels.MallSocialLink{
				MallID:     mall.ID,
				Type:       social.Type,
				Value:      social.Value,
				CustomName: social.CustomName,
			}
			if err := db.Create(&link).Error; err != nil {
				return created, fmt.Errorf("failed creating mall social link for %s: %w", mallData.NameEn, err)
			}
		}
	}

	return created, nil
}

func SeedMallTranslations(db *gorm.DB) (int, error) {
	created := 0

	for _, mallData := range demoMalls {
		cityID, err := findCityIDByEnglishName(db, mallData.CityNameEn)
		if err != nil {
			return created, fmt.Errorf("failed resolving city for mall %s translations: %w", mallData.NameEn, err)
		}
		zoneID, err := findZoneIDByEnglishName(db, mallData.CityNameEn, mallData.ZoneNameEn)
		if err != nil {
			return created, fmt.Errorf("failed resolving zone for mall %s translations: %w", mallData.NameEn, err)
		}

		mall, mallExists, err := findMallForSeed(db, mallData)
		if err != nil {
			return created, err
		}
		if !mallExists {
			desc := mallData.DescriptionEn
			mapURL := mallData.MapURL
			mall = mallmodels.Mall{
				Description:  &desc,
				MapURL:       &mapURL,
				CityID:       cityID,
				ZoneID:       &zoneID,
				Address:      mallData.Address,
				OpeningHours: mallData.OpeningHours,
			}
			if err := db.Create(&mall).Error; err != nil {
				return created, fmt.Errorf("failed creating fallback mall %s for translations: %w", mallData.NameEn, err)
			}
		} else if mall.CityID == uuid.Nil {
			if err := db.Model(&mall).Update("city_id", cityID).Error; err != nil {
				return created, fmt.Errorf("failed backfilling city_id for mall %s translations: %w", mallData.NameEn, err)
			}
			mall.CityID = cityID
		}
		if mall.ZoneID == nil || *mall.ZoneID != zoneID {
			if err := db.Model(&mall).Update("zone_id", zoneID).Error; err != nil {
				return created, fmt.Errorf("failed backfilling zone_id for mall %s translations: %w", mallData.NameEn, err)
			}
			mall.ZoneID = &zoneID
		}

		translationSpecs := []struct {
			Field string
			Lang  string
			Value string
		}{
			{Field: "name", Lang: "en", Value: mallData.NameEn},
			{Field: "name", Lang: "ar", Value: mallData.NameAr},
			{Field: "description", Lang: "en", Value: mallData.DescriptionEn},
			{Field: "description", Lang: "ar", Value: mallData.DescriptionAr},
		}

		for _, spec := range translationSpecs {
			var translation mallmodels.MallTranslation
			err := db.Where("mall_id = ? AND field = ? AND lang = ?", mall.ID, spec.Field, spec.Lang).First(&translation).Error
			if err == nil {
				continue
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return created, fmt.Errorf("failed checking mall %s translation (%s/%s): %w", mallData.NameEn, spec.Field, spec.Lang, err)
			}

			translation = mallmodels.MallTranslation{
				MallID: mall.ID,
				Field:  spec.Field,
				Lang:   spec.Lang,
				Value:  spec.Value,
			}
			if err := db.Create(&translation).Error; err != nil {
				return created, fmt.Errorf("failed creating mall %s translation (%s/%s): %w", mallData.NameEn, spec.Field, spec.Lang, err)
			}

			created++
		}
	}

	return created, nil
}

func findMallForSeed(db *gorm.DB, mallData mallSeed) (mallmodels.Mall, bool, error) {
	var mall mallmodels.Mall
	err := db.Where("id = (?)", db.Table("mall_translations").
		Select("mall_id").
		Where("field = ? AND lang = ? AND value = ?", "name", "en", mallData.NameEn).
		Limit(1)).
		First(&mall).Error
	if err == nil {
		return mall, true, nil
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return mall, false, fmt.Errorf("failed checking mall %s by translation: %w", mallData.NameEn, err)
	}

	err = db.Where("address = ?", mallData.Address).First(&mall).Error
	if err == nil {
		return mall, true, nil
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return mall, false, fmt.Errorf("failed checking mall %s by address: %w", mallData.NameEn, err)
	}

	return mall, false, nil
}
