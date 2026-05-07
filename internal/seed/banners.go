package seed

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"gorm.io/gorm"

	bannermodels "github.com/robaa12/goorder-backend/internal/modules/banners/models"
)

type bannerSeed struct {
	Title       string `json:"title"`
	Subtitle    string `json:"subtitle"`
	Type        string `json:"type"`
	RedirectURL string `json:"redirectUrl"`
	IsFeatured  bool   `json:"isFeatured"`
}

func loadBannersFromJSON() ([]bannerSeed, error) {
	data, err := os.ReadFile(filepath.Join("internal", "seed", "json", "banners.json"))
	if err != nil {
		return nil, fmt.Errorf("failed to read banners.json: %w", err)
	}

	var banners []bannerSeed
	if err := json.Unmarshal(data, &banners); err != nil {
		return nil, fmt.Errorf("failed to parse banners.json: %w", err)
	}

	return banners, nil
}

func SeedBanners(db *gorm.DB) (int, error) {
	banners, err := loadBannersFromJSON()
	if err != nil {
		return 0, err
	}

	created := 0

	for index, seedData := range banners {
		cityID, err := findCityIDByEnglishName(db, SeedCityEnglishName)
		if err != nil {
			return created, err
		}

		var existing bannermodels.Banner
		action := seedData.RedirectURL
		err = db.Where("city_id = ? AND action = ?", cityID, action).First(&existing).Error
		if err == nil {
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return created, fmt.Errorf("failed checking banner seed for city %s: %w", SeedCityEnglishName, err)
		}

		imageURL := bannerImageURL(seedData.Title)
		overlayColor := bannerOverlayColor(seedData.IsFeatured)
		displayOrder := index + 1
		heading := seedData.Title
		description := seedData.Subtitle

		banner := bannermodels.Banner{
			CityID:       cityID,
			ImageURL:     &imageURL,
			Action:       &action,
			Heading:      &heading,
			Description:  &description,
			OverlayColor: &overlayColor,
			DisplayOrder: &displayOrder,
			IsActive:     true,
		}

		if err := db.Create(&banner).Error; err != nil {
			return created, fmt.Errorf("failed creating banner seed for city %s: %w", SeedCityEnglishName, err)
		}

		created++
	}

	return created, nil
}

func SeedBannerTranslations(db *gorm.DB) (int, error) {
	banners, err := loadBannersFromJSON()
	if err != nil {
		return 0, err
	}

	created := 0

	for _, seedData := range banners {
		cityID, err := findCityIDByEnglishName(db, SeedCityEnglishName)
		if err != nil {
			return created, err
		}

		var banner bannermodels.Banner
		if err := db.Where("city_id = ? AND action = ?", cityID, seedData.RedirectURL).First(&banner).Error; err != nil {
			return created, fmt.Errorf("failed loading banner seed for city %s: %w", SeedCityEnglishName, err)
		}

		translationSpecs := []struct {
			Field string
			Lang  string
			Value string
		}{
			{Field: "heading", Lang: "en", Value: seedData.Title},
			{Field: "heading", Lang: "ar", Value: seedData.Title},
			{Field: "description", Lang: "en", Value: seedData.Subtitle},
			{Field: "description", Lang: "ar", Value: seedData.Subtitle},
			{Field: "cta_action_text", Lang: "en", Value: seedData.RedirectURL},
			{Field: "cta_action_text", Lang: "ar", Value: seedData.RedirectURL},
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

func bannerImageURL(title string) string {
	safeTitle := strings.ReplaceAll(title, " ", "+")
	return "https://via.placeholder.com/1200x400?text=" + url.QueryEscape(safeTitle)
}

func bannerOverlayColor(featured bool) string {
	if featured {
		return "#1A1A1A99"
	}
	return "#0B254599"
}
