package seed

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	drivermodels "github.com/robaa12/goorder-backend/internal/modules/driver/models"
)

type driverProfileSeed struct {
	Email               string
	CityNameEn          string
	AvailabilityStatus  drivermodels.AvailabilityStatus
	MaxConcurrentOrders int
	PlatformCommission  float64
	VehicleType         string
	LicensePlate        string
}

var demoDriverProfiles = []driverProfileSeed{
	{
		Email:               DemoDriverEmail,
		CityNameEn:          SeedCityEnglishName,
		AvailabilityStatus:  drivermodels.StatusOnline,
		MaxConcurrentOrders: 3,
		PlatformCommission:  15,
		VehicleType:         "motorcycle",
		LicensePlate:        "ABC-1234",
	},
	{
		Email:               DemoDriver2Email,
		CityNameEn:          SeedCityEnglishName,
		AvailabilityStatus:  drivermodels.StatusOffline,
		MaxConcurrentOrders: 5,
		PlatformCommission:  12,
		VehicleType:         "car",
		LicensePlate:        "XYZ-5678",
	},
	{
		Email:               DemoDriver3Email,
		CityNameEn:          SeedCityEnglishName,
		AvailabilityStatus:  drivermodels.StatusOnline,
		MaxConcurrentOrders: 2,
		PlatformCommission:  18,
		VehicleType:         "bicycle",
		LicensePlate:        "N/A",
	},
}

func SeedDriverProfiles(db *gorm.DB) (int, error) {
	created := 0

	for _, profile := range demoDriverProfiles {
		userID, err := findUserIDByEmail(db, profile.Email)
		if err != nil {
			return created, err
		}

		var existing drivermodels.DriverProfile
		err = db.Where("user_id = ?", userID).First(&existing).Error
		if err == nil {
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return created, fmt.Errorf("failed checking driver profile for %s: %w", profile.Email, err)
		}

		cityID, err := findCityIDByEnglishName(db, profile.CityNameEn)
		if err != nil {
			return created, err
		}

		vehicleType := profile.VehicleType
		licensePlate := profile.LicensePlate
		commission := profile.PlatformCommission

		driverProfile := drivermodels.DriverProfile{
			UserID:              userID,
			AssignedCityID:      &cityID,
			MaxConcurrentOrders: profile.MaxConcurrentOrders,
			AvailabilityStatus:  profile.AvailabilityStatus,
			PlatformCommission:  &commission,
			VehicleType:         &vehicleType,
			LicensePlate:        &licensePlate,
		}

		if err := db.Create(&driverProfile).Error; err != nil {
			return created, fmt.Errorf("failed creating driver profile for %s: %w", profile.Email, err)
		}

		created++
	}

	return created, nil
}
