package seed

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/robaa12/goorder-backend/internal/common/models"
	menumodels "github.com/robaa12/goorder-backend/internal/modules/menu/models"
	ordermodels "github.com/robaa12/goorder-backend/internal/modules/order/models"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
)

type orderItemSeed struct {
	SortOrder int
	Quantity  int
}

type orderTemplateSeed struct {
	CustomerEmail  string
	AddressLabel   string
	StorePhone     string
	Status         ordermodels.OrderStatus
	PaymentStatus  ordermodels.PaymentStatus
	PaymentMethod  ordermodels.PaymentMethod
	DeliveryFee    float64
	TaxAmount      float64
	DiscountAmount float64
	DeliveryNotes  *string
	CancelReason   *string
	Items          []orderItemSeed
}

var demoOrderTemplates = []orderTemplateSeed{
	{
		CustomerEmail:  DemoCustomerEmail,
		AddressLabel:   "Home",
		StorePhone:     "+20223334444",
		Status:         ordermodels.StatusPending,
		PaymentStatus:  ordermodels.PaymentPending,
		PaymentMethod:  ordermodels.PaymentMethodCash,
		DeliveryFee:    15,
		TaxAmount:      6,
		DiscountAmount: 0,
		DeliveryNotes:  strPtr("Please call before arriving."),
		Items: []orderItemSeed{
			{SortOrder: 1, Quantity: 1},
			{SortOrder: 2, Quantity: 1},
		},
	},
	{
		CustomerEmail:  DemoCustomerEmail,
		AddressLabel:   "Work",
		StorePhone:     "+20335556666",
		Status:         ordermodels.StatusConfirmed,
		PaymentStatus:  ordermodels.PaymentPending,
		PaymentMethod:  ordermodels.PaymentMethodCash,
		DeliveryFee:    10,
		TaxAmount:      4,
		DiscountAmount: 3,
		DeliveryNotes:  strPtr("No onions, please."),
		Items: []orderItemSeed{
			{SortOrder: 1, Quantity: 1},
			{SortOrder: 4, Quantity: 1},
		},
	},
	{
		CustomerEmail:  DemoCustomerArEmail,
		AddressLabel:   "Home",
		StorePhone:     "+20226667777",
		Status:         ordermodels.StatusPreparing,
		PaymentStatus:  ordermodels.PaymentPaid,
		PaymentMethod:  ordermodels.PaymentMethodCard,
		DeliveryFee:    12,
		TaxAmount:      5,
		DiscountAmount: 4,
		DeliveryNotes:  strPtr("يرجى الاتصال قبل الوصول."),
		Items: []orderItemSeed{
			{SortOrder: 1, Quantity: 1},
			{SortOrder: 3, Quantity: 2},
		},
	},
	{
		CustomerEmail:  DemoCustomerArEmail,
		AddressLabel:   "Office",
		StorePhone:     "+20226667777",
		Status:         ordermodels.StatusOutForDelivery,
		PaymentStatus:  ordermodels.PaymentPaid,
		PaymentMethod:  ordermodels.PaymentMethodCard,
		DeliveryFee:    12,
		TaxAmount:      5,
		DiscountAmount: 4,
		DeliveryNotes:  strPtr("Leave at the door."),
		Items: []orderItemSeed{
			{SortOrder: 2, Quantity: 2},
			{SortOrder: 5, Quantity: 1},
		},
	},
	{
		CustomerEmail:  DemoCustomerEmail,
		AddressLabel:   "Home",
		StorePhone:     "+20228889999",
		Status:         ordermodels.StatusDelivered,
		PaymentStatus:  ordermodels.PaymentPaid,
		PaymentMethod:  ordermodels.PaymentMethodCash,
		DeliveryFee:    8,
		TaxAmount:      3,
		DiscountAmount: 2,
		DeliveryNotes:  strPtr("Ring the bell once."),
		Items: []orderItemSeed{
			{SortOrder: 1, Quantity: 2},
			{SortOrder: 5, Quantity: 1},
		},
	},
	{
		CustomerEmail:  DemoCustomerArEmail,
		AddressLabel:   "Home",
		StorePhone:     "+20227778888",
		Status:         ordermodels.StatusCancelled,
		PaymentStatus:  ordermodels.PaymentRefunded,
		PaymentMethod:  ordermodels.PaymentMethodCard,
		DeliveryFee:    5,
		TaxAmount:      2,
		DiscountAmount: 0,
		CancelReason:   strPtr("Customer changed mind"),
		Items: []orderItemSeed{
			{SortOrder: 1, Quantity: 1},
			{SortOrder: 2, Quantity: 1},
		},
	},
}

func SeedOrders(db *gorm.DB) (int, error) {
	driverEmails := []string{DemoDriverEmail, DemoDriver2Email, DemoDriver3Email}
	driverIDs := make([]uuid.UUID, 0, len(driverEmails))
	for _, driverEmail := range driverEmails {
		driverID, err := findUserIDByEmail(db, driverEmail)
		if err != nil {
			return 0, err
		}
		driverIDs = append(driverIDs, driverID)
	}

	created := 0
	for templateIndex, template := range demoOrderTemplates {
		customerID, err := findUserIDByEmail(db, template.CustomerEmail)
		if err != nil {
			return created, err
		}

		addressID, err := resolveAddressForOrder(db, customerID, template.AddressLabel)
		if err != nil {
			return created, err
		}

		orderNumber := fmt.Sprintf("DEMO-ORD-%04d", templateIndex+1)

		var existing ordermodels.Order
		err = db.Where("order_number = ?", orderNumber).First(&existing).Error
		if err == nil {
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return created, fmt.Errorf("failed checking order %s: %w", orderNumber, err)
		}

		storeID, err := findStoreIDByPhone(db, template.StorePhone)
		if err != nil {
			return created, err
		}

		items, itemsTotal, err := buildOrderItems(db, template.StorePhone, template.Items)
		if err != nil {
			return created, err
		}

		totalAmount := itemsTotal + template.DeliveryFee + template.TaxAmount - template.DiscountAmount

		createdAt := time.Now().Add(-time.Duration(templateIndex+2) * 6 * time.Hour)
		updatedAt := createdAt.Add(35 * time.Minute)

		var paymentRef []byte
		if template.PaymentMethod == ordermodels.PaymentMethodCard {
			paymentRefMap := map[string]any{
				"provider":       "paymob",
				"reference":      orderNumber,
				"transaction_id": fmt.Sprintf("TXN-%04d", templateIndex+1),
				"status":         string(template.PaymentStatus),
			}
			paymentRef, _ = json.Marshal(paymentRefMap)
		}

		order := ordermodels.Order{
			OrderNumber:    orderNumber,
			CustomerID:     customerID,
			StoreID:        storeID,
			AddressID:      addressID,
			Status:         template.Status,
			PaymentStatus:  template.PaymentStatus,
			PaymentMethod:  template.PaymentMethod,
			PaymentRef:     paymentRef,
			ItemsTotal:     itemsTotal,
			DeliveryFee:    template.DeliveryFee,
			TaxAmount:      template.TaxAmount,
			DiscountAmount: template.DiscountAmount,
			TotalAmount:    totalAmount,
			DeliveryNotes:  template.DeliveryNotes,
			BaseModel: models.BaseModel{
				CreatedAt: createdAt,
				UpdatedAt: updatedAt,
			},
		}

		if template.Status == ordermodels.StatusOutForDelivery || template.Status == ordermodels.StatusDelivered {
			driverID := driverIDs[templateIndex%len(driverIDs)]
			order.DriverID = &driverID
		}

		if template.Status == ordermodels.StatusCancelled {
			cancelledAt := createdAt.Add(20 * time.Minute)
			order.CancelledAt = &cancelledAt
			order.CancelReason = template.CancelReason
		}

		if err := db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Create(&order).Error; err != nil {
				return fmt.Errorf("failed creating order %s: %w", orderNumber, err)
			}

			for i := range items {
				items[i].OrderID = order.ID
				if err := tx.Create(&items[i]).Error; err != nil {
					return fmt.Errorf("failed creating order item for %s: %w", orderNumber, err)
				}
			}

			return nil
		}); err != nil {
			return created, err
		}

		created++
	}

	return created, nil
}

func resolveAddressForOrder(db *gorm.DB, userID uuid.UUID, preferredLabel string) (uuid.UUID, error) {
	if preferredLabel != "" {
		var byLabel usermodels.Address
		err := db.Where("user_id = ? AND label = ?", userID, preferredLabel).First(&byLabel).Error
		if err == nil {
			return byLabel.ID, nil
		}
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return uuid.Nil, fmt.Errorf("failed checking address label %s for user %s: %w", preferredLabel, userID, err)
		}
	}

	return ensureAddressForUser(db, userID)
}

func ensureAddressForUser(db *gorm.DB, userID uuid.UUID) (uuid.UUID, error) {
	var address usermodels.Address
	err := db.Where("user_id = ?", userID).Order("is_default DESC, created_at ASC").First(&address).Error
	if err == nil {
		return address.ID, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return uuid.Nil, fmt.Errorf("failed checking address for user %s: %w", userID, err)
	}

	lat := 30.0444
	lng := 31.2357

	seedAddress := usermodels.Address{
		UserID:       userID,
		Label:        "Seed Home",
		AddressLine1: "100 Seed Street",
		City:         "Cairo",
		Country:      "Egypt",
		Latitude:     &lat,
		Longitude:    &lng,
		IsDefault:    true,
	}

	if err := db.Create(&seedAddress).Error; err != nil {
		return uuid.Nil, fmt.Errorf("failed creating seed address for user %s: %w", userID, err)
	}

	return seedAddress.ID, nil
}

func buildOrderItems(db *gorm.DB, storePhone string, itemSeeds []orderItemSeed) ([]ordermodels.OrderItem, float64, error) {
	items := make([]ordermodels.OrderItem, 0, len(itemSeeds))
	itemsTotal := 0.0

	for _, itemSeed := range itemSeeds {
		menuItemID, err := findMenuItemIDByStorePhoneAndSortOrder(db, storePhone, itemSeed.SortOrder)
		if err != nil {
			return nil, 0, err
		}

		var menuItem menumodels.MenuItem
		if err := db.Where("id = ?", menuItemID).First(&menuItem).Error; err != nil {
			return nil, 0, fmt.Errorf("failed finding menu item %s #%d: %w", storePhone, itemSeed.SortOrder, err)
		}

		itemName, err := findMenuItemNameEN(db, menuItemID)
		if err != nil {
			return nil, 0, err
		}

		imageURL, err := findMenuItemPrimaryImageURL(db, menuItemID)
		if err != nil {
			return nil, 0, err
		}

		unitPrice := menuItem.BasePrice
		totalPrice := unitPrice * float64(itemSeed.Quantity)
		itemsTotal += totalPrice

		items = append(items, ordermodels.OrderItem{
			MenuItemID:  &menuItemID,
			Quantity:    itemSeed.Quantity,
			UnitPrice:   unitPrice,
			TotalPrice:  totalPrice,
			ItemName:    itemName,
			ItemDetails: fmt.Sprintf("Demo seeded item x%d", itemSeed.Quantity),
			ImageURL:    imageURL,
		})
	}

	return items, itemsTotal, nil
}

func findMenuItemNameEN(db *gorm.DB, menuItemID uuid.UUID) (string, error) {
	var translation menumodels.MenuItemTranslation
	err := db.Where("menu_item_id = ? AND field = ? AND lang = ?", menuItemID, "name", "en").First(&translation).Error
	if err == nil {
		return translation.Value, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return "", fmt.Errorf("failed fetching menu item translation %s: %w", menuItemID, err)
	}

	return "Demo Item", nil
}

func findMenuItemPrimaryImageURL(db *gorm.DB, menuItemID uuid.UUID) (string, error) {
	var image menumodels.MenuItemImage
	err := db.Where("menu_item_id = ? AND is_primary = ?", menuItemID, true).First(&image).Error
	if err == nil {
		return image.URL, nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}

	return "", fmt.Errorf("failed fetching menu item image %s: %w", menuItemID, err)
}
