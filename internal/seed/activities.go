package seed

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	activitymodels "github.com/robaa12/goorder-backend/internal/modules/activities/models"
)

type activitySeed struct {
	NameEn       string
	NameAr       string
	CategorySlug string
	CityNameEn   string
	ZoneNameEn   string
	Price        float64
	Date         time.Time
	Address      string
	MapURL       string
	IsActive     bool
	ImageURLs    []string
}

var demoActivities = []activitySeed{
	{
		NameEn:       "Sunrise Yoga in the Park",
		NameAr:       "يوجا الصباح في الحديقة",
		CategorySlug: "sports",
		CityNameEn:   "Cairo",
		ZoneNameEn:   "Downtown Cairo",
		Price:        120,
		Date:         time.Date(2026, time.May, 10, 7, 30, 0, 0, time.UTC),
		Address:      "Al Azhar Park Main Lawn, Cairo",
		MapURL:       "https://maps.google.com/?q=30.0419,31.2620",
		IsActive:     true,
		ImageURLs: []string{
			"https://via.placeholder.com/1200x675?text=Sunrise+Yoga+1",
			"https://via.placeholder.com/1200x675?text=Sunrise+Yoga+2",
		},
	},
	{
		NameEn:       "Live Jazz Night",
		NameAr:       "ليلة جاز حية",
		CategorySlug: "music",
		CityNameEn:   "Alexandria",
		ZoneNameEn:   "Corniche Alexandria",
		Price:        250,
		Date:         time.Date(2026, time.May, 14, 20, 0, 0, 0, time.UTC),
		Address:      "Stanley Hall, Alexandria",
		MapURL:       "https://maps.google.com/?q=31.2401,29.9668",
		IsActive:     true,
		ImageURLs: []string{
			"https://via.placeholder.com/1200x675?text=Live+Jazz+1",
			"https://via.placeholder.com/1200x675?text=Live+Jazz+2",
		},
	},
	{
		NameEn:       "Kids Creative Art Workshop",
		NameAr:       "ورشة فن إبداعي للأطفال",
		CategorySlug: "art",
		CityNameEn:   "Giza",
		ZoneNameEn:   "Dokki",
		Price:        90,
		Date:         time.Date(2026, time.May, 21, 15, 0, 0, 0, time.UTC),
		Address:      "Smart Village Arts Center, Giza",
		MapURL:       "https://maps.google.com/?q=30.0712,31.0175",
		IsActive:     true,
		ImageURLs: []string{
			"https://via.placeholder.com/1200x675?text=Art+Workshop+1",
			"https://via.placeholder.com/1200x675?text=Art+Workshop+2",
		},
	},
}

func SeedActivities(db *gorm.DB) (int, error) {
	created := 0

	for _, activityData := range demoActivities {
		cityID, err := findCityIDByEnglishName(db, activityData.CityNameEn)
		if err != nil {
			return created, fmt.Errorf("failed resolving city for activity %s: %w", activityData.NameEn, err)
		}
		var zoneID *uuid.UUID
		if activityData.ZoneNameEn != "" {
			resolvedZoneID, err := findZoneIDByEnglishName(db, activityData.CityNameEn, activityData.ZoneNameEn)
			if err != nil {
				return created, fmt.Errorf("failed resolving zone for activity %s: %w", activityData.NameEn, err)
			}
			zoneID = &resolvedZoneID
		}

		categoryID, err := findCategoryIDBySlug(db, activityData.CategorySlug)
		if err != nil {
			return created, fmt.Errorf("failed resolving category for activity %s: %w", activityData.NameEn, err)
		}

		activity, exists, err := findActivityForSeed(db, activityData, cityID, categoryID)
		if err != nil {
			return created, err
		}

		mapURL := activityData.MapURL
		if !exists {
			activity = activitymodels.Activity{
				CategoryID: categoryID,
				ZoneID:     zoneID,
				Price:      activityData.Price,
				Date:       activityData.Date,
				Address:    activityData.Address,
				CityID:     cityID,
				MapURL:     &mapURL,
				IsActive:   activityData.IsActive,
			}

			if err := db.Create(&activity).Error; err != nil {
				return created, fmt.Errorf("failed creating activity %s: %w", activityData.NameEn, err)
			}
			created++
		} else if zoneID != nil && (activity.ZoneID == nil || *activity.ZoneID != *zoneID) {
			if err := db.Model(&activity).Update("zone_id", *zoneID).Error; err != nil {
				return created, fmt.Errorf("failed backfilling zone_id for activity %s: %w", activityData.NameEn, err)
			}
			activity.ZoneID = zoneID
		}

		for idx, imageURL := range activityData.ImageURLs {
			var image activitymodels.ActivityImage
			err := db.Where("activity_id = ? AND image_url = ?", activity.ID, imageURL).First(&image).Error
			if err == nil {
				continue
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return created, fmt.Errorf("failed checking image for activity %s: %w", activityData.NameEn, err)
			}

			image = activitymodels.ActivityImage{
				ActivityID: activity.ID,
				ImageURL:   imageURL,
				IsDefault:  idx == 0,
				SortOrder:  idx,
			}

			if err := db.Create(&image).Error; err != nil {
				return created, fmt.Errorf("failed creating image for activity %s: %w", activityData.NameEn, err)
			}
		}
	}

	return created, nil
}

func SeedActivityTranslations(db *gorm.DB) (int, error) {
	created := 0

	for _, activityData := range demoActivities {
		cityID, err := findCityIDByEnglishName(db, activityData.CityNameEn)
		if err != nil {
			return created, fmt.Errorf("failed resolving city for activity %s: %w", activityData.NameEn, err)
		}
		var zoneID *uuid.UUID
		if activityData.ZoneNameEn != "" {
			resolvedZoneID, err := findZoneIDByEnglishName(db, activityData.CityNameEn, activityData.ZoneNameEn)
			if err != nil {
				return created, fmt.Errorf("failed resolving zone for activity %s translations: %w", activityData.NameEn, err)
			}
			zoneID = &resolvedZoneID
		}

		categoryID, err := findCategoryIDBySlug(db, activityData.CategorySlug)
		if err != nil {
			return created, fmt.Errorf("failed resolving category for activity %s: %w", activityData.NameEn, err)
		}

		activity, exists, err := findActivityForSeed(db, activityData, cityID, categoryID)
		if err != nil {
			return created, err
		}
		if !exists {
			mapURL := activityData.MapURL
			activity = activitymodels.Activity{
				CategoryID: categoryID,
				ZoneID:     zoneID,
				Price:      activityData.Price,
				Date:       activityData.Date,
				Address:    activityData.Address,
				CityID:     cityID,
				MapURL:     &mapURL,
				IsActive:   activityData.IsActive,
			}
			if err := db.Create(&activity).Error; err != nil {
				return created, fmt.Errorf("failed creating fallback activity %s: %w", activityData.NameEn, err)
			}
		} else if zoneID != nil && (activity.ZoneID == nil || *activity.ZoneID != *zoneID) {
			if err := db.Model(&activity).Update("zone_id", *zoneID).Error; err != nil {
				return created, fmt.Errorf("failed backfilling zone_id for activity %s translations: %w", activityData.NameEn, err)
			}
			activity.ZoneID = zoneID
		}

		translationSpecs := []struct {
			Field string
			Lang  string
			Value string
		}{
			{Field: "name", Lang: "en", Value: activityData.NameEn},
			{Field: "name", Lang: "ar", Value: activityData.NameAr},
		}

		for _, spec := range translationSpecs {
			var translation activitymodels.ActivityTranslation
			err := db.Where("activity_id = ? AND field = ? AND lang = ?", activity.ID, spec.Field, spec.Lang).First(&translation).Error
			if err == nil {
				continue
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return created, fmt.Errorf("failed checking activity %s translation (%s/%s): %w", activityData.NameEn, spec.Field, spec.Lang, err)
			}

			translation = activitymodels.ActivityTranslation{
				ActivityID: activity.ID,
				Field:      spec.Field,
				Lang:       spec.Lang,
				Value:      spec.Value,
			}
			if err := db.Create(&translation).Error; err != nil {
				return created, fmt.Errorf("failed creating activity %s translation (%s/%s): %w", activityData.NameEn, spec.Field, spec.Lang, err)
			}
			created++
		}
	}

	return created, nil
}

func findActivityForSeed(db *gorm.DB, activityData activitySeed, cityID uuid.UUID, categoryID uuid.UUID) (activitymodels.Activity, bool, error) {
	var activity activitymodels.Activity
	err := db.Where("id = (?)", db.Table("activity_translations").
		Select("activity_id").
		Where("field = ? AND lang = ? AND value = ?", "name", "en", activityData.NameEn).
		Limit(1)).
		First(&activity).Error
	if err == nil {
		return activity, true, nil
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return activity, false, fmt.Errorf("failed checking activity %s by translation: %w", activityData.NameEn, err)
	}

	err = db.Where("category_id = ? AND date = ? AND address = ? AND city_id = ?", categoryID, activityData.Date, activityData.Address, cityID).
		First(&activity).Error
	if err == nil {
		return activity, true, nil
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return activity, false, fmt.Errorf("failed checking activity %s by fields: %w", activityData.NameEn, err)
	}

	return activity, false, nil
}

func findCategoryIDBySlug(db *gorm.DB, slug string) (uuid.UUID, error) {
	var row struct {
		ID uuid.UUID
	}
	if err := db.Table("categories").Select("id").Where("slug = ?", slug).Take(&row).Error; err != nil {
		return uuid.Nil, err
	}
	return row.ID, nil
}
