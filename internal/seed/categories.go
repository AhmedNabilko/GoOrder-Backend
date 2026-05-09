package seed

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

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

type categoryJSONData struct {
	NameEn      string `json:"name_en"`
	NameAr      string `json:"name_ar"`
	Description string `json:"description"`
	IsDeleted   int    `json:"isDeleted"`
	Parent      string `json:"parent"`
}

// tagJSONData represents the tags.json structure
type tagJSONData struct {
	Name        string            `json:"name"`
	DisplayName map[string]string `json:"displayName"`
	Description map[string]string `json:"description"`
	ColorHex    string            `json:"colorHex"`
	Icon        string            `json:"icon"`
}

// loadCategoriesFromJSON loads categories from JSON file.
func loadCategoriesFromJSON() ([]categorySeed, error) {
	// Try to find and load the JSON file
	jsonPath := filepath.Join("internal", "seed", "json", "categories.json")
	if _, err := os.Stat(jsonPath); err == nil {
		data, err := os.ReadFile(jsonPath)
		if err != nil {
			return nil, fmt.Errorf("failed to read categories.json: %w", err)
		}

		var categories []categoryJSONData
		if err := json.Unmarshal(data, &categories); err != nil {
			return nil, fmt.Errorf("failed to parse categories.json: %w", err)
		}

		// Convert JSON structure to categorySeed (idempotent uses slug from name_en)
		seeds := make([]categorySeed, 0, len(categories))
		for i, cat := range categories {
			if cat.IsDeleted != 0 {
				continue
			}
			seed := categorySeed{
				Key:         cat.NameEn, // Use English name as key
				ParentKey:   cat.Parent,
				Slug:        normalizeSlug(cat.NameEn), // Generate slug from English name
				SortOrder:   i,
				EnglishName: cat.NameEn,
				ArabicName:  cat.NameAr,
				EnglishDesc: cat.Description,
				ArabicDesc:  cat.Description, // JSON has same description for both languages
			}
			seeds = append(seeds, seed)
		}
		return seeds, nil
	}

	return []categorySeed{}, nil
}

// loadTagsAsCategories loads tags from JSON and converts them to category seeds
func loadTagsAsCategories() ([]categorySeed, error) {
	jsonPath := filepath.Join("internal", "seed", "json", "tags.json")
	data, err := os.ReadFile(jsonPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read tags.json: %w", err)
	}

	var tags []tagJSONData
	if err := json.Unmarshal(data, &tags); err != nil {
		return nil, fmt.Errorf("failed to parse tags.json: %w", err)
	}

	// Convert tags to category seeds
	seeds := make([]categorySeed, 0, len(tags))
	for i, tag := range tags {
		seed := categorySeed{
			Key:         tag.Name,
			ParentKey:   "",
			Slug:        tag.Name, // Use tag name directly as slug
			SortOrder:   i,
			EnglishName: tag.DisplayName["en"],
			ArabicName:  tag.DisplayName["ar"],
			EnglishDesc: tag.Description["en"],
			ArabicDesc:  tag.Description["ar"],
			Color:       tag.ColorHex,
			ImageURL:    "", // tags don't have images
		}
		seeds = append(seeds, seed)
	}
	return seeds, nil
}

// normalizeSlug converts text to a URL-friendly slug
func normalizeSlug(text string) string {
	// Simple implementation - in production you'd use a proper slug library
	slug := ""
	for _, r := range text {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			slug += string(r)
		} else if r == ' ' || r == '-' || r == '_' {
			slug += "-"
		}
	}
	// Remove duplicate dashes
	for {
		newSlug := ""
		lastWasDash := false
		for _, r := range slug {
			if r == '-' && lastWasDash {
				continue
			}
			newSlug += string(r)
			lastWasDash = r == '-'
		}
		if newSlug == slug {
			break
		}
		slug = newSlug
	}
	// Convert to lowercase and trim dashes
	return toLowerASCII(slug)
}

// toLowerASCII converts ASCII uppercase to lowercase
func toLowerASCII(s string) string {
	result := ""
	for _, r := range s {
		if r >= 'A' && r <= 'Z' {
			result += string(r + 32)
		} else {
			result += string(r)
		}
	}
	// Trim leading/trailing dashes
	for len(result) > 0 && result[0] == '-' {
		result = result[1:]
	}
	for len(result) > 0 && result[len(result)-1] == '-' {
		result = result[:len(result)-1]
	}
	return result
}

// SeedCategories seeds categories from JSON (with idempotent check on slug)
// Loads both categories.json and tags.json
func SeedCategories(db *gorm.DB) (int, error) {
	categories, err := loadCategoriesFromJSON()
	if err != nil {
		return 0, fmt.Errorf("failed to load categories: %w", err)
	}

	// Also load tags as categories
	tags, err := loadTagsAsCategories()
	if err != nil {
		// Tags are optional, so just warn if they fail to load
		fmt.Printf("Warning: failed to load tags as categories: %v\n", err)
	} else {
		categories = append(categories, tags...)
	}

	created := 0
	updated := 0
	categoryIDs := map[string]uuid.UUID{}

	for _, item := range categories {
		var existing categorymodels.Category
		err := db.Where("slug = ?", item.Slug).First(&existing).Error
		if err == nil {
			// Category exists, update it if data differs
			categoryIDs[item.Key] = existing.ID

			updates := map[string]interface{}{
				"is_published": true,
				"sort_order":   item.SortOrder,
			}

			if item.ImageURL != "" {
				updates["image_url"] = item.ImageURL
			}
			if item.Color != "" {
				updates["color"] = item.Color
			}

			if err := db.Model(&existing).Updates(updates).Error; err != nil {
				return created, fmt.Errorf("failed updating category %s: %w", item.Key, err)
			}
			updated++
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

// SeedCategoryTranslations seeds category translations (idempotent)
// Includes translations for both categories and tags
func SeedCategoryTranslations(db *gorm.DB) (int, error) {
	categories, err := loadCategoriesFromJSON()
	if err != nil {
		return 0, fmt.Errorf("failed to load categories: %w", err)
	}

	// Also load tags as categories
	tags, err := loadTagsAsCategories()
	if err != nil {
		// Tags are optional
		fmt.Printf("Warning: failed to load tags as categories: %v\n", err)
	} else {
		categories = append(categories, tags...)
	}

	created := 0

	for _, item := range categories {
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
			if spec.Value == "" {
				continue // Skip empty translations
			}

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
