package seed

import (
	"encoding/json"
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
	BoundaryPolygon   []boundaryPointJSON
	IsDeliveryEnabled bool
	Status            bool
}

type boundaryPointJSON struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type cityJSONData struct {
	Key               string              `json:"key"`
	Latitude          float64             `json:"latitude"`
	Longitude         float64             `json:"longitude"`
	BaseDeliveryFee   float64             `json:"baseDeliveryFee"`
	ServiceFeeFixed   float64             `json:"serviceFeeFixed"`
	SupportPhone      string              `json:"supportPhone"`
	ImageURL          string              `json:"imageURL"`
	EnglishName       string              `json:"name_en"`
	ArabicName        string              `json:"name_ar"`
	BoundaryPolygon   []boundaryPointJSON `json:"boundary_polygon"`
	IsDeliveryEnabled bool                `json:"isDeliveryEnabled"`
	Status            bool                `json:"status"`
}

func loadCitiesFromJSON() ([]citySeed, error) {
	items, err := loadJSONSlice[cityJSONData]("cities.json")
	if err != nil {
		return nil, err
	}

	seeds := make([]citySeed, 0, len(items))
	for _, item := range items {
		seeds = append(seeds, citySeed{
			Key:               item.Key,
			Latitude:          item.Latitude,
			Longitude:         item.Longitude,
			BaseDeliveryFee:   item.BaseDeliveryFee,
			ServiceFeeFixed:   item.ServiceFeeFixed,
			SupportPhone:      item.SupportPhone,
			ImageURL:          item.ImageURL,
			EnglishName:       item.EnglishName,
			ArabicName:        item.ArabicName,
			BoundaryPolygon:   item.BoundaryPolygon,
			IsDeliveryEnabled: item.IsDeliveryEnabled,
			Status:            item.Status,
		})
	}

	return seeds, nil
}

func SeedCities(db *gorm.DB) (int, error) {
	cities, err := loadCitiesFromJSON()
	if err != nil {
		return 0, fmt.Errorf("failed to load cities.json: %w", err)
	}

	created := 0
	updated := 0
	for _, cityData := range cities {
		var city citymodels.City
		err := db.Where("country_code = ? AND latitude = ? AND longitude = ?", CountryCodeEgypt, cityData.Latitude, cityData.Longitude).
			First(&city).Error

		cityExists := err == nil
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return created, fmt.Errorf("failed checking city %s: %w", cityData.Key, err)
		}

		imageURL := cityData.ImageURL
		supportPhone := cityData.SupportPhone
		var boundaryPolygon json.RawMessage
		if len(cityData.BoundaryPolygon) > 0 {
			raw, err := json.Marshal(cityData.BoundaryPolygon)
			if err != nil {
				return created, fmt.Errorf("failed encoding boundary polygon for city %s: %w", cityData.Key, err)
			}
			boundaryPolygon = raw
		}

		if !cityExists {
			city = citymodels.City{
				ImageURL:          &imageURL,
				CountryCode:       CountryCodeEgypt,
				CountryName:       CountryNameEgypt,
				CurrencyCode:      CurrencyEGP,
				Latitude:          cityData.Latitude,
				Longitude:         cityData.Longitude,
				BoundaryPolygon:   boundaryPolygon,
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
		} else {
			// Update existing city with new data
			updates := map[string]interface{}{
				"image_url":           &imageURL,
				"boundary_polygon":    boundaryPolygon,
				"status":              cityData.Status,
				"is_delivery_enabled": cityData.IsDeliveryEnabled,
				"base_delivery_fee":   cityData.BaseDeliveryFee,
				"service_fee_fixed":   cityData.ServiceFeeFixed,
				"support_phone":       &supportPhone,
			}

			if err := db.Model(&city).Updates(updates).Error; err != nil {
				return created, fmt.Errorf("failed updating city %s: %w", cityData.Key, err)
			}
			updated++
		}
	}

	return created, nil
}

func SeedCityTranslations(db *gorm.DB) (int, error) {
	cities, err := loadCitiesFromJSON()
	if err != nil {
		return 0, fmt.Errorf("failed to load cities.json: %w", err)
	}

	created := 0
	for _, cityData := range cities {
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
