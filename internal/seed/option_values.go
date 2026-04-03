package seed

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	menumodels "github.com/robaa12/goorder-backend/internal/modules/menu/models"
)

type optionValueTemplate struct {
	SortOrder       int
	PriceAdjustment float64
	IsAvailable     bool
	VariantNameEn   string
	VariantNameAr   string
	AddOnNameEn     string
	AddOnNameAr     string
}

var optionValueTemplates = []optionValueTemplate{
	{
		SortOrder:       1,
		PriceAdjustment: -10,
		IsAvailable:     true,
		VariantNameEn:   "Small",
		VariantNameAr:   "صغير",
		AddOnNameEn:     "Extra Cheese",
		AddOnNameAr:     "جبن إضافي",
	},
	{
		SortOrder:       2,
		PriceAdjustment: 0,
		IsAvailable:     true,
		VariantNameEn:   "Medium",
		VariantNameAr:   "وسط",
		AddOnNameEn:     "Olives",
		AddOnNameAr:     "زيتون",
	},
	{
		SortOrder:       3,
		PriceAdjustment: 15,
		IsAvailable:     true,
		VariantNameEn:   "Large",
		VariantNameAr:   "كبير",
		AddOnNameEn:     "Mushrooms",
		AddOnNameAr:     "مشروم",
	},
}

func SeedOptionValues(db *gorm.DB) (int, error) {
	groups, err := loadAllOptionGroups(db)
	if err != nil {
		return 0, err
	}

	toCreate := make([]menumodels.MenuItemOptionValue, 0, len(groups)*len(optionValueTemplates))
	for _, group := range groups {
		for _, template := range optionValueTemplates {
			var existing menumodels.MenuItemOptionValue
			err := db.Where("option_group_id = ? AND sort_order = ?", group.ID, template.SortOrder).First(&existing).Error
			if err == nil {
				continue
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return len(toCreate), fmt.Errorf("failed checking option value for group %s sort order %d: %w", group.ID, template.SortOrder, err)
			}

			priceAdjustment := template.PriceAdjustment
			if !group.IsRequired {
				if template.SortOrder == 1 {
					priceAdjustment = 8
				}
				if template.SortOrder == 2 {
					priceAdjustment = 5
				}
				if template.SortOrder == 3 {
					priceAdjustment = 6
				}
			}

			toCreate = append(toCreate, menumodels.MenuItemOptionValue{
				OptionGroupID:   group.ID,
				PriceAdjustment: priceAdjustment,
				IsAvailable:     template.IsAvailable,
				SortOrder:       template.SortOrder,
			})
		}
	}

	if len(toCreate) == 0 {
		return 0, nil
	}

	if err := db.CreateInBatches(&toCreate, 50).Error; err != nil {
		return 0, fmt.Errorf("failed creating option values in batches: %w", err)
	}

	return len(toCreate), nil
}

func SeedOptionValueTranslations(db *gorm.DB) (int, error) {
	groups, err := loadAllOptionGroups(db)
	if err != nil {
		return 0, err
	}

	created := 0
	for _, group := range groups {
		for _, template := range optionValueTemplates {
			optionValueID, err := findOptionValueIDByGroupAndSortOrder(db, group.ID, template.SortOrder)
			if err != nil {
				return created, err
			}

			nameEn := template.VariantNameEn
			nameAr := template.VariantNameAr
			if !group.IsRequired {
				nameEn = template.AddOnNameEn
				nameAr = template.AddOnNameAr
			}

			translationSpecs := []struct {
				Field string
				Lang  string
				Value string
			}{
				{Field: "name", Lang: "en", Value: nameEn},
				{Field: "name", Lang: "ar", Value: nameAr},
			}

			for _, spec := range translationSpecs {
				var existing menumodels.MenuItemOptionValueTranslation
				err := db.Where("option_value_id = ? AND field = ? AND lang = ?", optionValueID, spec.Field, spec.Lang).First(&existing).Error
				if err == nil {
					continue
				}
				if !errors.Is(err, gorm.ErrRecordNotFound) {
					return created, fmt.Errorf("failed checking option value translation for value %s (%s/%s): %w", optionValueID, spec.Field, spec.Lang, err)
				}

				translation := menumodels.MenuItemOptionValueTranslation{
					OptionValueID: optionValueID,
					Field:         spec.Field,
					Lang:          spec.Lang,
					Value:         spec.Value,
				}

				if err := db.Create(&translation).Error; err != nil {
					return created, fmt.Errorf("failed creating option value translation for value %s (%s/%s): %w", optionValueID, spec.Field, spec.Lang, err)
				}

				created++
			}
		}
	}

	return created, nil
}

func loadAllOptionGroups(db *gorm.DB) ([]menumodels.MenuItemOptionGroup, error) {
	var groups []menumodels.MenuItemOptionGroup
	if err := db.Order("created_at asc").Find(&groups).Error; err != nil {
		return nil, fmt.Errorf("failed loading option groups: %w", err)
	}

	return groups, nil
}

func findOptionValueIDByGroupAndSortOrder(db *gorm.DB, groupID uuid.UUID, sortOrder int) (uuid.UUID, error) {
	var value menumodels.MenuItemOptionValue
	if err := db.Where("option_group_id = ? AND sort_order = ?", groupID, sortOrder).First(&value).Error; err != nil {
		return uuid.Nil, fmt.Errorf("failed finding option value for group %s sort order %d: %w", groupID, sortOrder, err)
	}

	return value.ID, nil
}
