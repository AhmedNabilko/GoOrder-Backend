package seed

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"

	mallmodels "github.com/robaa12/goorder-backend/internal/modules/malls/models"
)

type mallJSONData struct {
	ZoneID string            `json:"zoneId"`
	Name   map[string]string `json:"name"`
	MapURL string            `json:"mapUrl"`
}

func loadMallsFromJSON() ([]mallSeed, error) {
	data, err := os.ReadFile(filepath.Join("internal", "seed", "json", "malls.json"))
	if err != nil {
		return nil, fmt.Errorf("failed to read malls.json: %w", err)
	}

	var items []mallJSONData
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("failed to parse malls.json: %w", err)
	}

	seeds := make([]mallSeed, 0, len(items))
	for _, item := range items {
		seeds = append(seeds, mallSeed{
			NameEn:        item.Name["en"],
			NameAr:        item.Name["ar"],
			CityNameEn:    SeedCityEnglishName,
			ZoneNameEn:    item.ZoneID,
			DescriptionEn: "",
			DescriptionAr: "",
			MapURL:        item.MapURL,
			Address:       item.ZoneID,
			OpeningHours:  datatypes.JSON([]byte("{}")),
			CategorySlugs: []string{},
			ImageURLs:     []string{},
			SocialLinks:   []mallSocialLinkSeed{},
		})
	}

	return seeds, nil
}

type mallSeed struct {
	NameEn        string
	NameAr        string
	CityNameEn    string
	ZoneNameEn    string
	DescriptionEn string
	DescriptionAr string
	MapURL        string
	Address       string
	OpeningHours  datatypes.JSON
	CategorySlugs []string
	ImageURLs     []string
	SocialLinks   []mallSocialLinkSeed
}

type mallSocialLinkSeed struct {
	Type       mallmodels.SocialLinkType
	Value      string
	CustomName *string
}

func SeedMalls(db *gorm.DB) (int, error) {
	malls, err := loadMallsFromJSON()
	if err != nil {
		return 0, err
	}

	created := 0

	for _, mallData := range malls {
		cityID, err := findCityIDByEnglishName(db, mallData.CityNameEn)
		if err != nil {
			return created, fmt.Errorf("failed resolving city for mall %s: %w", mallData.NameEn, err)
		}
		zoneID, err := findZoneIDByEnglishName(db, mallData.CityNameEn, mallData.ZoneNameEn)
		if err != nil {
			return created, fmt.Errorf("failed resolving zone for mall %s: %w", mallData.NameEn, err)
		}

		var mall mallmodels.Mall
		err = db.Where("map_url = ?", mallData.MapURL).First(&mall).Error
		mallExists := err == nil
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return created, fmt.Errorf("failed checking mall %s: %w", mallData.NameEn, err)
		}

		desc := mallData.DescriptionEn
		mapURL := mallData.MapURL

		if !mallExists {
			mall = mallmodels.Mall{
				Description:  &desc,
				MapURL:       &mapURL,
				CityID:       cityID,
				ZoneID:       &zoneID,
				Address:      mallData.Address,
				OpeningHours: mallData.OpeningHours,
			}
			if err := db.Create(&mall).Error; err != nil {
				return created, fmt.Errorf("failed creating mall %s: %w", mallData.NameEn, err)
			}
			created++
		} else if mall.CityID == uuid.Nil {
			if err := db.Model(&mall).Update("city_id", cityID).Error; err != nil {
				return created, fmt.Errorf("failed backfilling city_id for mall %s: %w", mallData.NameEn, err)
			}
			mall.CityID = cityID
		}
		if mall.ZoneID == nil || *mall.ZoneID != zoneID {
			if err := db.Model(&mall).Update("zone_id", zoneID).Error; err != nil {
				return created, fmt.Errorf("failed backfilling zone_id for mall %s: %w", mallData.NameEn, err)
			}
			mall.ZoneID = &zoneID
		}

		_ = cityID
		_ = zoneID
	}

	return created, nil
}

func SeedMallTranslations(db *gorm.DB) (int, error) {
	malls, err := loadMallsFromJSON()
	if err != nil {
		return 0, err
	}

	created := 0

	for _, mallData := range malls {
		cityID, err := findCityIDByEnglishName(db, mallData.CityNameEn)
		if err != nil {
			return created, fmt.Errorf("failed resolving city for mall %s translations: %w", mallData.NameEn, err)
		}
		zoneID, err := findZoneIDByEnglishName(db, mallData.CityNameEn, mallData.ZoneNameEn)
		if err != nil {
			return created, fmt.Errorf("failed resolving zone for mall %s translations: %w", mallData.NameEn, err)
		}

		var mall mallmodels.Mall
		if err := db.Where("map_url = ?", mallData.MapURL).First(&mall).Error; err != nil {
			desc := mallData.DescriptionEn
			mapURL := mallData.MapURL
			mall = mallmodels.Mall{
				Description:  &desc,
				MapURL:       &mapURL,
				CityID:       cityID,
				ZoneID:       &zoneID,
				Address:      mallData.Address,
				OpeningHours: mallData.OpeningHours,
			}
			if err := db.Create(&mall).Error; err != nil {
				return created, fmt.Errorf("failed creating fallback mall %s for translations: %w", mallData.NameEn, err)
			}
		}

		translationSpecs := []struct {
			Field string
			Lang  string
			Value string
		}{
			{Field: "name", Lang: "en", Value: mallData.NameEn},
			{Field: "name", Lang: "ar", Value: mallData.NameAr},
			{Field: "description", Lang: "en", Value: mallData.DescriptionEn},
			{Field: "description", Lang: "ar", Value: mallData.DescriptionAr},
		}

		for _, spec := range translationSpecs {
			var translation mallmodels.MallTranslation
			err := db.Where("mall_id = ? AND field = ? AND lang = ?", mall.ID, spec.Field, spec.Lang).First(&translation).Error
			if err == nil {
				continue
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return created, fmt.Errorf("failed checking mall %s translation (%s/%s): %w", mallData.NameEn, spec.Field, spec.Lang, err)
			}

			translation = mallmodels.MallTranslation{
				MallID: mall.ID,
				Field:  spec.Field,
				Lang:   spec.Lang,
				Value:  spec.Value,
			}
			if err := db.Create(&translation).Error; err != nil {
				return created, fmt.Errorf("failed creating mall %s translation (%s/%s): %w", mallData.NameEn, spec.Field, spec.Lang, err)
			}

			created++
		}
	}

	return created, nil
}

func findMallForSeed(db *gorm.DB, mallData mallSeed) (mallmodels.Mall, bool, error) {
	var mall mallmodels.Mall
	err := db.Where("id = (?)", db.Table("mall_translations").
		Select("mall_id").
		Where("field = ? AND lang = ? AND value = ?", "name", "en", mallData.NameEn).
		Limit(1)).
		First(&mall).Error
	if err == nil {
		return mall, true, nil
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return mall, false, fmt.Errorf("failed checking mall %s by translation: %w", mallData.NameEn, err)
	}

	err = db.Where("address = ?", mallData.Address).First(&mall).Error
	if err == nil {
		return mall, true, nil
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return mall, false, fmt.Errorf("failed checking mall %s by address: %w", mallData.NameEn, err)
	}

	return mall, false, nil
}
