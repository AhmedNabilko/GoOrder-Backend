package seed

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	menumodels "github.com/robaa12/goorder-backend/internal/modules/menu/models"
)

type optionGroupTemplate struct {
	SortOrder     int
	IsRequired    bool
	MinSelections int
	MaxSelections *int
	NameEn        string
	NameAr        string
}

var optionGroupTemplates = []optionGroupTemplate{
	{
		SortOrder:     1,
		IsRequired:    true,
		MinSelections: 1,
		MaxSelections: intPtr(1),
		NameEn:        "Size",
		NameAr:        "الحجم",
	},
	{
		SortOrder:     2,
		IsRequired:    false,
		MinSelections: 0,
		MaxSelections: intPtr(3),
		NameEn:        "Extra Toppings",
		NameAr:        "إضافات إضافية",
	},
}

func SeedOptionGroups(db *gorm.DB) (int, error) {
	menuItems, err := loadAllMenuItems(db)
	if err != nil {
		return 0, err
	}

	created := 0
	for _, menuItem := range menuItems {
		for _, template := range optionGroupTemplates {
			var existing menumodels.MenuItemOptionGroup
			err := db.Where("menu_item_id = ? AND sort_order = ?", menuItem.ID, template.SortOrder).First(&existing).Error
			if err == nil {
				continue
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return created, fmt.Errorf("failed checking option group for menu item %s sort order %d: %w", menuItem.ID, template.SortOrder, err)
			}

			group := menumodels.MenuItemOptionGroup{
				MenuItemID:    menuItem.ID,
				IsRequired:    template.IsRequired,
				MinSelections: template.MinSelections,
				MaxSelections: template.MaxSelections,
				SortOrder:     template.SortOrder,
			}

			if err := db.Create(&group).Error; err != nil {
				return created, fmt.Errorf("failed creating option group for menu item %s sort order %d: %w", menuItem.ID, template.SortOrder, err)
			}

			created++
		}
	}

	return created, nil
}

func SeedOptionGroupTranslations(db *gorm.DB) (int, error) {
	menuItems, err := loadAllMenuItems(db)
	if err != nil {
		return 0, err
	}

	created := 0
	for _, menuItem := range menuItems {
		for _, template := range optionGroupTemplates {
			groupID, err := findOptionGroupIDByMenuItemAndSortOrder(db, menuItem.ID, template.SortOrder)
			if err != nil {
				return created, err
			}

			translationSpecs := []struct {
				Field string
				Lang  string
				Value string
			}{
				{Field: "name", Lang: "en", Value: template.NameEn},
				{Field: "name", Lang: "ar", Value: template.NameAr},
			}

			for _, spec := range translationSpecs {
				var existing menumodels.MenuItemOptionGroupTranslation
				err := db.Where("option_group_id = ? AND field = ? AND lang = ?", groupID, spec.Field, spec.Lang).First(&existing).Error
				if err == nil {
					continue
				}
				if !errors.Is(err, gorm.ErrRecordNotFound) {
					return created, fmt.Errorf("failed checking option group translation for group %s (%s/%s): %w", groupID, spec.Field, spec.Lang, err)
				}

				translation := menumodels.MenuItemOptionGroupTranslation{
					OptionGroupID: groupID,
					Field:         spec.Field,
					Lang:          spec.Lang,
					Value:         spec.Value,
				}

				if err := db.Create(&translation).Error; err != nil {
					return created, fmt.Errorf("failed creating option group translation for group %s (%s/%s): %w", groupID, spec.Field, spec.Lang, err)
				}

				created++
			}
		}
	}

	return created, nil
}

func loadAllMenuItems(db *gorm.DB) ([]menumodels.MenuItem, error) {
	var menuItems []menumodels.MenuItem
	if err := db.Order("created_at asc").Find(&menuItems).Error; err != nil {
		return nil, fmt.Errorf("failed loading menu items: %w", err)
	}

	return menuItems, nil
}

func findOptionGroupIDByMenuItemAndSortOrder(db *gorm.DB, menuItemID uuid.UUID, sortOrder int) (uuid.UUID, error) {
	var group menumodels.MenuItemOptionGroup
	if err := db.Where("menu_item_id = ? AND sort_order = ?", menuItemID, sortOrder).First(&group).Error; err != nil {
		return uuid.Nil, fmt.Errorf("failed finding option group for menu item %s sort order %d: %w", menuItemID, sortOrder, err)
	}

	return group.ID, nil
}

func intPtr(v int) *int {
	return &v
}
