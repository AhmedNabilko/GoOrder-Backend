package seed

import (
	"fmt"

	"gorm.io/gorm"

	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
	"github.com/robaa12/goorder-backend/internal/pkg/hash"
)

type demoUserSeed struct {
	Email     string
	FirstName string
	LastName  string
	Role      usermodels.UserRole
	Language  string
	Phone     string
}

func SeedUsers(db *gorm.DB) (int, error) {
	hashedPassword, err := hash.HashPassword(DemoPassword)
	if err != nil {
		return 0, fmt.Errorf("failed to hash demo password: %w", err)
	}

	storeSeeds, err := loadStoresFromJSON()
	if err != nil {
		return 0, fmt.Errorf("failed to load stores.json for store owners: %w", err)
	}

	demoUsers := []demoUserSeed{
		{
			Email:     DemoCustomerEmail,
			FirstName: "Ismael",
			LastName:  "Kanabawy",
			Role:      usermodels.RoleCustomer,
			Language:  "en",
			Phone:     DemoCustomerPhone,
		},
		{
			Email:     DemoCustomerArEmail,
			FirstName: "Mohamed",
			LastName:  "Sonbol",
			Role:      usermodels.RoleCustomer,
			Language:  "ar",
			Phone:     DemoCustomerArPhone,
		},
		{
			Email:     DemoOwnerEmail,
			FirstName: "Othman",
			LastName:  "Shesha",
			Role:      usermodels.RoleStoreOwner,
			Language:  "en",
			Phone:     DemoOwnerPhone,
		},
		{
			Email:     DemoOwner2Email,
			FirstName: "Khedr",
			LastName:  "Karaweta",
			Role:      usermodels.RoleStoreOwner,
			Language:  "ar",
			Phone:     DemoOwner2Phone,
		},
		{
			Email:     DemoOwner3Email,
			FirstName: "Khaled",
			LastName:  "Kashmery",
			Role:      usermodels.RoleStoreOwner,
			Language:  "en",
			Phone:     DemoOwner3Phone,
		},
		{
			Email:     DemoOwner4Email,
			FirstName: "Ismael",
			LastName:  "Kanabawy",
			Role:      usermodels.RoleStoreOwner,
			Language:  "en",
			Phone:     DemoOwner4Phone,
		},
		{
			Email:     DemoOwner5Email,
			FirstName: "Adel",
			LastName:  "Shakal",
			Role:      usermodels.RoleStoreOwner,
			Language:  "en",
			Phone:     DemoOwner5Phone,
		},
		{
			Email:     DemoDriverEmail,
			FirstName: "Khaled",
			LastName:  "Samir",
			Role:      usermodels.RoleDriver,
			Language:  "en",
			Phone:     DemoDriverPhone,
		},
		{
			Email:     DemoDriver2Email,
			FirstName: "Leila",
			LastName:  "Abdullah",
			Role:      usermodels.RoleDriver,
			Language:  "ar",
			Phone:     DemoDriver2Phone,
		},
		{
			Email:     DemoDriver3Email,
			FirstName: "Youssef",
			LastName:  "Nabil",
			Role:      usermodels.RoleDriver,
			Language:  "en",
			Phone:     DemoDriver3Phone,
		},
		{
			Email:     DemoAdminEmail,
			FirstName: "System",
			LastName:  "Admin",
			Role:      usermodels.RoleAdmin,
			Language:  "en",
			Phone:     DemoAdminPhone,
		},
	}

	for index, storeData := range storeSeeds {
		demoUsers = append(demoUsers, demoUserSeed{
			Email:     storeData.OwnerEmail,
			FirstName: fmt.Sprintf("Store %03d", index+1),
			LastName:  "Owner",
			Role:      usermodels.RoleStoreOwner,
			Language:  "en",
			Phone:     storeOwnerPhoneForIndex(index),
		})
	}

	created := 0
	for _, demoUser := range demoUsers {
		var existing usermodels.User
		err := db.Where("email = ?", demoUser.Email).First(&existing).Error
		if err == nil {
			continue
		}
		if err != gorm.ErrRecordNotFound {
			return created, fmt.Errorf("failed to check existing user %s: %w", demoUser.Email, err)
		}

		phone := demoUser.Phone
		user := usermodels.User{
			Email:         demoUser.Email,
			Phone:         phone,
			PasswordHash:  hashedPassword,
			FirstName:     demoUser.FirstName,
			LastName:      demoUser.LastName,
			Role:          demoUser.Role,
			Status:        usermodels.StatusActive,
			Provider:      usermodels.ProviderLocal,
			Language:      demoUser.Language,
			EmailVerified: true,
			PhoneVerified: true,
		}

		if err := db.Create(&user).Error; err != nil {
			return created, fmt.Errorf("failed to create user %s: %w", demoUser.Email, err)
		}

		created++
	}

	return created, nil
}
