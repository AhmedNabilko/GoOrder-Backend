package seed

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"gorm.io/gorm"

	zonemodels "github.com/robaa12/goorder-backend/internal/modules/zones/models"
)

type zoneJSONData struct {
	Name      map[string]string `json:"name"`
	IsDeleted bool              `json:"isDeleted"`
}

func loadZonesFromJSON() ([]zoneSeed, error) {
	data, err := os.ReadFile(filepath.Join("internal", "seed", "json", "zones.json"))
	if err != nil {
		return nil, fmt.Errorf("failed to read zones.json: %w", err)
	}

	var items []zoneJSONData
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("failed to parse zones.json: %w", err)
	}

	seeds := make([]zoneSeed, 0, len(items))
	for index, item := range items {
		if item.IsDeleted {
			continue
		}
		seeds = append(seeds, zoneSeed{
			Key:        item.Name["en"],
			CityNameEn: SeedCityEnglishName,
			NameEn:     item.Name["en"],
			NameAr:     item.Name["ar"],
			Latitude:   30.3763071 + float64(index)*0.001,
			Longitude:  30.5075133 + float64(index)*0.001,
		})
	}

	return seeds, nil
}

type zoneSeed struct {
	Key        string
	CityNameEn string
	NameEn     string
	NameAr     string
	Latitude   float64
	Longitude  float64
}

func SeedZones(db *gorm.DB) (int, error) {
	zones, err := loadZonesFromJSON()
	if err != nil {
		return 0, err
	}

	created := 0
	updated := 0

	for _, zoneData := range zones {
		cityID, err := findCityIDByEnglishName(db, zoneData.CityNameEn)
		if err != nil {
			return created, fmt.Errorf("failed resolving city for zone %s: %w", zoneData.NameEn, err)
		}

		var zone zonemodels.Zone
		err = db.Where("city_id = ? AND latitude = ? AND longitude = ?", cityID, zoneData.Latitude, zoneData.Longitude).First(&zone).Error

		zoneExists := err == nil
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return created, fmt.Errorf("failed checking zone %s: %w", zoneData.NameEn, err)
		}

		latitude := zoneData.Latitude
		longitude := zoneData.Longitude

		if !zoneExists {
			zone = zonemodels.Zone{CityID: cityID, Latitude: &latitude, Longitude: &longitude}
			if err := db.Create(&zone).Error; err != nil {
				return created, fmt.Errorf("failed creating zone %s: %w", zoneData.NameEn, err)
			}
			created++
		} else {
			// Update existing zone with new data
			updates := map[string]interface{}{
				"latitude":  &latitude,
				"longitude": &longitude,
			}
			if err := db.Model(&zone).Updates(updates).Error; err != nil {
				return created, fmt.Errorf("failed updating zone %s: %w", zoneData.NameEn, err)
			}
			updated++
		}
	}

	return created, nil
}

func SeedZoneTranslations(db *gorm.DB) (int, error) {
	zones, err := loadZonesFromJSON()
	if err != nil {
		return 0, err
	}

	cityID, err := findCityIDByEnglishName(db, SeedCityEnglishName)
	if err != nil {
		return 0, fmt.Errorf("failed resolving city for zone translations: %w", err)
	}

	var allZones []zonemodels.Zone
	if err := db.Where("city_id = ?", cityID).Order("created_at ASC").Find(&allZones).Error; err != nil {
		return 0, fmt.Errorf("failed loading zones for translations: %w", err)
	}

	created := 0

	for index, zoneData := range zones {
		if index >= len(allZones) {
			return created, fmt.Errorf("not enough zones in DB (need %d, have %d)", len(zones), len(allZones))
		}
		zone := allZones[index]

		translationSpecs := []struct {
			Lang  string
			Value string
		}{
			{Lang: "en", Value: zoneData.NameEn},
			{Lang: "ar", Value: zoneData.NameAr},
		}

		for _, spec := range translationSpecs {
			var translation zonemodels.ZoneTranslation
			err := db.Where("zone_id = ? AND field = ? AND lang = ?", zone.ID, "name", spec.Lang).First(&translation).Error
			if err == nil {
				continue
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return created, fmt.Errorf("failed checking zone %s translation (%s): %w", zoneData.NameEn, spec.Lang, err)
			}

			translation = zonemodels.ZoneTranslation{ZoneID: zone.ID, Field: "name", Lang: spec.Lang, Value: spec.Value}
			if err := db.Create(&translation).Error; err != nil {
				return created, fmt.Errorf("failed creating zone %s translation (%s): %w", zoneData.NameEn, spec.Lang, err)
			}

			created++
		}
	}

	return created, nil
}
