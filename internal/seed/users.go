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

	demoUsers := []demoUserSeed{
		{
			Email:     DemoCustomerEmail,
			FirstName: "Ahmed",
			LastName:  "Hassan",
			Role:      usermodels.RoleCustomer,
			Language:  "en",
			Phone:     DemoCustomerPhone,
		},
		{
			Email:     DemoCustomerArEmail,
			FirstName: "Fatima",
			LastName:  "Ali",
			Role:      usermodels.RoleCustomer,
			Language:  "ar",
			Phone:     DemoCustomerArPhone,
		},
		{
			Email:     DemoOwnerEmail,
			FirstName: "Mohamed",
			LastName:  "Ibrahim",
			Role:      usermodels.RoleStoreOwner,
			Language:  "en",
			Phone:     DemoOwnerPhone,
		},
		{
			Email:     DemoOwner2Email,
			FirstName: "Sarah",
			LastName:  "Mahmoud",
			Role:      usermodels.RoleStoreOwner,
			Language:  "ar",
			Phone:     DemoOwner2Phone,
		},
		{
			Email:     DemoOwner3Email,
			FirstName: "Omar",
			LastName:  "Khalil",
			Role:      usermodels.RoleStoreOwner,
			Language:  "en",
			Phone:     DemoOwner3Phone,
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

	created := 0
	for _, demoUser := range demoUsers {
		var existing usermodels.User
		err := db.Where("email = ?", demoUser.Email).First(&existing).Error
		if err == nil {
			continue
		}
		if err != nil && err != gorm.ErrRecordNotFound {
			return created, fmt.Errorf("failed to check existing user %s: %w", demoUser.Email, err)
		}

		phone := demoUser.Phone
		user := usermodels.User{
			Email:         demoUser.Email,
			Phone:         &phone,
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
