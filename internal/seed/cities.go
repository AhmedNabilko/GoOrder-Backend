package seed

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	citymodels "github.com/robaa12/goorder-backend/internal/modules/cities/models"
)

type citySeed struct {
	Key               string
	Latitude          float64
	Longitude         float64
	BaseDeliveryFee   float64
	ServiceFeeFixed   float64
	SupportPhone      string
	ImageURL          string
	EnglishName       string
	ArabicName        string
	IsDeliveryEnabled bool
	Status            bool
}

var demoCities = []citySeed{
	{
		Key:               "cairo",
		Latitude:          30.0444,
		Longitude:         31.2357,
		BaseDeliveryFee:   10,
		ServiceFeeFixed:   5.00,
		SupportPhone:      "+20223456789",
		ImageURL:          "https://via.placeholder.com/600x400?text=Cairo",
		EnglishName:       "Cairo",
		ArabicName:        "القاهرة",
		IsDeliveryEnabled: true,
		Status:            true,
	},
	{
		Key:               "alexandria",
		Latitude:          31.2001,
		Longitude:         29.9187,
		BaseDeliveryFee:   15,
		ServiceFeeFixed:   5.00,
		SupportPhone:      "+20334567890",
		ImageURL:          "https://via.placeholder.com/600x400?text=Alexandria",
		EnglishName:       "Alexandria",
		ArabicName:        "الإسكندرية",
		IsDeliveryEnabled: true,
		Status:            true,
	},
	{
		Key:               "giza",
		Latitude:          30.0131,
		Longitude:         31.2089,
		BaseDeliveryFee:   12,
		ServiceFeeFixed:   5.00,
		SupportPhone:      "+20223456780",
		ImageURL:          "https://via.placeholder.com/600x400?text=Giza",
		EnglishName:       "Giza",
		ArabicName:        "الجيزة",
		IsDeliveryEnabled: true,
		Status:            true,
	},
}

func SeedCities(db *gorm.DB) (int, error) {
	created := 0

	for _, cityData := range demoCities {
		var city citymodels.City
		err := db.Where("country_code = ? AND latitude = ? AND longitude = ?", CountryCodeEgypt, cityData.Latitude, cityData.Longitude).
			First(&city).Error
		if err == nil {
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return created, fmt.Errorf("failed checking city %s: %w", cityData.Key, err)
		}

		imageURL := cityData.ImageURL
		supportPhone := cityData.SupportPhone
		city = citymodels.City{
			ImageURL:          &imageURL,
			CountryCode:       CountryCodeEgypt,
			CountryName:       CountryNameEgypt,
			CurrencyCode:      CurrencyEGP,
			Latitude:          cityData.Latitude,
			Longitude:         cityData.Longitude,
			Status:            cityData.Status,
			IsDeliveryEnabled: cityData.IsDeliveryEnabled,
			BaseDeliveryFee:   cityData.BaseDeliveryFee,
			ServiceFeeFixed:   cityData.ServiceFeeFixed,
			SupportPhone:      &supportPhone,
		}

		if err := db.Create(&city).Error; err != nil {
			return created, fmt.Errorf("failed creating city %s: %w", cityData.Key, err)
		}

		created++
	}

	return created, nil
}

func SeedCityTranslations(db *gorm.DB) (int, error) {
	created := 0

	for _, cityData := range demoCities {
		var city citymodels.City
		if err := db.Where("country_code = ? AND latitude = ? AND longitude = ?", CountryCodeEgypt, cityData.Latitude, cityData.Longitude).
			First(&city).Error; err != nil {
			return created, fmt.Errorf("failed loading city %s for translations: %w", cityData.Key, err)
		}

		translationSpecs := []struct {
			Lang  string
			Value string
		}{
			{Lang: "en", Value: cityData.EnglishName},
			{Lang: "ar", Value: cityData.ArabicName},
		}

		for _, spec := range translationSpecs {
			var translation citymodels.CityTranslation
			err := db.Where("city_id = ? AND field = ? AND lang = ?", city.ID, "name", spec.Lang).First(&translation).Error
			if err == nil {
				continue
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return created, fmt.Errorf("failed checking %s city translation (%s): %w", cityData.Key, spec.Lang, err)
			}

			translation = citymodels.CityTranslation{
				CityID: city.ID,
				Field:  "name",
				Lang:   spec.Lang,
				Value:  spec.Value,
			}

			if err := db.Create(&translation).Error; err != nil {
				return created, fmt.Errorf("failed creating %s city translation (%s): %w", cityData.Key, spec.Lang, err)
			}

			created++
		}
	}

	return created, nil
}
