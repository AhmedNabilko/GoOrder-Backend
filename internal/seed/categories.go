package seed

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	categorymodels "github.com/robaa12/goorder-backend/internal/modules/categories/models"
)

type categorySeed struct {
	Key         string
	ParentKey   string
	Slug        string
	SortOrder   int
	ImageURL    string
	Color       string
	EnglishName string
	ArabicName  string
	EnglishDesc string
	ArabicDesc  string
}

var demoCategories = []categorySeed{
	{
		Key:         "food-beverages",
		ParentKey:   "",
		Slug:        "food-beverages",
		SortOrder:   1,
		ImageURL:    "https://via.placeholder.com/200x200?text=Food",
		Color:       "#FF6B35",
		EnglishName: "Food & Beverages",
		ArabicName:  "الطعام والمشروبات",
		EnglishDesc: "Delicious meals and drinks",
		ArabicDesc:  "وجبات ومشروبات لذيذة",
	},
	{
		Key:         "groceries-essentials",
		ParentKey:   "",
		Slug:        "groceries-essentials",
		SortOrder:   2,
		ImageURL:    "https://via.placeholder.com/200x200?text=Groceries",
		Color:       "#4CAF50",
		EnglishName: "Groceries & Essentials",
		ArabicName:  "البقالة والأساسيات",
		EnglishDesc: "Daily essentials and groceries",
		ArabicDesc:  "الأساسيات اليومية والبقالة",
	},
	{
		Key:         "health-wellness",
		ParentKey:   "",
		Slug:        "health-wellness",
		SortOrder:   3,
		ImageURL:    "https://via.placeholder.com/200x200?text=Health",
		Color:       "#2196F3",
		EnglishName: "Health & Wellness",
		ArabicName:  "الصحة والعافية",
		EnglishDesc: "Healthcare products and medicines",
		ArabicDesc:  "المنتجات الصحية والأدوية",
	},
	{
		Key:         "pizza",
		ParentKey:   "food-beverages",
		Slug:        "pizza",
		SortOrder:   1,
		ImageURL:    "",
		Color:       "",
		EnglishName: "Pizza",
		ArabicName:  "بيتزا",
		EnglishDesc: "Fresh pizzas with various toppings",
		ArabicDesc:  "بيتزا طازجة بإضافات متنوعة",
	},
	{
		Key:         "burgers",
		ParentKey:   "food-beverages",
		Slug:        "burgers",
		SortOrder:   2,
		ImageURL:    "",
		Color:       "",
		EnglishName: "Burgers",
		ArabicName:  "برجر",
		EnglishDesc: "Juicy burgers and sandwiches",
		ArabicDesc:  "برجر شهي وسندويشات",
	},
	{
		Key:         "desserts",
		ParentKey:   "food-beverages",
		Slug:        "desserts",
		SortOrder:   3,
		ImageURL:    "",
		Color:       "",
		EnglishName: "Desserts",
		ArabicName:  "حلويات",
		EnglishDesc: "Sweet treats and desserts",
		ArabicDesc:  "حلويات وأطعمة حلوة",
	},
	{
		Key:         "fresh-produce",
		ParentKey:   "groceries-essentials",
		Slug:        "fresh-produce",
		SortOrder:   1,
		ImageURL:    "",
		Color:       "",
		EnglishName: "Fresh Produce",
		ArabicName:  "المنتجات الطازجة",
		EnglishDesc: "Fresh fruits and vegetables",
		ArabicDesc:  "فواكه وخضروات طازجة",
	},
	{
		Key:         "dairy",
		ParentKey:   "groceries-essentials",
		Slug:        "dairy",
		SortOrder:   2,
		ImageURL:    "",
		Color:       "",
		EnglishName: "Dairy",
		ArabicName:  "منتجات الألبان",
		EnglishDesc: "Milk, cheese, and dairy products",
		ArabicDesc:  "حليب، جبن، ومنتجات الألبان",
	},
	{
		Key:         "medicines",
		ParentKey:   "health-wellness",
		Slug:        "medicines",
		SortOrder:   1,
		ImageURL:    "",
		Color:       "",
		EnglishName: "Medicines",
		ArabicName:  "الأدوية",
		EnglishDesc: "Prescription and over-the-counter medicines",
		ArabicDesc:  "الأدوية الموصوفة وغير الموصوفة",
	},
	{
		Key:         "activities",
		ParentKey:   "",
		Slug:        "activities",
		SortOrder:   99,
		ImageURL:    "",
		Color:       "",
		EnglishName: "Activities",
		ArabicName:  "الأنشطة",
		EnglishDesc: "Activities categories",
		ArabicDesc:  "تصنيفات الأنشطة",
	},
	{
		Key:         "activities-sports",
		ParentKey:   "activities",
		Slug:        "sports",
		SortOrder:   1,
		ImageURL:    "",
		Color:       "",
		EnglishName: "Sports",
		ArabicName:  "رياضة",
		EnglishDesc: "Sports activities",
		ArabicDesc:  "أنشطة رياضية",
	},
	{
		Key:         "activities-music",
		ParentKey:   "activities",
		Slug:        "music",
		SortOrder:   2,
		ImageURL:    "",
		Color:       "",
		EnglishName: "Music",
		ArabicName:  "موسيقى",
		EnglishDesc: "Music activities",
		ArabicDesc:  "أنشطة موسيقية",
	},
	{
		Key:         "activities-art",
		ParentKey:   "activities",
		Slug:        "art",
		SortOrder:   3,
		ImageURL:    "",
		Color:       "",
		EnglishName: "Art",
		ArabicName:  "فن",
		EnglishDesc: "Art activities",
		ArabicDesc:  "أنشطة فنية",
	},
	{
		Key:         "activities-education",
		ParentKey:   "activities",
		Slug:        "education",
		SortOrder:   4,
		ImageURL:    "",
		Color:       "",
		EnglishName: "Education",
		ArabicName:  "تعليم",
		EnglishDesc: "Education activities",
		ArabicDesc:  "أنشطة تعليمية",
	},
	{
		Key:         "activities-entertainment",
		ParentKey:   "activities",
		Slug:        "entertainment",
		SortOrder:   5,
		ImageURL:    "",
		Color:       "",
		EnglishName: "Entertainment",
		ArabicName:  "ترفيه",
		EnglishDesc: "Entertainment activities",
		ArabicDesc:  "أنشطة ترفيهية",
	},
}

func SeedCategories(db *gorm.DB) (int, error) {
	created := 0
	categoryIDs := map[string]uuid.UUID{}

	for _, item := range demoCategories {
		var existing categorymodels.Category
		err := db.Where("slug = ?", item.Slug).First(&existing).Error
		if err == nil {
			categoryIDs[item.Key] = existing.ID
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return created, fmt.Errorf("failed checking category %s: %w", item.Key, err)
		}

		var parentID *uuid.UUID
		if item.ParentKey != "" {
			pid, ok := categoryIDs[item.ParentKey]
			if !ok {
				return created, fmt.Errorf("parent category %s not found for %s", item.ParentKey, item.Key)
			}
			parentID = &pid
		}

		category := categorymodels.Category{
			ParentID:    parentID,
			Slug:        item.Slug,
			IsPublished: true,
			SortOrder:   item.SortOrder,
		}

		if item.ImageURL != "" {
			imageURL := item.ImageURL
			category.ImageURL = &imageURL
		}
		if item.Color != "" {
			color := item.Color
			category.Color = &color
		}

		if err := db.Create(&category).Error; err != nil {
			return created, fmt.Errorf("failed creating category %s: %w", item.Key, err)
		}

		categoryIDs[item.Key] = category.ID
		created++
	}

	return created, nil
}

func SeedCategoryTranslations(db *gorm.DB) (int, error) {
	created := 0

	for _, item := range demoCategories {
		var category categorymodels.Category
		if err := db.Where("slug = ?", item.Slug).First(&category).Error; err != nil {
			return created, fmt.Errorf("failed loading category %s for translations: %w", item.Key, err)
		}

		translationSpecs := []struct {
			Field string
			Lang  string
			Value string
		}{
			{Field: "name", Lang: "en", Value: item.EnglishName},
			{Field: "name", Lang: "ar", Value: item.ArabicName},
			{Field: "description", Lang: "en", Value: item.EnglishDesc},
			{Field: "description", Lang: "ar", Value: item.ArabicDesc},
		}

		for _, spec := range translationSpecs {
			var translation categorymodels.CategoryTranslation
			err := db.Where("category_id = ? AND field = ? AND lang = ?", category.ID, spec.Field, spec.Lang).First(&translation).Error
			if err == nil {
				continue
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return created, fmt.Errorf("failed checking category %s translation (%s/%s): %w", item.Key, spec.Field, spec.Lang, err)
			}

			translation = categorymodels.CategoryTranslation{
				CategoryID: category.ID,
				Field:      spec.Field,
				Lang:       spec.Lang,
				Value:      spec.Value,
			}

			if err := db.Create(&translation).Error; err != nil {
				return created, fmt.Errorf("failed creating category %s translation (%s/%s): %w", item.Key, spec.Field, spec.Lang, err)
			}

			created++
		}
	}

	return created, nil
}
