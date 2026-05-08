package service

import (
	"context"
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/user/dto"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
	"github.com/robaa12/goorder-backend/internal/modules/user/repository"
	walletrepository "github.com/robaa12/goorder-backend/internal/modules/wallet/repository"
	"github.com/robaa12/goorder-backend/internal/pkg/hash"
	"github.com/robaa12/goorder-backend/internal/pkg/jwt"
	"github.com/robaa12/goorder-backend/internal/pkg/logger"
	"github.com/robaa12/goorder-backend/internal/pkg/storage"
)

const maxAvatarSize = 5 * 1024 * 1024

var (
	ErrAddressNotFound   = errors.NotFound("Address not found", nil)
	ErrNotAddressOwner   = errors.Forbidden("You don't own this address", nil)
	ErrCardNotFound      = errors.NotFound("Card not found", nil)
	ErrNotCardOwner      = errors.Forbidden("You don't own this card", nil)
	ErrUnsupportedAvatar = errors.BadRequest("Avatar must be a JPEG or PNG image", nil)
	ErrAvatarTooLarge    = errors.BadRequest("Avatar file size must be less than or equal to 5MB", nil)
)

type UserService struct {
	userRepo    *repository.UserRepository
	sessionRepo *repository.SessionRepository
	storage     storage.StorageBackend
	jwtManager  *jwt.JWTManager
	walletRepo  *walletrepository.WalletRepository
}

func NewUserService(userRepo *repository.UserRepository, sessionRepo *repository.SessionRepository, storageBackend storage.StorageBackend, jwtManager *jwt.JWTManager, walletRepository *walletrepository.WalletRepository) *UserService {
	return &UserService{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		storage:     storageBackend,
		jwtManager:  jwtManager,
		walletRepo:  walletRepository,
	}
}

func (s *UserService) GetProfile(userID uuid.UUID, lang string) (*dto.ProfileResponse, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to find user", err)
	}
	if user == nil {
		return nil, errors.ErrUserNotFound
	}

	resp := &dto.ProfileResponse{PublicUser: user.ToPublic()}

	// Eagerly load driver profile when user has the driver role.
	if user.Role == usermodels.RoleDriver {
		row, err := s.userRepo.FindDriverProfileByUserID(userID)
		if err != nil {
			return nil, errors.InternalServerError("Failed to fetch driver profile", err)
		}
		if row != nil {
			info := &dto.DriverProfileInfo{
				AssignedCityID:      row.AssignedCityID,
				MaxConcurrentOrders: row.MaxConcurrentOrders,
				AvailabilityStatus:  row.AvailabilityStatus,
				PlatformCommission:  row.PlatformCommission,
				VehicleType:         row.VehicleType,
				LicensePlate:        row.LicensePlate,
				IDImageFront:        row.IDImageFront,
				IDImageBack:         row.IDImageBack,
				DrivingLicenceImage: row.DrivingLicenceImage,
				ProfileCompleted:    repository.IsDriverProfileComplete(row),
			}
			if row.AssignedCityID != nil {
				cityName, err := s.userRepo.FindCityNameByID(*row.AssignedCityID, lang)
				if err == nil && cityName != "" {
					info.AssignedCityName = &cityName
				}
			}
			resp.DriverProfile = info
		}
	}

	return resp, nil
}

func (s *UserService) DeleteMyAccount(userID uuid.UUID) error {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return errors.InternalServerError("Failed to find user", err)
	}
	if user == nil {
		return errors.ErrUserNotFound
	}

	if user.Avatar != nil && strings.TrimSpace(*user.Avatar) != "" {
		key := parseAvatarKey(*user.Avatar)
		if key != "" {
			if err := s.storage.DeleteFile(context.Background(), key); err != nil {
				logger.Info(fmt.Sprintf("[Avatar] failed to delete avatar during account deletion — userID=%s key=%s err=%v", userID, key, err))
			}
		}
	}

	if err := s.userRepo.SelfDeleteAccount(userID); err != nil {
		return errors.InternalServerError("Failed to delete account", err)
	}

	return nil
}

func (s *UserService) UpdateProfileWithAvatar(userID uuid.UUID, req *dto.UpdateProfileRequest, avatarFile multipart.File, avatarHeader *multipart.FileHeader) (*usermodels.PublicUser, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to find user", err)
	}
	if user == nil {
		return nil, errors.ErrUserNotFound
	}

	updates := make(map[string]interface{})

	// Handle profile fields
	if req.FirstName != nil {
		updates["first_name"] = *req.FirstName
	}
	if req.LastName != nil {
		updates["last_name"] = *req.LastName
	}
	if req.Phone != nil {
		if *req.Phone != "" {
			exists, existsErr := s.userRepo.ExistsByPhone(*req.Phone)
			if existsErr != nil {
				return nil, errors.InternalServerError("Failed to check phone", existsErr)
			}
			if exists {
				existingUser, findErr := s.userRepo.FindByPhone(*req.Phone)
				if findErr != nil {
					return nil, errors.InternalServerError("Failed to check phone", findErr)
				}
				if existingUser != nil && existingUser.ID != userID {
					return nil, errors.ErrPhoneAlreadyExists
				}
			}
			updates["phone"] = *req.Phone
		} else {
			updates["phone"] = nil
		}
	}
	if req.DateOfBirth != nil {
		if *req.DateOfBirth == "" {
			updates["date_of_birth"] = nil
		} else {
			updates["date_of_birth"] = *req.DateOfBirth
		}
	}
	if req.Gender != nil {
		if *req.Gender == "" {
			updates["gender"] = nil
		} else {
			updates["gender"] = *req.Gender
		}
	}
	if req.Language != nil {
		updates["language"] = *req.Language
	}
	if req.Street != nil {
		if *req.Street == "" {
			updates["street"] = nil
		} else {
			updates["street"] = *req.Street
		}
	}
	if req.City != nil {
		if *req.City == "" {
			updates["city"] = nil
		} else {
			updates["city"] = *req.City
		}
	}
	if req.State != nil {
		if *req.State == "" {
			updates["state"] = nil
		} else {
			updates["state"] = *req.State
		}
	}
	if req.PostalCode != nil {
		if *req.PostalCode == "" {
			updates["postal_code"] = nil
		} else {
			updates["postal_code"] = *req.PostalCode
		}
	}
	if req.Country != nil {
		if *req.Country == "" {
			updates["country"] = nil
		} else {
			updates["country"] = *req.Country
		}
	}
	if req.Latitude != nil {
		updates["latitude"] = *req.Latitude
	}
	if req.Longitude != nil {
		updates["longitude"] = *req.Longitude
	}

	// Handle avatar removal
	if req.RemoveAvatar {
		if user.Avatar != nil && strings.TrimSpace(*user.Avatar) != "" {
			key := parseAvatarKey(*user.Avatar)
			if key != "" {
				if err := s.storage.DeleteFile(context.Background(), key); err != nil {
					logger.Info(fmt.Sprintf("[Avatar] failed to delete old avatar from S3 — userID=%s key=%s err=%v", userID, key, err))
				}
			}
		}
		updates["avatar"] = nil
	}

	// Handle avatar upload (new avatar provided)
	if avatarFile != nil && avatarHeader != nil {
		// Validate file size
		if avatarHeader.Size > maxAvatarSize {
			return nil, ErrAvatarTooLarge
		}

		// Validate content type
		contentType := strings.TrimSpace(avatarHeader.Header.Get("Content-Type"))
		if contentType != "image/jpeg" && contentType != "image/png" {
			return nil, ErrUnsupportedAvatar
		}

		// Determine file extension
		ext := strings.ToLower(filepath.Ext(avatarHeader.Filename))
		if contentType == "image/jpeg" && ext == "" {
			ext = ".jpg"
		}
		if contentType == "image/png" && ext == "" {
			ext = ".png"
		}
		if ext == ".jpeg" {
			ext = ".jpg"
		}
		if ext != ".jpg" && ext != ".png" {
			switch contentType {
			case "image/jpeg":
				ext = ".jpg"
			case "image/png":
				ext = ".png"
			}
		}

		// Delete old avatar if exists
		if user.Avatar != nil && strings.TrimSpace(*user.Avatar) != "" {
			key := parseAvatarKey(*user.Avatar)
			if key != "" {
				if err := s.storage.DeleteFile(context.Background(), key); err != nil {
					logger.Info(fmt.Sprintf("[Avatar] failed to delete old avatar from S3 — userID=%s key=%s err=%v", userID, key, err))
				}
			}
		}

		// Upload new avatar
		key := fmt.Sprintf("profiles/%s%s", uuid.New().String(), ext)
		logger.Info(fmt.Sprintf("[Avatar] uploading — userID=%s key=%s contentType=%s size=%d", userID, key, contentType, avatarHeader.Size))
		avatarURL, err := s.storage.UploadFile(context.Background(), key, avatarFile, contentType)
		if err != nil {
			return nil, errors.InternalServerError("Failed to upload avatar", err)
		}

		updates["avatar"] = avatarURL
	}

	// Apply updates if any
	if len(updates) > 0 {
		updates["updated_at"] = time.Now()
		if err := s.userRepo.UpdateFields(userID, updates); err != nil {
			return nil, errors.InternalServerError("Failed to update profile", err)
		}
	}

	// Fetch and return updated user
	updatedUser, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to get updated user", err)
	}

	return updatedUser.ToPublic(), nil
}

func (s *UserService) CreateAddress(userID uuid.UUID, req *dto.CreateAddressRequest) (*dto.AddressResponse, error) {
	address := &usermodels.Address{
		UserID:       userID,
		Label:        req.Label,
		AddressLine1: req.AddressLine1,
		City:         req.City,
		Country:      req.Country,
		Latitude:     req.Latitude,
		Longitude:    req.Longitude,
		IsDefault:    req.IsDefault,
	}

	if req.AddressLine2 != "" {
		address.AddressLine2 = &req.AddressLine2
	}
	if req.State != "" {
		address.State = &req.State
	}
	if req.PostalCode != "" {
		address.PostalCode = &req.PostalCode
	}

	if req.IsDefault {
		if err := s.userRepo.UnsetDefaultAddresses(userID); err != nil {
			return nil, errors.InternalServerError("Failed to update default address", err)
		}
	}

	if err := s.userRepo.CreateAddress(address); err != nil {
		return nil, errors.InternalServerError("Failed to create address", err)
	}

	return toAddressResponse(address), nil
}

func (s *UserService) GetAddresses(userID uuid.UUID) ([]*dto.AddressResponse, error) {
	addresses, err := s.userRepo.FindAddressesByUserID(userID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to get addresses", err)
	}

	result := make([]*dto.AddressResponse, 0, len(addresses))
	for _, address := range addresses {
		result = append(result, toAddressResponse(address))
	}

	return result, nil
}

func (s *UserService) GetAddress(userID, addressID uuid.UUID) (*dto.AddressResponse, error) {
	address, err := s.userRepo.FindAddressByID(addressID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to get address", err)
	}
	if address == nil {
		return nil, ErrAddressNotFound
	}
	if address.UserID != userID {
		return nil, ErrNotAddressOwner
	}

	return toAddressResponse(address), nil
}

func (s *UserService) UpdateAddress(userID, addressID uuid.UUID, req *dto.UpdateAddressRequest) (*dto.AddressResponse, error) {
	address, err := s.userRepo.FindAddressByID(addressID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to get address", err)
	}
	if address == nil {
		return nil, ErrAddressNotFound
	}
	if address.UserID != userID {
		return nil, ErrNotAddressOwner
	}

	if req.Label != nil {
		address.Label = *req.Label
	}
	if req.AddressLine1 != nil {
		address.AddressLine1 = *req.AddressLine1
	}
	if req.AddressLine2 != nil {
		if *req.AddressLine2 == "" {
			address.AddressLine2 = nil
		} else {
			address.AddressLine2 = req.AddressLine2
		}
	}
	if req.City != nil {
		address.City = *req.City
	}
	if req.State != nil {
		if *req.State == "" {
			address.State = nil
		} else {
			address.State = req.State
		}
	}
	if req.PostalCode != nil {
		if *req.PostalCode == "" {
			address.PostalCode = nil
		} else {
			address.PostalCode = req.PostalCode
		}
	}
	if req.Country != nil {
		address.Country = *req.Country
	}
	if req.Latitude != nil {
		address.Latitude = req.Latitude
	}
	if req.Longitude != nil {
		address.Longitude = req.Longitude
	}
	if req.IsDefault != nil {
		if *req.IsDefault {
			if err := s.userRepo.UnsetDefaultAddresses(userID); err != nil {
				return nil, errors.InternalServerError("Failed to update default address", err)
			}
		}
		address.IsDefault = *req.IsDefault
	}

	if err := s.userRepo.UpdateAddress(address); err != nil {
		return nil, errors.InternalServerError("Failed to update address", err)
	}

	return toAddressResponse(address), nil
}

func (s *UserService) DeleteAddress(userID, addressID uuid.UUID) error {
	address, err := s.userRepo.FindAddressByID(addressID)
	if err != nil {
		return errors.InternalServerError("Failed to get address", err)
	}
	if address == nil {
		return ErrAddressNotFound
	}
	if address.UserID != userID {
		return ErrNotAddressOwner
	}

	if err := s.userRepo.DeleteAddress(addressID); err != nil {
		return errors.InternalServerError("Failed to delete address", err)
	}

	return nil
}

func (s *UserService) CreateCard(userID uuid.UUID, req *dto.CreateCardRequest) (*dto.CardResponse, error) {
	card := &usermodels.Card{
		UserID:         userID,
		CardNumber:     req.CardNumber,
		CardHolderName: req.CardHolderName,
		ExpiryMonth:    req.ExpiryMonth,
		ExpiryYear:     req.ExpiryYear,
		CVV:            req.CVV,
		Brand:          detectCardBrand(req.CardNumber),
		IsDefault:      req.IsDefault,
	}

	if req.IsDefault {
		if err := s.userRepo.UnsetDefaultCards(userID); err != nil {
			return nil, errors.InternalServerError("Failed to update default card", err)
		}
	}

	if err := s.userRepo.CreateCard(card); err != nil {
		return nil, errors.InternalServerError("Failed to create card", err)
	}

	return toCardResponse(card), nil
}

func (s *UserService) GetCards(userID uuid.UUID) ([]*dto.CardResponse, error) {
	cards, err := s.userRepo.FindCardsByUserID(userID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to get cards", err)
	}

	result := make([]*dto.CardResponse, 0, len(cards))
	for _, card := range cards {
		result = append(result, toCardResponse(card))
	}

	return result, nil
}

func (s *UserService) UpdateCard(userID, cardID uuid.UUID, req *dto.UpdateCardRequest) (*dto.CardResponse, error) {
	card, err := s.userRepo.FindCardByID(cardID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to get card", err)
	}
	if card == nil {
		return nil, ErrCardNotFound
	}
	if card.UserID != userID {
		return nil, ErrNotCardOwner
	}

	if req.CardHolderName != nil {
		card.CardHolderName = *req.CardHolderName
	}
	if req.ExpiryMonth != nil {
		card.ExpiryMonth = *req.ExpiryMonth
	}
	if req.ExpiryYear != nil {
		card.ExpiryYear = *req.ExpiryYear
	}
	if req.IsDefault != nil {
		if *req.IsDefault {
			if err := s.userRepo.UnsetDefaultCards(userID); err != nil {
				return nil, errors.InternalServerError("Failed to update default card", err)
			}
		}
		card.IsDefault = *req.IsDefault
	}

	if err := s.userRepo.UpdateCard(card); err != nil {
		return nil, errors.InternalServerError("Failed to update card", err)
	}

	return toCardResponse(card), nil
}

func (s *UserService) DeleteCard(userID, cardID uuid.UUID) error {
	card, err := s.userRepo.FindCardByID(cardID)
	if err != nil {
		return errors.InternalServerError("Failed to get card", err)
	}
	if card == nil {
		return ErrCardNotFound
	}
	if card.UserID != userID {
		return ErrNotCardOwner
	}

	if err := s.userRepo.DeleteCard(cardID); err != nil {
		return errors.InternalServerError("Failed to delete card", err)
	}

	return nil
}

func (s *UserService) SetDefaultCard(userID, cardID uuid.UUID) error {
	card, err := s.userRepo.FindCardByID(cardID)
	if err != nil {
		return errors.InternalServerError("Failed to get card", err)
	}
	if card == nil {
		return ErrCardNotFound
	}
	if card.UserID != userID {
		return ErrNotCardOwner
	}

	if err := s.userRepo.UnsetDefaultCards(userID); err != nil {
		return errors.InternalServerError("Failed to update default card", err)
	}

	card.IsDefault = true
	if err := s.userRepo.UpdateCard(card); err != nil {
		return errors.InternalServerError("Failed to set default card", err)
	}

	return nil
}

func detectCardBrand(number string) string {
	if len(number) < 1 {
		return "unknown"
	}
	switch number[0] {
	case '4':
		return "visa"
	case '5':
		return "mastercard"
	case '3':
		if len(number) > 1 && (number[1] == '4' || number[1] == '7') {
			return "amex"
		}
		return "discover"
	case '6':
		return "discover"
	default:
		return "unknown"
	}
}

func toCardResponse(card *usermodels.Card) *dto.CardResponse {
	return &dto.CardResponse{
		ID:             card.ID,
		Last4:          card.GetLast4(),
		Brand:          card.Brand,
		ExpiryMonth:    card.ExpiryMonth,
		ExpiryYear:     card.ExpiryYear,
		CardHolderName: card.CardHolderName,
		IsDefault:      card.IsDefault,
		CreatedAt:      card.CreatedAt,
	}
}

func (s *UserService) SetDefaultAddress(userID, addressID uuid.UUID) error {
	address, err := s.userRepo.FindAddressByID(addressID)
	if err != nil {
		return errors.InternalServerError("Failed to get address", err)
	}
	if address == nil {
		return ErrAddressNotFound
	}
	if address.UserID != userID {
		return ErrNotAddressOwner
	}

	if err := s.userRepo.UnsetDefaultAddresses(userID); err != nil {
		return errors.InternalServerError("Failed to update default address", err)
	}

	address.IsDefault = true
	if err := s.userRepo.UpdateAddress(address); err != nil {
		return errors.InternalServerError("Failed to set default address", err)
	}

	return nil
}

func toAddressResponse(address *usermodels.Address) *dto.AddressResponse {
	return &dto.AddressResponse{
		ID:           address.ID,
		Label:        address.Label,
		AddressLine1: address.AddressLine1,
		AddressLine2: address.AddressLine2,
		City:         address.City,
		State:        address.State,
		PostalCode:   address.PostalCode,
		Country:      address.Country,
		Latitude:     address.Latitude,
		Longitude:    address.Longitude,
		IsDefault:    address.IsDefault,
		CreatedAt:    address.CreatedAt,
	}
}

func parseAvatarKey(avatarURL string) string {
	urlPath := strings.TrimSpace(avatarURL)
	urlPath = strings.TrimPrefix(urlPath, "https://")
	parts := strings.SplitN(urlPath, "/", 2)
	if len(parts) != 2 {
		return ""
	}
	return parts[1]
}

func (s *UserService) UpgradeUserRole(targetUserID uuid.UUID, req *dto.UpgradeRoleRequest) (*dto.RoleUpgradeResponse, error) {
	user, err := s.userRepo.FindByID(targetUserID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to find user", err)
	}
	if user == nil {
		return nil, errors.ErrUserNotFound
	}

	if user.Role != usermodels.RoleCustomer {
		return nil, errors.BadRequest("Only customers can be upgraded to driver or store_owner", nil)
	}

	if err := s.userRepo.UpdateFields(targetUserID, map[string]interface{}{
		"role":          req.Role,
		"token_version": gorm.Expr("token_version + 1"),
		"updated_at":    time.Now(),
	}); err != nil {
		return nil, errors.InternalServerError("Failed to upgrade user role", err)
	}

	// Delete all existing sessions for the target user (token_version was
	// incremented so they are invalid anyway).
	if err := s.sessionRepo.DeleteAllByUserID(targetUserID); err != nil {
		return nil, errors.InternalServerError("Failed to invalidate existing sessions", err)
	}

	// Refetch user to get new token_version after increment
	user, err = s.userRepo.FindByID(targetUserID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to fetch updated user", err)
	}

	// Create a new session for the upgraded user
	sessionID := uuid.New()
	refreshToken := uuid.New().String()
	refreshHash := hash.HashToken(refreshToken)

	session := &usermodels.UserSession{
		ID:               sessionID,
		UserID:           user.ID,
		RefreshTokenHash: refreshHash,
		ClientType:       "unknown",
		ExpiresAt:        time.Now().Add(s.jwtManager.GetRefreshExpiry()),
		LastUsedAt:       time.Now(),
	}
	if err := s.sessionRepo.Create(session); err != nil {
		return nil, errors.InternalServerError("Failed to create session", err)
	}

	accessToken, _, err := s.jwtManager.GenerateTokenPair(user.ID, user.Email, user.Phone, user.Role, user.TokenVersion, sessionID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to generate tokens", err)
	}

	return &dto.RoleUpgradeResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(s.jwtManager.GetAccessExpiry().Seconds()),
		User:         user.ToPublic(),
	}, nil
}

func (s *UserService) ListUsers(ctx context.Context, req dto.UserListQueryRequest) (*dto.PaginatedUserResponse, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 {
		req.Limit = 20
	}
	if req.Limit > 100 {
		req.Limit = 100
	}

	users, total, err := s.userRepo.FindAll(ctx, req)
	if err != nil {
		return nil, err
	}

	userResponses := make([]dto.UserResponse, 0, len(users))
	for _, u := range users {
		resp := dto.UserResponse{
			ID:            u.ID,
			Email:         u.Email,
			FirstName:     u.FirstName,
			LastName:      u.LastName,
			Phone:         u.Phone,
			Role:          string(u.Role),
			Status:        string(u.Status),
			EmailVerified: u.EmailVerified,
			Avatar:        u.Avatar,
			Language:      u.Language,
			CreatedAt:     u.CreatedAt,
		}

		// Attach wallet ID (best-effort — nil if wallet not yet created for user)
		if w, wErr := s.walletRepo.GetByUserID(ctx, u.ID); wErr == nil && w != nil {
			resp.WalletID = &w.ID
		}

		// Compute profile_completed for drivers
		if u.Role == usermodels.RoleDriver {
			profile, _ := s.userRepo.FindDriverProfileByUserID(u.ID)
			completed := repository.IsDriverProfileComplete(profile)
			resp.ProfileCompleted = &completed
		}

		userResponses = append(userResponses, resp)
	}

	totalPages := int(total) / req.Limit
	if int(total)%req.Limit > 0 {
		totalPages++
	}

	return &dto.PaginatedUserResponse{
		Metadata: dto.PaginationMeta{
			CurrentPage: req.Page,
			PageSize:    req.Limit,
			TotalItems:  total,
			TotalPages:  totalPages,
			HasNext:     req.Page < totalPages,
			HasPrevious: req.Page > 1,
		},
		Users: userResponses,
	}, nil
}
