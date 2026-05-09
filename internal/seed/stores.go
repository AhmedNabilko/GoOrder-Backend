package seed

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"

	citymodels "github.com/robaa12/goorder-backend/internal/modules/cities/models"
	mallmodels "github.com/robaa12/goorder-backend/internal/modules/malls/models"
	storemodels "github.com/robaa12/goorder-backend/internal/modules/store/models"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
	zonesmodels "github.com/robaa12/goorder-backend/internal/modules/zones/models"
)

type storeJSONData struct {
	Category      string `json:"category"`
	NameEn        string `json:"name_en"`
	NameAr        string `json:"name_ar"`
	DescriptionEn string `json:"description_en"`
	DescriptionAr string `json:"description_ar"`
	Address       string `json:"address"`
	MapURL        string `json:"map_url"`
	Phone         string `json:"phone"`
	Website       string `json:"website"`
	Instagram     string `json:"instagram"`
	Facebook      string `json:"facebook"`
	Mall          string `json:"mall"`
}

func loadStoresFromJSON() ([]storeSeed, error) {
	items, err := loadJSONSlice[storeJSONData]("stores.json")
	if err != nil {
		return nil, err
	}

	seeds := make([]storeSeed, 0, len(items))
	for index, item := range items {
		phone := strings.TrimSpace(item.Phone)
		if len(phone) > 20 {
			phone = phone[:20]
		}

		seeds = append(seeds, storeSeed{
			Phone:                 phone,
			OwnerEmail:            storeOwnerEmailForIndex(index),
			CategorySlugs:         []string{normalizeSlug(item.Category)},
			MallNameEn:            item.Mall,
			CityNameEn:            SeedCityEnglishName,
			ZoneNameEn:            "",
			Status:                storemodels.StatusApproved,
			IsOpen:                true,
			Email:                 "",
			Address:               item.Address,
			Country:               CountryNameEgypt,
			Latitude:              0,
			Longitude:             0,
			DeliveryFee:           0,
			MinimumOrder:          0,
			EstimatedDeliveryTime: 0,
			StoreUIType:           storemodels.StoreUITypeNormal,
			LogoURL:               "",
			CoverURL:              "",
			Rating:                0,
			TotalReviews:          0,
			TotalOrders:           0,
			IsFeatured:            false,
			OperatingHours:        datatypes.JSON([]byte("{}")),
			NameEn:                item.NameEn,
			NameAr:                item.NameAr,
			DescriptionEn:         item.DescriptionEn,
			DescriptionAr:         item.DescriptionAr,
		})
	}

	return seeds, nil
}

type storeSeed struct {
	Phone                 string
	OwnerEmail            string
	CategorySlugs         []string
	MallNameEn            string
	CityNameEn            string
	ZoneNameEn            string
	Status                storemodels.StoreStatus
	IsOpen                bool
	Email                 string
	Address               string
	Country               string
	Latitude              float64
	Longitude             float64
	DeliveryFee           float64
	MinimumOrder          float64
	EstimatedDeliveryTime int
	StoreUIType           storemodels.StoreUIType
	LogoURL               string
	CoverURL              string
	Rating                float64
	TotalReviews          int
	TotalOrders           int
	IsFeatured            bool
	OperatingHours        datatypes.JSON
	NameEn                string
	NameAr                string
	DescriptionEn         string
	DescriptionAr         string
}

var demoStores = []storeSeed{
	{
		Phone:                 "+20223334444",
		OwnerEmail:            DemoOwnerEmail,
		CategorySlugs:         []string{"pizza", "food-beverages"},
		MallNameEn:            "City Mall",
		CityNameEn:            SeedCityEnglishName,
		ZoneNameEn:            "Zone 11",
		Status:                storemodels.StatusApproved,
		IsOpen:                true,
		Email:                 "contact@pizzaparadise.local",
		Address:               "15 Sadat City Main Street",
		Country:               CountryNameEgypt,
		Latitude:              30.3763,
		Longitude:             30.5075,
		DeliveryFee:           15,
		MinimumOrder:          50,
		EstimatedDeliveryTime: 30,
		StoreUIType:           storemodels.StoreUITypeNormal,
		LogoURL:               "https://via.placeholder.com/200x200?text=Pizza+Paradise",
		CoverURL:              "https://via.placeholder.com/800x400?text=Pizza+Paradise+Cover",
		Rating:                0,
		TotalReviews:          0,
		TotalOrders:           0,
		IsFeatured:            true,
		OperatingHours:        mustJSON(weekdayHours("10:00", "23:00", "12:00", "01:00", "10:00", "22:00")),
		NameEn:                "Pizza Paradise",
		NameAr:                "جنة البيتزا",
		DescriptionEn:         "Authentic Italian pizzas with fresh ingredients",
		DescriptionAr:         "بيتزا إيطالية أصلية بمكونات طازجة",
	},
	{
		Phone:                 "+20335556666",
		OwnerEmail:            DemoOwner2Email,
		CategorySlugs:         []string{"burgers", "food-beverages"},
		MallNameEn:            "Plaza Mall",
		CityNameEn:            SeedCityEnglishName,
		ZoneNameEn:            "Zone 1",
		Status:                storemodels.StatusApproved,
		IsOpen:                true,
		Email:                 "contact@quickbites.local",
		Address:               "22 Sadat City Plaza Road",
		Country:               CountryNameEgypt,
		Latitude:              30.3773,
		Longitude:             30.5085,
		DeliveryFee:           20,
		MinimumOrder:          30,
		EstimatedDeliveryTime: 25,
		StoreUIType:           storemodels.StoreUITypeQuick,
		LogoURL:               "https://via.placeholder.com/200x200?text=Quick+Bites",
		CoverURL:              "https://via.placeholder.com/800x400?text=Quick+Bites+Cover",
		Rating:                0,
		TotalReviews:          0,
		TotalOrders:           0,
		IsFeatured:            false,
		OperatingHours:        mustJSON(weekdayHours("08:00", "20:00", "09:00", "21:00", "09:00", "19:00")),
		NameEn:                "Quick Bites Cafe",
		NameAr:                "مقهى اللقيمات السريعة",
		DescriptionEn:         "Cozy cafe with sandwiches and coffee",
		DescriptionAr:         "مقهى مريح مع سندويشات وقهوة",
	},
	{
		Phone:                 "+20226667777",
		OwnerEmail:            DemoOwner3Email,
		CategorySlugs:         []string{"fresh-produce", "groceries-essentials", "dairy"},
		MallNameEn:            "Seven Stars Mall",
		CityNameEn:            SeedCityEnglishName,
		ZoneNameEn:            "Zone 5",
		Status:                storemodels.StatusApproved,
		IsOpen:                true,
		Email:                 "contact@freshmarket.local",
		Address:               "10 Sadat City Market Street",
		Country:               CountryNameEgypt,
		Latitude:              30.3803,
		Longitude:             30.5115,
		DeliveryFee:           10,
		MinimumOrder:          100,
		EstimatedDeliveryTime: 40,
		StoreUIType:           storemodels.StoreUITypeNormal,
		LogoURL:               "https://via.placeholder.com/200x200?text=Fresh+Market",
		CoverURL:              "https://via.placeholder.com/800x400?text=Fresh+Market+Cover",
		Rating:                0,
		TotalReviews:          0,
		TotalOrders:           0,
		IsFeatured:            true,
		OperatingHours:        mustJSON(weekdayHours("07:00", "22:00", "08:00", "23:00", "08:00", "21:00")),
		NameEn:                "Fresh Market",
		NameAr:                "السوق الطازج",
		DescriptionEn:         "Fresh groceries and daily essentials",
		DescriptionAr:         "بقالة طازجة ومستلزمات يومية",
	},
	{
		Phone:                 "+20227778888",
		OwnerEmail:            DemoOwner4Email,
		CategorySlugs:         []string{"medicines", "health-wellness"},
		MallNameEn:            "El Salam Mall",
		CityNameEn:            SeedCityEnglishName,
		ZoneNameEn:            "Zone 1",
		Status:                storemodels.StatusApproved,
		IsOpen:                true,
		Email:                 "contact@healthplus.local",
		Address:               "5 Sadat City Health Avenue",
		Country:               CountryNameEgypt,
		Latitude:              30.3783,
		Longitude:             30.5095,
		DeliveryFee:           5,
		MinimumOrder:          20,
		EstimatedDeliveryTime: 20,
		StoreUIType:           storemodels.StoreUITypeNormal,
		LogoURL:               "https://via.placeholder.com/200x200?text=HealthPlus",
		CoverURL:              "https://via.placeholder.com/800x400?text=HealthPlus+Cover",
		Rating:                0,
		TotalReviews:          0,
		TotalOrders:           0,
		IsFeatured:            false,
		OperatingHours:        mustJSON(weekdayHours("08:00", "23:00", "09:00", "22:00", "09:00", "22:00")),
		NameEn:                "HealthPlus Pharmacy",
		NameAr:                "صيدلية هيلث بلس",
		DescriptionEn:         "Your trusted pharmacy for all health needs",
		DescriptionAr:         "صيدليتك الموثوقة لجميع احتياجاتك الصحية",
	},
	{
		Phone:                 "+20228889999",
		OwnerEmail:            DemoOwner5Email,
		CategorySlugs:         []string{"desserts", "food-beverages"},
		MallNameEn:            "Dar Misr Mall",
		CityNameEn:            SeedCityEnglishName,
		ZoneNameEn:            "Zone 15",
		Status:                storemodels.StatusApproved,
		IsOpen:                true,
		Email:                 "contact@sweetdelights.local",
		Address:               "30 Sadat City Sweets Street",
		Country:               CountryNameEgypt,
		Latitude:              30.3883,
		Longitude:             30.5195,
		DeliveryFee:           8,
		MinimumOrder:          40,
		EstimatedDeliveryTime: 35,
		StoreUIType:           storemodels.StoreUITypeNormal,
		LogoURL:               "https://via.placeholder.com/200x200?text=Sweet+Delights",
		CoverURL:              "https://via.placeholder.com/800x400?text=Sweet+Delights+Cover",
		Rating:                0,
		TotalReviews:          0,
		TotalOrders:           0,
		IsFeatured:            true,
		OperatingHours:        mustJSON(weekdayHours("06:00", "20:00", "07:00", "21:00", "07:00", "19:00")),
		NameEn:                "Sweet Delights Bakery",
		NameAr:                "مخبز الحلويات الشهية",
		DescriptionEn:         "Freshly baked bread and pastries daily",
		DescriptionAr:         "خبز ومعجنات طازجة يوميا",
	},
}

func SeedStores(db *gorm.DB) (int, error) {
	storeSeeds, err := loadStoresFromJSON()
	if err != nil {
		return 0, fmt.Errorf("failed to load stores.json: %w", err)
	}

	storeSeeds = append(storeSeeds, demoStores...)

	created := 0
	updated := 0

	for _, storeData := range storeSeeds {
		ownerID, err := findUserIDByEmail(db, storeData.OwnerEmail)
		if err != nil {
			return created, err
		}

		var store storemodels.Store
		err = db.Where("owner_id = ?", ownerID).First(&store).Error
		storeExists := err == nil
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return created, fmt.Errorf("failed checking store %s: %w", storeData.Phone, err)
		}

		cityID, err := findCityIDByEnglishName(db, storeData.CityNameEn)
		if err != nil {
			return created, err
		}

		categoryIDs, err := findCategoryIDsBySlugs(db, storeData.CategorySlugs)
		if err != nil {
			categoryIDs = []uuid.UUID{}
		}

		var zoneID *uuid.UUID
		if storeData.ZoneNameEn != "" {
			resolvedZoneID, err := findZoneIDByEnglishName(db, storeData.CityNameEn, storeData.ZoneNameEn)
			if err != nil {
				return created, err
			}
			zoneID = &resolvedZoneID
		}

		var mallID *uuid.UUID
		if storeData.MallNameEn != "" {
			resolvedMallID, err := findMallIDByName(db, storeData.MallNameEn)
			if err != nil {
				return created, err
			}
			mallID = &resolvedMallID
		}

		email := storeData.Email
		logoURL := storeData.LogoURL
		coverURL := storeData.CoverURL
		latitude := storeData.Latitude
		longitude := storeData.Longitude

		df := storeData.DeliveryFee
		mo := storeData.MinimumOrder
		et := storeData.EstimatedDeliveryTime

		if !storeExists {
			store = storemodels.Store{
				OwnerID:               ownerID,
				CityID:                cityID,
				MallID:                mallID,
				ZoneID:                zoneID,
				Status:                storeData.Status,
				IsOpen:                storeData.IsOpen,
				Phone:                 storeData.Phone,
				Email:                 &email,
				Address:               storeData.Address,
				Country:               storeData.Country,
				Latitude:              &latitude,
				Longitude:             &longitude,
				HasDelivery:           true,
				DeliveryFee:           &df,
				MinimumOrder:          &mo,
				EstimatedDeliveryTime: &et,
				StoreUIType:           storeData.StoreUIType,
				OperatingHours:        storeData.OperatingHours,
				LogoURL:               &logoURL,
				CoverURL:              &coverURL,
				Rating:                storeData.Rating,
				TotalReviews:          storeData.TotalReviews,
				TotalOrders:           storeData.TotalOrders,
				IsFeatured:            storeData.IsFeatured,
			}

			if err := db.Create(&store).Error; err != nil {
				return created, fmt.Errorf("failed creating store %s: %w", storeData.Phone, err)
			}

			created++
		} else {
			// Update existing store with new data
			updates := map[string]interface{}{
				"city_id":                         cityID,
				"mall_id":                         mallID,
				"zone_id":                         zoneID,
				"status":                          storeData.Status,
				"is_open":                         storeData.IsOpen,
				"phone":                           storeData.Phone,
				"email":                           &email,
				"address":                         storeData.Address,
				"country":                         storeData.Country,
				"latitude":                        &latitude,
				"longitude":                       &longitude,
				"has_delivery":                    true,
				"delivery_fee":                    &df,
				"minimum_order":                   &mo,
				"estimated_delivery_time_minutes": &et,
				"store_ui_type":                   storeData.StoreUIType,
				"operating_hours":                 storeData.OperatingHours,
				"logo_url":                        &logoURL,
				"cover_url":                       &coverURL,
				"is_featured":                     storeData.IsFeatured,
			}

			if err := db.Model(&store).Updates(updates).Error; err != nil {
				return created, fmt.Errorf("failed updating store %s: %w", storeData.Phone, err)
			}
			updated++
		}

		for _, categoryID := range categoryIDs {
			var link storemodels.StoreOptionalCategory
			err := db.Where("store_id = ? AND category_id = ?", store.ID, categoryID).First(&link).Error
			if err == nil {
				continue
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return created, fmt.Errorf("failed checking category link for store %s: %w", storeData.Phone, err)
			}

			link = storemodels.StoreOptionalCategory{StoreID: store.ID, CategoryID: categoryID}
			if err := db.Create(&link).Error; err != nil {
				return created, fmt.Errorf("failed linking store %s to category: %w", storeData.Phone, err)
			}
		}
	}

	return created, nil
}

func SeedStoreTranslations(db *gorm.DB) (int, error) {
	storeSeeds, err := loadStoresFromJSON()
	if err != nil {
		return 0, fmt.Errorf("failed to load stores.json: %w", err)
	}

	storeSeeds = append(storeSeeds, demoStores...)

	created := 0

	for _, storeData := range storeSeeds {
		ownerID, err := findUserIDByEmail(db, storeData.OwnerEmail)
		if err != nil {
			return created, err
		}

		var store storemodels.Store
		if err := db.Where("owner_id = ?", ownerID).First(&store).Error; err != nil {
			return created, fmt.Errorf("failed loading store %s for translations: %w", storeData.Phone, err)
		}

		translationSpecs := []struct {
			Field string
			Lang  string
			Value string
		}{
			{Field: "name", Lang: "en", Value: storeData.NameEn},
			{Field: "name", Lang: "ar", Value: storeData.NameAr},
			{Field: "description", Lang: "en", Value: storeData.DescriptionEn},
			{Field: "description", Lang: "ar", Value: storeData.DescriptionAr},
		}

		for _, spec := range translationSpecs {
			var translation storemodels.StoreTranslation
			err := db.Where("store_id = ? AND field = ? AND lang = ?", store.ID, spec.Field, spec.Lang).First(&translation).Error
			if err == nil {
				continue
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return created, fmt.Errorf("failed checking store %s translation (%s/%s): %w", storeData.Phone, spec.Field, spec.Lang, err)
			}

			translation = storemodels.StoreTranslation{
				StoreID: store.ID,
				Field:   spec.Field,
				Lang:    spec.Lang,
				Value:   spec.Value,
			}

			if err := db.Create(&translation).Error; err != nil {
				return created, fmt.Errorf("failed creating store %s translation (%s/%s): %w", storeData.Phone, spec.Field, spec.Lang, err)
			}

			created++
		}
	}

	return created, nil
}

func findUserIDByEmail(db *gorm.DB, email string) (uuid.UUID, error) {
	var user usermodels.User
	if err := db.Where("email = ?", email).First(&user).Error; err != nil {
		return uuid.Nil, fmt.Errorf("failed finding user %s: %w", email, err)
	}

	return user.ID, nil
}

func findCityIDByEnglishName(db *gorm.DB, cityName string) (uuid.UUID, error) {
	var translation citymodels.CityTranslation
	if err := db.Where("field = ? AND lang = ? AND value = ?", "name", "en", cityName).First(&translation).Error; err != nil {
		return uuid.Nil, fmt.Errorf("failed finding city %s: %w", cityName, err)
	}

	return translation.CityID, nil
}

func findCategoryIDsBySlugs(db *gorm.DB, slugs []string) ([]uuid.UUID, error) {
	if len(slugs) == 0 {
		return []uuid.UUID{}, nil
	}

	ids := make([]uuid.UUID, 0, len(slugs))
	seen := make(map[string]struct{}, len(slugs))
	for _, slug := range slugs {
		if slug == "" {
			continue
		}
		if _, ok := seen[slug]; ok {
			continue
		}
		id, err := findCategoryIDBySlug(db, slug)
		if err != nil {
			return nil, err
		}
		seen[slug] = struct{}{}
		ids = append(ids, id)
	}

	return ids, nil
}

func findMallIDByName(db *gorm.DB, mallName string) (uuid.UUID, error) {
	var mall mallmodels.Mall
	if err := db.Where("id = (?)", db.Table("mall_translations").
		Select("mall_id").
		Where("field = ? AND lang = ? AND value = ?", "name", "en", mallName).
		Limit(1)).
		First(&mall).Error; err != nil {
		return uuid.Nil, fmt.Errorf("failed finding mall %s: %w", mallName, err)
	}

	return mall.ID, nil
}

func findZoneIDByEnglishName(db *gorm.DB, cityName, zoneName string) (uuid.UUID, error) {
	cityID, err := findCityIDByEnglishName(db, cityName)
	if err != nil {
		return uuid.Nil, err
	}

	var zone zonesmodels.Zone
	if err := db.Where("city_id = ? AND id = (?)", cityID, db.Table("zone_translations").
		Select("zone_id").
		Where("field = ? AND lang = ? AND value = ?", "name", "en", zoneName).
		Limit(1)).First(&zone).Error; err != nil {
		return uuid.Nil, fmt.Errorf("failed finding zone %s in %s: %w", zoneName, cityName, err)
	}

	return zone.ID, nil
}

func findStoreIDByOwner(db *gorm.DB, ownerID uuid.UUID) (uuid.UUID, error) {
	var store storemodels.Store
	if err := db.Where("owner_id = ?", ownerID).First(&store).Error; err != nil {
		return uuid.Nil, fmt.Errorf("failed finding store for owner %s: %w", ownerID, err)
	}
	return store.ID, nil
}

func mustJSON(v interface{}) datatypes.JSON {
	raw, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}

	return datatypes.JSON(raw)
}

func weekdayHours(weekdayOpen, weekdayClose, fridayOpen, fridayClose, sundayOpen, sundayClose string) map[string]map[string]interface{} {
	return map[string]map[string]interface{}{
		"monday":    {"open": weekdayOpen, "close": weekdayClose, "closed": false},
		"tuesday":   {"open": weekdayOpen, "close": weekdayClose, "closed": false},
		"wednesday": {"open": weekdayOpen, "close": weekdayClose, "closed": false},
		"thursday":  {"open": weekdayOpen, "close": weekdayClose, "closed": false},
		"friday":    {"open": fridayOpen, "close": fridayClose, "closed": false},
		"saturday":  {"open": fridayOpen, "close": fridayClose, "closed": false},
		"sunday":    {"open": sundayOpen, "close": sundayClose, "closed": false},
	}
}
