package seed

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	zonemodels "github.com/robaa12/goorder-backend/internal/modules/zones/models"
)

type zoneSeed struct {
	Key        string
	CityNameEn string
	NameEn     string
	NameAr     string
	Latitude   float64
	Longitude  float64
}

var demoZones = []zoneSeed{
	{Key: "cairo-downtown", CityNameEn: "Cairo", NameEn: "Downtown Cairo", NameAr: "وسط القاهرة", Latitude: 30.0444, Longitude: 31.2357},
	{Key: "cairo-heliopolis", CityNameEn: "Cairo", NameEn: "Heliopolis", NameAr: "مصر الجديدة", Latitude: 30.0914, Longitude: 31.3260},
	{Key: "alexandria-corniche", CityNameEn: "Alexandria", NameEn: "Corniche Alexandria", NameAr: "كورنيش الإسكندرية", Latitude: 31.2001, Longitude: 29.9187},
	{Key: "giza-6th-of-october", CityNameEn: "Giza", NameEn: "6th of October", NameAr: "السادس من أكتوبر", Latitude: 29.9668, Longitude: 30.9068},
	{Key: "giza-dokki", CityNameEn: "Giza", NameEn: "Dokki", NameAr: "الدقي", Latitude: 30.0389, Longitude: 31.2121},
}

func SeedZones(db *gorm.DB) (int, error) {
	created := 0

	for _, zoneData := range demoZones {
		cityID, err := findCityIDByEnglishName(db, zoneData.CityNameEn)
		if err != nil {
			return created, fmt.Errorf("failed resolving city for zone %s: %w", zoneData.NameEn, err)
		}

		var zone zonemodels.Zone
		err = db.Where("city_id = ? AND latitude = ? AND longitude = ?", cityID, zoneData.Latitude, zoneData.Longitude).First(&zone).Error
		if err == nil {
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return created, fmt.Errorf("failed checking zone %s: %w", zoneData.NameEn, err)
		}

		latitude := zoneData.Latitude
		longitude := zoneData.Longitude
		zone = zonemodels.Zone{CityID: cityID, Latitude: &latitude, Longitude: &longitude}
		if err := db.Create(&zone).Error; err != nil {
			return created, fmt.Errorf("failed creating zone %s: %w", zoneData.NameEn, err)
		}

		created++
	}

	return created, nil
}

func SeedZoneTranslations(db *gorm.DB) (int, error) {
	created := 0

	for _, zoneData := range demoZones {
		cityID, err := findCityIDByEnglishName(db, zoneData.CityNameEn)
		if err != nil {
			return created, fmt.Errorf("failed resolving city for zone %s translations: %w", zoneData.NameEn, err)
		}

		var zone zonemodels.Zone
		if err := db.Where("city_id = ? AND latitude = ? AND longitude = ?", cityID, zoneData.Latitude, zoneData.Longitude).First(&zone).Error; err != nil {
			return created, fmt.Errorf("failed loading zone %s for translations: %w", zoneData.NameEn, err)
		}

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
