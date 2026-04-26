package seed

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	bannermodels "github.com/robaa12/goorder-backend/internal/modules/banners/models"
)

type bannerSeed struct {
	CityNameEn    string
	Action        string
	ImageURL      string
	OverlayColor  string
	DisplayOrder  int
	IsActive      bool
	HeadingEn     string
	HeadingAr     string
	DescriptionEn string
	DescriptionAr string
	CtaActionEn   string
	CtaActionAr   string
}

var demoBanners = []bannerSeed{
	{
		CityNameEn:    "Cairo",
		Action:        "app://offers/cairo-weekend",
		ImageURL:      "https://via.placeholder.com/1200x400?text=Cairo+Weekend+Offers",
		OverlayColor:  "#1A1A1A99",
		DisplayOrder:  1,
		IsActive:      true,
		HeadingEn:     "Weekend Offers",
		HeadingAr:     "عروض نهاية الأسبوع",
		DescriptionEn: "Up to 30 percent off in Cairo.",
		DescriptionAr: "خصومات حتى 30 بالمائة في القاهرة.",
		CtaActionEn:   "Shop now",
		CtaActionAr:   "تسوق الآن",
	},
	{
		CityNameEn:    "Alexandria",
		Action:        "app://offers/alex-family",
		ImageURL:      "https://via.placeholder.com/1200x400?text=Alexandria+Family+Deals",
		OverlayColor:  "#0B254599",
		DisplayOrder:  1,
		IsActive:      true,
		HeadingEn:     "Family Combo Deals",
		HeadingAr:     "عروض وجبات العائلة",
		DescriptionEn: "Save more on family meals this week.",
		DescriptionAr: "وفر أكثر على وجبات العائلة هذا الأسبوع.",
		CtaActionEn:   "Order now",
		CtaActionAr:   "اطلب الآن",
	},
	{
		CityNameEn:    "Giza",
		Action:        "app://offers/giza-fresh",
		ImageURL:      "https://via.placeholder.com/1200x400?text=Giza+Fresh+Market+Deals",
		OverlayColor:  "#12473499",
		DisplayOrder:  1,
		IsActive:      true,
		HeadingEn:     "Fresh Market Specials",
		HeadingAr:     "عروض السوق الطازج",
		DescriptionEn: "Daily fresh picks at better prices.",
		DescriptionAr: "اختيارات يومية طازجة بأسعار أفضل.",
		CtaActionEn:   "View deals",
		CtaActionAr:   "عرض العروض",
	},
}

func SeedBanners(db *gorm.DB) (int, error) {
	created := 0

	for _, seedData := range demoBanners {
		cityID, err := findCityIDByEnglishName(db, seedData.CityNameEn)
		if err != nil {
			return created, err
		}

		var existing bannermodels.Banner
		err = db.Where("city_id = ? AND action = ?", cityID, seedData.Action).First(&existing).Error
		if err == nil {
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return created, fmt.Errorf("failed checking banner seed for city %s: %w", seedData.CityNameEn, err)
		}

		action := seedData.Action
		imageURL := seedData.ImageURL
		overlayColor := seedData.OverlayColor
		displayOrder := seedData.DisplayOrder
		heading := seedData.HeadingEn
		description := seedData.DescriptionEn

		banner := bannermodels.Banner{
			CityID:       cityID,
			ImageURL:     &imageURL,
			Action:       &action,
			Heading:      &heading,
			Description:  &description,
			OverlayColor: &overlayColor,
			DisplayOrder: &displayOrder,
			IsActive:     seedData.IsActive,
		}

		if err := db.Create(&banner).Error; err != nil {
			return created, fmt.Errorf("failed creating banner seed for city %s: %w", seedData.CityNameEn, err)
		}

		created++
	}

	return created, nil
}

func SeedBannerTranslations(db *gorm.DB) (int, error) {
	created := 0

	for _, seedData := range demoBanners {
		cityID, err := findCityIDByEnglishName(db, seedData.CityNameEn)
		if err != nil {
			return created, err
		}

		var banner bannermodels.Banner
		if err := db.Where("city_id = ? AND action = ?", cityID, seedData.Action).First(&banner).Error; err != nil {
			return created, fmt.Errorf("failed loading banner seed for city %s: %w", seedData.CityNameEn, err)
		}

		translationSpecs := []struct {
			Field string
			Lang  string
			Value string
		}{
			{Field: "heading", Lang: "en", Value: seedData.HeadingEn},
			{Field: "heading", Lang: "ar", Value: seedData.HeadingAr},
			{Field: "description", Lang: "en", Value: seedData.DescriptionEn},
			{Field: "description", Lang: "ar", Value: seedData.DescriptionAr},
			{Field: "cta_action_text", Lang: "en", Value: seedData.CtaActionEn},
			{Field: "cta_action_text", Lang: "ar", Value: seedData.CtaActionAr},
		}

		for _, spec := range translationSpecs {
			var translation bannermodels.BannerTranslation
			err := db.Where("banner_id = ? AND field = ? AND lang = ?", banner.ID, spec.Field, spec.Lang).First(&translation).Error
			if err == nil {
				continue
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return created, fmt.Errorf("failed checking banner translation seed (%s/%s): %w", spec.Field, spec.Lang, err)
			}

			translation = bannermodels.BannerTranslation{
				BannerID: banner.ID,
				Field:    spec.Field,
				Lang:     spec.Lang,
				Value:    spec.Value,
			}

			if err := db.Create(&translation).Error; err != nil {
				return created, fmt.Errorf("failed creating banner translation seed (%s/%s): %w", spec.Field, spec.Lang, err)
			}

			created++
		}
	}

	return created, nil
}
