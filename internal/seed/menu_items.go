package seed

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	menumodels "github.com/robaa12/goorder-backend/internal/modules/menu/models"
	storemodels "github.com/robaa12/goorder-backend/internal/modules/store/models"
)

type menuItemSeed struct {
	StorePhone     string
	SortOrder      int
	CategorySlug   string
	BasePrice      float64
	CompareAtPrice *float64
	IsAvailable    bool
	IsActive       bool
	NameEn         string
	NameAr         string
	DescriptionEn  string
	DescriptionAr  string
	ImageURL       string
}

var demoMenuItems = []menuItemSeed{
	// Pizza Paradise
	{StorePhone: "+20223334444", SortOrder: 1, CategorySlug: "pizza", BasePrice: 89, CompareAtPrice: floatPtr(99), IsAvailable: true, IsActive: true, NameEn: "Margherita Pizza", NameAr: "بيتزا مارجريتا", DescriptionEn: "Fresh mozzarella, tomatoes, and basil", DescriptionAr: "جبن موزاريلا طازج، طماطم، وريحان", ImageURL: "https://via.placeholder.com/400x300?text=Margherita+Pizza"},
	{StorePhone: "+20223334444", SortOrder: 2, CategorySlug: "pizza", BasePrice: 110, CompareAtPrice: floatPtr(125), IsAvailable: true, IsActive: true, NameEn: "Pepperoni Feast", NameAr: "بيتزا البيبروني", DescriptionEn: "Classic pepperoni with mozzarella cheese", DescriptionAr: "بيبروني كلاسيكي مع جبن موزاريلا", ImageURL: "https://via.placeholder.com/400x300?text=Pepperoni+Feast"},
	{StorePhone: "+20223334444", SortOrder: 3, CategorySlug: "pizza", BasePrice: 95, CompareAtPrice: nil, IsAvailable: true, IsActive: true, NameEn: "Vegetarian Delight", NameAr: "بيتزا نباتية", DescriptionEn: "Bell peppers, onions, olives, and mushrooms", DescriptionAr: "فلفل، بصل، زيتون، ومشروم", ImageURL: "https://via.placeholder.com/400x300?text=Vegetarian+Delight"},
	{StorePhone: "+20223334444", SortOrder: 4, CategorySlug: "pizza", BasePrice: 115, CompareAtPrice: nil, IsAvailable: true, IsActive: true, NameEn: "BBQ Chicken", NameAr: "بيتزا دجاج باربيكيو", DescriptionEn: "BBQ sauce, grilled chicken, and onions", DescriptionAr: "صلصة باربيكيو، دجاج مشوي، وبصل", ImageURL: ""},
	{StorePhone: "+20223334444", SortOrder: 5, CategorySlug: "pizza", BasePrice: 105, CompareAtPrice: nil, IsAvailable: true, IsActive: true, NameEn: "Four Cheese", NameAr: "بيتزا الأجبان الأربعة", DescriptionEn: "Mozzarella, cheddar, parmesan, and gouda", DescriptionAr: "موزاريلا، شيدر، بارميزان، وجودا", ImageURL: ""},

	// Quick Bites Cafe
	{StorePhone: "+20335556666", SortOrder: 1, CategorySlug: "burgers", BasePrice: 45, CompareAtPrice: nil, IsAvailable: true, IsActive: true, NameEn: "Club Sandwich", NameAr: "ساندويتش كلوب", DescriptionEn: "Chicken, turkey, lettuce, and tomato sandwich", DescriptionAr: "ساندويتش دجاج وديك رومي وخس وطماطم", ImageURL: "https://via.placeholder.com/400x300?text=Club+Sandwich"},
	{StorePhone: "+20335556666", SortOrder: 2, CategorySlug: "", BasePrice: 25, CompareAtPrice: nil, IsAvailable: true, IsActive: true, NameEn: "Cappuccino", NameAr: "كابتشينو", DescriptionEn: "Rich espresso with steamed milk foam", DescriptionAr: "إسبريسو غني مع رغوة حليب", ImageURL: "https://via.placeholder.com/400x300?text=Cappuccino"},
	{StorePhone: "+20335556666", SortOrder: 3, CategorySlug: "", BasePrice: 40, CompareAtPrice: nil, IsAvailable: true, IsActive: true, NameEn: "Caesar Salad", NameAr: "سلطة سيزر", DescriptionEn: "Romaine lettuce with parmesan and croutons", DescriptionAr: "خس روماني مع بارميزان وخبز محمص", ImageURL: "https://via.placeholder.com/400x300?text=Caesar+Salad"},
	{StorePhone: "+20335556666", SortOrder: 4, CategorySlug: "desserts", BasePrice: 20, CompareAtPrice: nil, IsAvailable: true, IsActive: true, NameEn: "Croissant", NameAr: "كرواسون", DescriptionEn: "Fresh butter croissant", DescriptionAr: "كرواسون زبدة طازج", ImageURL: ""},
	{StorePhone: "+20335556666", SortOrder: 5, CategorySlug: "", BasePrice: 18, CompareAtPrice: nil, IsAvailable: true, IsActive: true, NameEn: "Fresh Orange Juice", NameAr: "عصير برتقال طازج", DescriptionEn: "Freshly squeezed orange juice", DescriptionAr: "عصير برتقال طازج معصور", ImageURL: ""},

	// Fresh Market
	{StorePhone: "+20226667777", SortOrder: 1, CategorySlug: "fresh-produce", BasePrice: 15, CompareAtPrice: nil, IsAvailable: true, IsActive: true, NameEn: "Organic Tomatoes (1kg)", NameAr: "طماطم عضوية (1 كجم)", DescriptionEn: "Fresh organic tomatoes from local farms", DescriptionAr: "طماطم عضوية طازجة من مزارع محلية", ImageURL: "https://via.placeholder.com/400x300?text=Organic+Tomatoes"},
	{StorePhone: "+20226667777", SortOrder: 2, CategorySlug: "dairy", BasePrice: 22, CompareAtPrice: nil, IsAvailable: true, IsActive: true, NameEn: "Fresh Milk (1L)", NameAr: "حليب طازج (1 لتر)", DescriptionEn: "Pasteurized full-cream milk", DescriptionAr: "حليب كامل الدسم مبستر", ImageURL: "https://via.placeholder.com/400x300?text=Fresh+Milk"},
	{StorePhone: "+20226667777", SortOrder: 3, CategorySlug: "dairy", BasePrice: 60, CompareAtPrice: nil, IsAvailable: true, IsActive: true, NameEn: "Cheddar Cheese (500g)", NameAr: "جبن شيدر (500 جم)", DescriptionEn: "Aged cheddar cheese block", DescriptionAr: "قطعة جبن شيدر معتق", ImageURL: "https://via.placeholder.com/400x300?text=Cheddar+Cheese"},
	{StorePhone: "+20226667777", SortOrder: 4, CategorySlug: "fresh-produce", BasePrice: 12, CompareAtPrice: nil, IsAvailable: true, IsActive: true, NameEn: "Whole Wheat Bread", NameAr: "خبز قمح كامل", DescriptionEn: "Soft whole wheat sandwich loaf", DescriptionAr: "خبز قمح كامل طري", ImageURL: ""},
	{StorePhone: "+20226667777", SortOrder: 5, CategorySlug: "fresh-produce", BasePrice: 35, CompareAtPrice: nil, IsAvailable: true, IsActive: true, NameEn: "Farm Eggs (12 pcs)", NameAr: "بيض مزرعة (12 حبة)", DescriptionEn: "Fresh free-range farm eggs", DescriptionAr: "بيض مزرعة طازج", ImageURL: ""},

	// HealthPlus Pharmacy
	{StorePhone: "+20227778888", SortOrder: 1, CategorySlug: "medicines", BasePrice: 25, CompareAtPrice: nil, IsAvailable: true, IsActive: true, NameEn: "Paracetamol 500mg", NameAr: "باراسيتامول 500 مجم", DescriptionEn: "Pain reliever and fever reducer", DescriptionAr: "مسكن للالم وخافض للحرارة", ImageURL: "https://via.placeholder.com/400x300?text=Paracetamol"},
	{StorePhone: "+20227778888", SortOrder: 2, CategorySlug: "medicines", BasePrice: 45, CompareAtPrice: nil, IsAvailable: true, IsActive: true, NameEn: "Vitamin C Tablets", NameAr: "اقراص فيتامين سي", DescriptionEn: "Immune support vitamin tablets", DescriptionAr: "اقراص فيتامين لدعم المناعة", ImageURL: "https://via.placeholder.com/400x300?text=Vitamin+C"},
	{StorePhone: "+20227778888", SortOrder: 3, CategorySlug: "medicines", BasePrice: 120, CompareAtPrice: nil, IsAvailable: true, IsActive: true, NameEn: "First Aid Kit", NameAr: "حقيبة اسعافات اولية", DescriptionEn: "Comprehensive home first aid kit", DescriptionAr: "حقيبة اسعافات اولية منزلية متكاملة", ImageURL: "https://via.placeholder.com/400x300?text=First+Aid+Kit"},
	{StorePhone: "+20227778888", SortOrder: 4, CategorySlug: "medicines", BasePrice: 30, CompareAtPrice: nil, IsAvailable: true, IsActive: true, NameEn: "Hand Sanitizer", NameAr: "معقم اليدين", DescriptionEn: "Alcohol-based hand sanitizer", DescriptionAr: "معقم يدين كحولي", ImageURL: ""},
	{StorePhone: "+20227778888", SortOrder: 5, CategorySlug: "medicines", BasePrice: 85, CompareAtPrice: nil, IsAvailable: true, IsActive: true, NameEn: "Digital Thermometer", NameAr: "ميزان حرارة رقمي", DescriptionEn: "Fast and accurate digital thermometer", DescriptionAr: "ميزان حرارة رقمي سريع ودقيق", ImageURL: ""},

	// Sweet Delights Bakery
	{StorePhone: "+20228889999", SortOrder: 1, CategorySlug: "desserts", BasePrice: 28, CompareAtPrice: nil, IsAvailable: true, IsActive: true, NameEn: "Chocolate Croissant", NameAr: "كرواسون بالشوكولاتة", DescriptionEn: "Flaky croissant filled with chocolate", DescriptionAr: "كرواسون هش محشو بالشوكولاتة", ImageURL: "https://via.placeholder.com/400x300?text=Chocolate+Croissant"},
	{StorePhone: "+20228889999", SortOrder: 2, CategorySlug: "desserts", BasePrice: 55, CompareAtPrice: nil, IsAvailable: true, IsActive: true, NameEn: "Baklava (250g)", NameAr: "بقلاوة (250 جم)", DescriptionEn: "Layered pastry with nuts and syrup", DescriptionAr: "عجينة طبقية بالمكسرات والشيرة", ImageURL: "https://via.placeholder.com/400x300?text=Baklava"},
	{StorePhone: "+20228889999", SortOrder: 3, CategorySlug: "desserts", BasePrice: 45, CompareAtPrice: nil, IsAvailable: true, IsActive: true, NameEn: "Kunafa", NameAr: "كنافة", DescriptionEn: "Traditional cheese kunafa", DescriptionAr: "كنافة بالجبنة على الطريقة التقليدية", ImageURL: "https://via.placeholder.com/400x300?text=Kunafa"},
	{StorePhone: "+20228889999", SortOrder: 4, CategorySlug: "desserts", BasePrice: 22, CompareAtPrice: nil, IsAvailable: true, IsActive: true, NameEn: "Cheese Danish", NameAr: "دانماركي بالجبنة", DescriptionEn: "Buttery pastry with cream cheese", DescriptionAr: "معجنات بالزبدة مع جبنة كريمية", ImageURL: ""},
	{StorePhone: "+20228889999", SortOrder: 5, CategorySlug: "desserts", BasePrice: 30, CompareAtPrice: nil, IsAvailable: true, IsActive: true, NameEn: "Basbousa", NameAr: "بسبوسة", DescriptionEn: "Semolina cake soaked in syrup", DescriptionAr: "كيك سميد مشبع بالشيرة", ImageURL: ""},
}

func SeedMenuItems(db *gorm.DB) (int, error) {
	created := 0

	for _, item := range demoMenuItems {
		storeID, err := findStoreIDByPhone(db, item.StorePhone)
		if err != nil {
			return created, err
		}

		var existing menumodels.MenuItem
		err = db.Where("store_id = ? AND sort_order = ?", storeID, item.SortOrder).First(&existing).Error
		if err == nil {
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return created, fmt.Errorf("failed checking menu item %s #%d: %w", item.StorePhone, item.SortOrder, err)
		}

		var categoryID *uuid.UUID
		if item.CategorySlug != "" {
			cid, err := findCategoryIDBySlug(db, item.CategorySlug)
			if err != nil {
				return created, err
			}
			categoryID = &cid
		}

		menuItem := menumodels.MenuItem{
			StoreID:        storeID,
			CategoryID:     categoryID,
			BasePrice:      item.BasePrice,
			CompareAtPrice: item.CompareAtPrice,
			IsAvailable:    item.IsAvailable,
			IsActive:       item.IsActive,
			SortOrder:      item.SortOrder,
		}

		if err := db.Create(&menuItem).Error; err != nil {
			return created, fmt.Errorf("failed creating menu item %s #%d: %w", item.StorePhone, item.SortOrder, err)
		}

		created++
	}

	return created, nil
}

func SeedMenuItemTranslations(db *gorm.DB) (int, error) {
	created := 0

	for _, item := range demoMenuItems {
		menuItemID, err := findMenuItemIDByStorePhoneAndSortOrder(db, item.StorePhone, item.SortOrder)
		if err != nil {
			return created, err
		}

		translationSpecs := []struct {
			Field string
			Lang  string
			Value string
		}{
			{Field: "name", Lang: "en", Value: item.NameEn},
			{Field: "name", Lang: "ar", Value: item.NameAr},
			{Field: "description", Lang: "en", Value: item.DescriptionEn},
			{Field: "description", Lang: "ar", Value: item.DescriptionAr},
		}

		for _, spec := range translationSpecs {
			var translation menumodels.MenuItemTranslation
			err := db.Where("menu_item_id = ? AND field = ? AND lang = ?", menuItemID, spec.Field, spec.Lang).First(&translation).Error
			if err == nil {
				continue
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return created, fmt.Errorf("failed checking menu translation %s #%d (%s/%s): %w", item.StorePhone, item.SortOrder, spec.Field, spec.Lang, err)
			}

			translation = menumodels.MenuItemTranslation{
				MenuItemID: menuItemID,
				Field:      spec.Field,
				Lang:       spec.Lang,
				Value:      spec.Value,
			}

			if err := db.Create(&translation).Error; err != nil {
				return created, fmt.Errorf("failed creating menu translation %s #%d (%s/%s): %w", item.StorePhone, item.SortOrder, spec.Field, spec.Lang, err)
			}

			created++
		}
	}

	return created, nil
}

func SeedMenuItemImages(db *gorm.DB) (int, error) {
	created := 0

	for _, item := range demoMenuItems {
		if item.ImageURL == "" {
			continue
		}

		menuItemID, err := findMenuItemIDByStorePhoneAndSortOrder(db, item.StorePhone, item.SortOrder)
		if err != nil {
			return created, err
		}

		var image menumodels.MenuItemImage
		err = db.Where("menu_item_id = ? AND is_primary = ?", menuItemID, true).First(&image).Error
		if err == nil {
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return created, fmt.Errorf("failed checking menu image %s #%d: %w", item.StorePhone, item.SortOrder, err)
		}

		image = menumodels.MenuItemImage{
			MenuItemID: menuItemID,
			URL:        item.ImageURL,
			IsPrimary:  true,
			SortOrder:  1,
		}

		if err := db.Create(&image).Error; err != nil {
			return created, fmt.Errorf("failed creating menu image %s #%d: %w", item.StorePhone, item.SortOrder, err)
		}

		created++
	}

	return created, nil
}

func findStoreIDByPhone(db *gorm.DB, phone string) (uuid.UUID, error) {
	var store storemodels.Store
	if err := db.Where("phone = ?", phone).First(&store).Error; err != nil {
		return uuid.Nil, fmt.Errorf("failed finding store %s: %w", phone, err)
	}

	return store.ID, nil
}

func findMenuItemIDByStorePhoneAndSortOrder(db *gorm.DB, storePhone string, sortOrder int) (uuid.UUID, error) {
	storeID, err := findStoreIDByPhone(db, storePhone)
	if err != nil {
		return uuid.Nil, err
	}

	var menuItem menumodels.MenuItem
	if err := db.Where("store_id = ? AND sort_order = ?", storeID, sortOrder).First(&menuItem).Error; err != nil {
		return uuid.Nil, fmt.Errorf("failed finding menu item %s #%d: %w", storePhone, sortOrder, err)
	}

	return menuItem.ID, nil
}

func floatPtr(v float64) *float64 {
	return &v
}
