package seed

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
)

type addressSeed struct {
	UserEmail    string
	Label        string
	AddressLine1 string
	AddressLine2 *string
	City         string
	Country      string
	PostalCode   *string
	Latitude     float64
	Longitude    float64
	IsDefault    bool
}

var demoAddresses = []addressSeed{
	{
		UserEmail:    DemoCustomerEmail,
		Label:        "Home",
		AddressLine1: "12 Nile Street, Apt 3B",
		AddressLine2: strPtr("Building 5"),
		City:         "Cairo",
		Country:      "Egypt",
		PostalCode:   strPtr("11511"),
		Latitude:     30.0626,
		Longitude:    31.2497,
		IsDefault:    true,
	},
	{
		UserEmail:    DemoCustomerEmail,
		Label:        "Work",
		AddressLine1: "88 Tahrir Square",
		AddressLine2: nil,
		City:         "Cairo",
		Country:      "Egypt",
		PostalCode:   strPtr("11511"),
		Latitude:     30.0444,
		Longitude:    31.2357,
		IsDefault:    false,
	},
	{
		UserEmail:    DemoCustomerArEmail,
		Label:        "Home",
		AddressLine1: "25 El Horreya Road",
		AddressLine2: nil,
		City:         "Alexandria",
		Country:      "Egypt",
		PostalCode:   strPtr("21500"),
		Latitude:     31.2156,
		Longitude:    29.9553,
		IsDefault:    true,
	},
	{
		UserEmail:    DemoCustomerArEmail,
		Label:        "Office",
		AddressLine1: "40 Corniche",
		AddressLine2: nil,
		City:         "Alexandria",
		Country:      "Egypt",
		PostalCode:   strPtr("21500"),
		Latitude:     31.2001,
		Longitude:    29.9187,
		IsDefault:    false,
	},
}

func SeedAddresses(db *gorm.DB) (int, error) {
	created := 0

	for _, addressData := range demoAddresses {
		userID, err := findUserIDByEmail(db, addressData.UserEmail)
		if err != nil {
			return created, err
		}

		var existing usermodels.Address
		err = db.Where("user_id = ? AND label = ?", userID, addressData.Label).First(&existing).Error
		if err == nil {
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return created, fmt.Errorf("failed checking address %s for %s: %w", addressData.Label, addressData.UserEmail, err)
		}

		latitude := addressData.Latitude
		longitude := addressData.Longitude

		address := usermodels.Address{
			UserID:       userID,
			Label:        addressData.Label,
			AddressLine1: addressData.AddressLine1,
			AddressLine2: addressData.AddressLine2,
			City:         addressData.City,
			PostalCode:   addressData.PostalCode,
			Country:      addressData.Country,
			Latitude:     &latitude,
			Longitude:    &longitude,
			IsDefault:    addressData.IsDefault,
		}

		if err := db.Create(&address).Error; err != nil {
			return created, fmt.Errorf("failed creating address %s for %s: %w", addressData.Label, addressData.UserEmail, err)
		}

		created++
	}

	return created, nil
}

func strPtr(v string) *string {
	return &v
}
