package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	authmodels "github.com/robaa12/goorder-backend/internal/modules/auth/models"
	authRepo "github.com/robaa12/goorder-backend/internal/modules/auth/repository"
	"github.com/robaa12/goorder-backend/internal/modules/user/dto"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
	"gorm.io/gorm"
)

// UserRepository handles database operations for users
type UserRepository struct {
	db               *gorm.DB
	verificationRepo *authRepo.VerificationRepository
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *gorm.DB, verificationRepo *authRepo.VerificationRepository) *UserRepository {
	return &UserRepository{
		db:               db,
		verificationRepo: verificationRepo,
	}
}

// Create creates a new user in the database
func (r *UserRepository) Create(user *usermodels.User) error {
	if err := r.db.Create(user).Error; err != nil {
		return apperrors.InternalServerError("Failed to create user", err)
	}
	return nil
}

// FindByID finds a user by ID
func (r *UserRepository) FindByID(id uuid.UUID) (*usermodels.User, error) {
	var user usermodels.User
	err := r.db.Where("id = ?", id).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, apperrors.InternalServerError("Failed to find user", err)
	}
	return &user, nil
}

// FindByEmail finds a user by email
func (r *UserRepository) FindByEmail(email string) (*usermodels.User, error) {
	var user usermodels.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, apperrors.InternalServerError("Failed to find user", err)
	}
	return &user, nil
}

// FindByPhone finds a user by phone number
func (r *UserRepository) FindByPhone(phone string) (*usermodels.User, error) {
	var user usermodels.User
	err := r.db.Where("phone = ?", phone).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, apperrors.InternalServerError("Failed to find user", err)
	}
	return &user, nil
}

// Update updates an existing user
func (r *UserRepository) Update(user *usermodels.User) error {
	if err := r.db.Save(user).Error; err != nil {
		return apperrors.InternalServerError("Failed to update user", err)
	}
	return nil
}

// UpdateFields updates specific fields of a user
func (r *UserRepository) UpdateFields(id uuid.UUID, fields map[string]interface{}) error {
	if err := r.db.Model(&usermodels.User{}).Where("id = ?", id).Updates(fields).Error; err != nil {
		return apperrors.InternalServerError("Failed to update user fields", err)
	}
	return nil
}

// Delete soft deletes a user
func (r *UserRepository) Delete(id uuid.UUID) error {
	if err := r.db.Delete(&usermodels.User{}, id).Error; err != nil {
		return apperrors.InternalServerError("Failed to delete user", err)
	}
	return nil
}

// HardDelete permanently deletes a user from the database
func (r *UserRepository) HardDelete(id uuid.UUID) error {
	if err := r.db.Unscoped().Delete(&usermodels.User{}, id).Error; err != nil {
		return apperrors.InternalServerError("Failed to delete user", err)
	}
	return nil
}

// SelfDeleteAccount anonymizes and soft-deletes a user while removing related user-owned data.
// Orders are preserved by design because the user row is soft-deleted, not hard-deleted.
func (r *UserRepository) SelfDeleteAccount(id uuid.UUID) error {
	now := time.Now().UTC()

	rawID := strings.ReplaceAll(id.String(), "-", "")
	if len(rawID) < 17 {
		return apperrors.BadRequest("Invalid user ID", nil)
	}

	anonymizedEmail := fmt.Sprintf("deleted+%s@goorder.local", id.String())
	anonymizedPhone := fmt.Sprintf("del%s", rawID[:17])
	anonymizedPassword := fmt.Sprintf("deleted-account-%s", id.String())

	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", id).Delete(&usermodels.UserSession{}).Error; err != nil {
			return apperrors.InternalServerError("Failed to delete user sessions", err)
		}

		if err := tx.Exec(
			"UPDATE user_fcm_tokens SET deleted_at = ? WHERE user_id = ? AND deleted_at IS NULL",
			now,
			id,
		).Error; err != nil {
			return apperrors.InternalServerError("Failed to delete user FCM tokens", err)
		}

		if err := tx.Exec(
			"UPDATE addresses SET is_default = false, deleted_at = ? WHERE user_id = ? AND deleted_at IS NULL",
			now,
			id,
		).Error; err != nil {
			return apperrors.InternalServerError("Failed to delete user addresses", err)
		}

		if err := tx.Exec(
			"UPDATE user_cards SET is_default = false, deleted_at = ? WHERE user_id = ? AND deleted_at IS NULL",
			now,
			id,
		).Error; err != nil {
			return apperrors.InternalServerError("Failed to delete user cards", err)
		}

		if err := tx.Exec(
			"UPDATE carts SET deleted_at = ? WHERE customer_id = ? AND deleted_at IS NULL",
			now,
			id,
		).Error; err != nil {
			return apperrors.InternalServerError("Failed to delete user cart", err)
		}

		if err := tx.Exec(
			"UPDATE user_preferences SET deleted_at = ? WHERE user_id = ? AND deleted_at IS NULL",
			now,
			id,
		).Error; err != nil {
			return apperrors.InternalServerError("Failed to delete user preferences", err)
		}

		if err := tx.Exec(
			"UPDATE driver_profiles SET deleted_at = ? WHERE user_id = ? AND deleted_at IS NULL",
			now,
			id,
		).Error; err != nil {
			return apperrors.InternalServerError("Failed to delete driver profile", err)
		}

		if err := tx.Exec("DELETE FROM oauth_providers WHERE user_id = ?", id).Error; err != nil {
			return apperrors.InternalServerError("Failed to delete OAuth providers", err)
		}

		if err := tx.Exec("DELETE FROM user_otps WHERE user_id = ?", id).Error; err != nil {
			return apperrors.InternalServerError("Failed to delete user OTP records", err)
		}

		if err := tx.Model(&usermodels.User{}).
			Where("id = ?", id).
			Updates(map[string]interface{}{
				"email":          anonymizedEmail,
				"phone":          anonymizedPhone,
				"password_hash":  anonymizedPassword,
				"first_name":     "Deleted",
				"last_name":      "User",
				"status":         usermodels.StatusInactive,
				"email_verified": false,
				"phone_verified": false,
				"avatar":         nil,
				"provider_id":    nil,
				"date_of_birth":  nil,
				"gender":         nil,
				"street":         nil,
				"city":           nil,
				"state":          nil,
				"postal_code":    nil,
				"country":        nil,
				"latitude":       nil,
				"longitude":      nil,
				"last_login_at":  nil,
				"token_version":  gorm.Expr("token_version + 1"),
				"updated_at":     now,
			}).Error; err != nil {
			return apperrors.InternalServerError("Failed to anonymize user account", err)
		}

		if err := tx.Delete(&usermodels.User{}, id).Error; err != nil {
			return apperrors.InternalServerError("Failed to delete user", err)
		}

		return nil
	})
}

// List retrieves users with pagination and optional filters
func (r *UserRepository) List(offset, limit int, filters map[string]interface{}) ([]*usermodels.User, int64, error) {
	var users []*usermodels.User
	var total int64

	query := r.db.Model(&usermodels.User{})

	if filters != nil {
		if role, ok := filters["role"]; ok {
			query = query.Where("role = ?", role)
		}
		if status, ok := filters["status"]; ok {
			query = query.Where("status = ?", status)
		}
		if provider, ok := filters["provider"]; ok {
			query = query.Where("provider = ?", provider)
		}
		if emailVerified, ok := filters["email_verified"]; ok {
			query = query.Where("email_verified = ?", emailVerified)
		}
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, apperrors.InternalServerError("Failed to count users", err)
	}

	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&users).Error; err != nil {
		return nil, 0, apperrors.InternalServerError("Failed to list users", err)
	}

	return users, total, nil
}

// ExistsByEmail checks if a user with the given email exists
func (r *UserRepository) ExistsByEmail(email string) (bool, error) {
	var count int64
	if err := r.db.Model(&usermodels.User{}).Where("email = ?", email).Count(&count).Error; err != nil {
		return false, apperrors.InternalServerError("Failed to check email existence", err)
	}
	return count > 0, nil
}

// ExistsByPhone checks if a user with the given phone exists
func (r *UserRepository) ExistsByPhone(phone string) (bool, error) {
	var count int64
	if err := r.db.Model(&usermodels.User{}).Where("phone = ?", phone).Count(&count).Error; err != nil {
		return false, apperrors.InternalServerError("Failed to check phone existence", err)
	}
	return count > 0, nil
}

// CreateWithTx creates a new user using the provided transaction.
func (r *UserRepository) CreateWithTx(tx *gorm.DB, user *usermodels.User) error {
	if err := tx.Create(user).Error; err != nil {
		return apperrors.InternalServerError("Failed to create user", err)
	}
	return nil
}

// RegisterWithOTP registers a user with OTP in a transaction, including email sending.
func (r *UserRepository) RegisterWithOTP(user *usermodels.User, otp *authmodels.UserOTP, sendEmail func() error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := r.CreateWithTx(tx, user); err != nil {
			return err
		}

		otp.UserID = user.ID

		if err := r.verificationRepo.ExpireAllByUserIDWithTx(tx, user.ID); err != nil {
			return err
		}

		if err := r.verificationRepo.CreateWithTx(tx, otp); err != nil {
			return err
		}

		if err := sendEmail(); err != nil {
			return apperrors.InternalServerError("Failed to send verification email", err)
		}

		return nil
	})
}

// ResendVerificationOTP creates a new verification OTP and sends it in a transaction.
func (r *UserRepository) ResendVerificationOTP(user *usermodels.User, otp *authmodels.UserOTP, sendFn func() error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		otp.UserID = user.ID

		if err := r.verificationRepo.ExpireAllByUserIDWithTx(tx, user.ID); err != nil {
			return err
		}

		if err := r.verificationRepo.CreateWithTx(tx, otp); err != nil {
			return err
		}

		if err := sendFn(); err != nil {
			return apperrors.InternalServerError("Failed to send verification code", err)
		}

		return nil
	})
}

// UpdateLastLogin updates the last login timestamp
func (r *UserRepository) UpdateLastLogin(id uuid.UUID) error {
	if err := r.db.Model(&usermodels.User{}).Where("id = ?", id).Update("last_login_at", gorm.Expr("NOW()")).Error; err != nil {
		return apperrors.InternalServerError("Failed to update last login", err)
	}
	return nil
}

// VerifyEmail marks the user's email as verified
func (r *UserRepository) VerifyEmail(id uuid.UUID) error {
	if err := r.db.Model(&usermodels.User{}).Where("id = ?", id).Update("email_verified", true).Error; err != nil {
		return apperrors.InternalServerError("Failed to verify email", err)
	}
	return nil
}

// VerifyPhone marks the user's phone as verified
func (r *UserRepository) VerifyPhone(id uuid.UUID) error {
	if err := r.db.Model(&usermodels.User{}).Where("id = ?", id).Update("phone_verified", true).Error; err != nil {
		return apperrors.InternalServerError("Failed to verify phone", err)
	}
	return nil
}

// UpdateStatus updates the user's status
func (r *UserRepository) UpdateStatus(id uuid.UUID, status usermodels.UserStatus) error {
	if err := r.db.Model(&usermodels.User{}).Where("id = ?", id).Update("status", status).Error; err != nil {
		return apperrors.InternalServerError("Failed to update user status", err)
	}
	return nil
}

// CountByRole counts users by role
func (r *UserRepository) CountByRole(role usermodels.UserRole) (int64, error) {
	var count int64
	if err := r.db.Model(&usermodels.User{}).Where("role = ?", role).Count(&count).Error; err != nil {
		return 0, apperrors.InternalServerError("Failed to count users by role", err)
	}
	return count, nil
}

// CountByStatus counts users by status
func (r *UserRepository) CountByStatus(status usermodels.UserStatus) (int64, error) {
	var count int64
	if err := r.db.Model(&usermodels.User{}).Where("status = ?", status).Count(&count).Error; err != nil {
		return 0, apperrors.InternalServerError("Failed to count users by status", err)
	}
	return count, nil
}

func (r *UserRepository) CreateAddress(address *usermodels.Address) error {
	if err := r.db.Create(address).Error; err != nil {
		return apperrors.InternalServerError("Failed to create address", err)
	}
	return nil
}

func (r *UserRepository) FindAddressByID(id uuid.UUID) (*usermodels.Address, error) {
	var address usermodels.Address
	err := r.db.Where("id = ?", id).First(&address).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, apperrors.InternalServerError("Failed to find address", err)
	}

	return &address, nil
}

func (r *UserRepository) FindAddressesByUserID(userID uuid.UUID) ([]*usermodels.Address, error) {
	var addresses []*usermodels.Address
	if err := r.db.Where("user_id = ?", userID).Order("is_default DESC, created_at DESC").Find(&addresses).Error; err != nil {
		return nil, apperrors.InternalServerError("Failed to list addresses", err)
	}

	return addresses, nil
}

func (r *UserRepository) UpdateAddress(address *usermodels.Address) error {
	if err := r.db.Save(address).Error; err != nil {
		return apperrors.InternalServerError("Failed to update address", err)
	}
	return nil
}

func (r *UserRepository) DeleteAddress(id uuid.UUID) error {
	if err := r.db.Delete(&usermodels.Address{}, id).Error; err != nil {
		return apperrors.InternalServerError("Failed to delete address", err)
	}
	return nil
}

func (r *UserRepository) UnsetDefaultAddresses(userID uuid.UUID) error {
	if err := r.db.Model(&usermodels.Address{}).Where("user_id = ?", userID).Update("is_default", false).Error; err != nil {
		return apperrors.InternalServerError("Failed to unset default addresses", err)
	}
	return nil
}

func (r *UserRepository) CreateCard(card *usermodels.Card) error {
	if err := r.db.Create(card).Error; err != nil {
		return apperrors.InternalServerError("Failed to create card", err)
	}
	return nil
}

func (r *UserRepository) FindCardByID(id uuid.UUID) (*usermodels.Card, error) {
	var card usermodels.Card
	err := r.db.Where("id = ?", id).First(&card).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, apperrors.InternalServerError("Failed to find card", err)
	}
	return &card, nil
}

func (r *UserRepository) FindCardsByUserID(userID uuid.UUID) ([]*usermodels.Card, error) {
	var cards []*usermodels.Card
	if err := r.db.Where("user_id = ?", userID).Order("is_default DESC, created_at DESC").Find(&cards).Error; err != nil {
		return nil, apperrors.InternalServerError("Failed to list cards", err)
	}
	return cards, nil
}

func (r *UserRepository) UpdateCard(card *usermodels.Card) error {
	if err := r.db.Save(card).Error; err != nil {
		return apperrors.InternalServerError("Failed to update card", err)
	}
	return nil
}

func (r *UserRepository) DeleteCard(id uuid.UUID) error {
	if err := r.db.Delete(&usermodels.Card{}, id).Error; err != nil {
		return apperrors.InternalServerError("Failed to delete card", err)
	}
	return nil
}

func (r *UserRepository) UnsetDefaultCards(userID uuid.UUID) error {
	if err := r.db.Model(&usermodels.Card{}).Where("user_id = ?", userID).Update("is_default", false).Error; err != nil {
		return apperrors.InternalServerError("Failed to unset default cards", err)
	}
	return nil
}

// FindDriverProfileByUserID queries the driver_profiles table for a user's
// driver profile. Returns nil, nil when no profile exists.
func (r *UserRepository) FindDriverProfileByUserID(userID uuid.UUID) (*DriverProfileRow, error) {
	var dp DriverProfileRow
	err := r.db.Table("driver_profiles").
		Select("assigned_city_id, max_concurrent_orders, availability_status, platform_commission, vehicle_type, license_plate, id_image_front, id_image_back, driving_licence_image").
		Where("user_id = ? AND deleted_at IS NULL", userID).
		Order("updated_at DESC, created_at DESC, id DESC").
		First(&dp).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, apperrors.InternalServerError("Failed to fetch driver profile", err)
	}
	return &dp, nil
}

// DriverProfileRow is a lightweight scan target for cross-module driver profile queries.
type DriverProfileRow struct {
	AssignedCityID      *uuid.UUID `gorm:"column:assigned_city_id"`
	MaxConcurrentOrders int        `gorm:"column:max_concurrent_orders"`
	AvailabilityStatus  string     `gorm:"column:availability_status"`
	PlatformCommission  *float64   `gorm:"column:platform_commission"`
	VehicleType         *string    `gorm:"column:vehicle_type"`
	LicensePlate        *string    `gorm:"column:license_plate"`
	IDImageFront        *string    `gorm:"column:id_image_front"`
	IDImageBack         *string    `gorm:"column:id_image_back"`
	DrivingLicenceImage *string    `gorm:"column:driving_licence_image"`
}

// IsDriverProfileComplete checks if a driver profile has all required fields filled.
// Images are NOT required for completion status.
func IsDriverProfileComplete(p *DriverProfileRow) bool {
	if p == nil {
		return false
	}
	return p.AssignedCityID != nil &&
		p.MaxConcurrentOrders > 0 &&
		p.PlatformCommission != nil &&
		p.VehicleType != nil && *p.VehicleType != "" &&
		p.LicensePlate != nil && *p.LicensePlate != ""
}

// FindCityNameByID looks up the translated name for a city from city_translations.
// It returns the value for the requested lang, falling back to "en" if not found.
func (r *UserRepository) FindCityNameByID(cityID uuid.UUID, lang string) (string, error) {
	type row struct {
		Lang  string
		Value string
	}
	var rows []row
	err := r.db.Table("city_translations").
		Select("lang, value").
		Where("city_id = ? AND field = 'name' AND deleted_at IS NULL AND lang IN ?", cityID, []string{lang, "en"}).
		Find(&rows).Error
	if err != nil {
		return "", apperrors.InternalServerError("Failed to fetch city name", err)
	}
	var enVal, langVal string
	for _, r := range rows {
		if r.Lang == lang {
			langVal = r.Value
		}
		if r.Lang == "en" {
			enVal = r.Value
		}
	}
	if langVal != "" {
		return langVal, nil
	}
	return enVal, nil
}

func (r *UserRepository) UpdateAvatar(userID uuid.UUID, avatarURL string) error {
	if err := r.db.Model(&usermodels.User{}).Where("id = ?", userID).Update("avatar", avatarURL).Error; err != nil {
		return apperrors.InternalServerError("Failed to update avatar", err)
	}
	return nil
}

func (r *UserRepository) FindAll(ctx context.Context, req dto.UserListQueryRequest) ([]*usermodels.User, int64, error) {
	var users []*usermodels.User

	query := r.db.Model(&usermodels.User{})

	if req.Search != "" {
		search := "%" + req.Search + "%"
		query = query.Where(
			"(first_name ILIKE ? OR last_name ILIKE ? OR email ILIKE ? OR phone LIKE ?)",
			search, search, search, search,
		)
	}
	if req.Email != "" {
		query = query.Where("email ILIKE ?", "%"+req.Email+"%")
	}
	if req.Phone != "" {
		query = query.Where("phone LIKE ?", "%"+req.Phone+"%")
	}
	if req.Name != "" {
		name := "%" + req.Name + "%"
		query = query.Where("first_name ILIKE ? OR last_name ILIKE ?", name, name)
	}
	if req.Role != "" {
		query = query.Where("role = ?", req.Role)
	}
	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}

	// Handle profile_completed filter for drivers
	if req.ProfileCompleted != nil {
		// Only applies to drivers - force role filter
		query = query.Where("role = ?", "driver")

		// Join only the latest non-deleted driver profile row per user. This keeps
		// filtering behavior aligned with FindDriverProfileByUserID, which also
		// reads the latest row, and avoids inconsistent results if bad data exists
		// (e.g. multiple active rows for the same user).
		latestDriverProfileJoin := `LEFT JOIN LATERAL (
			SELECT id, assigned_city_id, max_concurrent_orders, platform_commission, vehicle_type, license_plate
			FROM driver_profiles dp
			WHERE dp.user_id = users.id AND dp.deleted_at IS NULL
			ORDER BY dp.updated_at DESC, dp.created_at DESC, dp.id DESC
			LIMIT 1
		) dp ON true`
		query = query.Joins(latestDriverProfileJoin)

		if *req.ProfileCompleted {
			// Filter for drivers with complete profiles
			query = query.
				Where("dp.id IS NOT NULL").
				Where("dp.assigned_city_id IS NOT NULL").
				Where("dp.max_concurrent_orders > 0").
				Where("dp.platform_commission IS NOT NULL").
				Where("dp.vehicle_type IS NOT NULL AND dp.vehicle_type != ''").
				Where("dp.license_plate IS NOT NULL AND dp.license_plate != ''")
		} else {
			// Filter for drivers with incomplete or missing profiles
			query = query.Where(`(
					dp.id IS NULL OR
					dp.assigned_city_id IS NULL OR
					dp.max_concurrent_orders <= 0 OR
					dp.platform_commission IS NULL OR
					dp.vehicle_type IS NULL OR dp.vehicle_type = '' OR
					dp.license_plate IS NULL OR dp.license_plate = ''
				)`)
		}
	}

	query = query.Joins(`LEFT JOIN LATERAL (
		SELECT id
		FROM wallets w
		WHERE w.user_id = users.id AND w.deleted_at IS NULL
		ORDER BY w.created_at DESC, w.updated_at DESC, w.id DESC
		LIMIT 1
	) wallet ON true`).Select("users.*, wallet.id AS wallet_id")

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, apperrors.InternalServerError("Failed to count users", err)
	}

	offset := (req.Page - 1) * req.Limit
	query = query.Offset(offset).Limit(req.Limit)

	// Apply sorting
	sortField := "created_at"
	sortDir := "DESC"
	if req.SortBy != "" {
		allowed := map[string]bool{"created_at": true, "email": true, "first_name": true, "role": true, "status": true}
		if allowed[req.SortBy] {
			sortField = req.SortBy
			if req.SortDir == "asc" || req.SortDir == "ASC" {
				sortDir = "ASC"
			}
		}
	} else if req.SortDir == "asc" || req.SortDir == "ASC" {
		sortDir = "ASC"
	}
	query = query.Order(sortField + " " + sortDir)

	if err := query.Find(&users).Error; err != nil {
		return nil, 0, apperrors.InternalServerError("Failed to list users", err)
	}

	return users, total, nil
}
