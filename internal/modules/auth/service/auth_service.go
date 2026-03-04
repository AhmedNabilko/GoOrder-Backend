package service

import (
	"time"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/auth/dto"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
	"github.com/robaa12/goorder-backend/internal/modules/user/repository"
	"github.com/robaa12/goorder-backend/internal/pkg/hash"
	"github.com/robaa12/goorder-backend/internal/pkg/jwt"
)

// AuthService handles authentication business logic
type AuthService struct {
	userRepo   *repository.UserRepository
	jwtManager *jwt.JWTManager
}

// NewAuthService creates a new auth service
func NewAuthService(userRepo *repository.UserRepository, jwtManager *jwt.JWTManager) *AuthService {
	return &AuthService{
		userRepo:   userRepo,
		jwtManager: jwtManager,
	}
}

// Register registers a new user
func (s *AuthService) Register(req *dto.RegisterRequest) (*dto.AuthResponse, error) {
	// Check if email already exists
	exists, err := s.userRepo.ExistsByEmail(req.Email)
	if err != nil {
		return nil, errors.InternalServerError("Failed to check email existence", err)
	}
	if exists {
		return nil, errors.ErrEmailAlreadyExists
	}

	// Check if phone already exists (if provided)
	if req.Phone != "" {
		exists, err := s.userRepo.ExistsByPhone(req.Phone)
		if err != nil {
			return nil, errors.InternalServerError("Failed to check phone existence", err)
		}
		if exists {
			return nil, errors.ErrPhoneAlreadyExists
		}
	}

	// Hash the password
	hashedPassword, err := hash.HashPassword(req.Password)
	if err != nil {
		return nil, errors.InternalServerError("Failed to hash password", err)
	}

	// Set default language if not provided
	language := req.Language
	if language == "" {
		language = "en"
	}

	// Create user
	user := &usermodels.User{
		Email:        req.Email,
		PasswordHash: hashedPassword,
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Role:         req.Role,
		Status:       usermodels.StatusActive,
		Provider:     usermodels.ProviderLocal,
		Language:     language,
	}

	if req.Phone != "" {
		user.Phone = &req.Phone
	}

	// Save user to database
	if err := s.userRepo.Create(user); err != nil {
		return nil, errors.InternalServerError("Failed to create user", err)
	}

	// Generate tokens
	accessToken, refreshToken, err := s.jwtManager.GenerateTokenPair(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, errors.InternalServerError("Failed to generate tokens", err)
	}

	// Save refresh token to database
	if err := s.userRepo.UpdateRefreshToken(user.ID, refreshToken); err != nil {
		return nil, errors.InternalServerError("Failed to save refresh token", err)
	}

	return &dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(s.jwtManager.GetAccessExpiry().Seconds()),
		User:         user.ToPublic(),
	}, nil
}

// Login authenticates a user and returns tokens
func (s *AuthService) Login(req *dto.LoginRequest) (*dto.AuthResponse, error) {
	// Find user by email
	user, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		return nil, errors.InternalServerError("Failed to find user", err)
	}
	if user == nil {
		return nil, errors.ErrInvalidCredentials
	}

	// OAuth-only users have no password hash — give a clear error instead of
	// leaking "invalid credentials" with a misleading bcrypt comparison.
	if user.PasswordHash == "" && user.Provider != usermodels.ProviderLocal {
		return nil, errors.BadRequest("This account uses "+string(user.Provider)+" sign-in. Please use OAuth to log in.", nil)
	}

	// Check if password is correct
	if !hash.CheckPasswordHash(req.Password, user.PasswordHash) {
		return nil, errors.ErrInvalidCredentials
	}

	// Check if user is active
	if !user.IsActive() {
		return nil, errors.Forbidden("Account is not active", nil)
	}

	// Generate tokens
	accessToken, refreshToken, err := s.jwtManager.GenerateTokenPair(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, errors.InternalServerError("Failed to generate tokens", err)
	}

	// Update refresh token and last login
	if err := s.userRepo.UpdateRefreshToken(user.ID, refreshToken); err != nil {
		return nil, errors.InternalServerError("Failed to save refresh token", err)
	}
	if err := s.userRepo.UpdateLastLogin(user.ID); err != nil {
		// Log but don't fail the login
		// logger.Error(err, "Failed to update last login")
	}

	return &dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(s.jwtManager.GetAccessExpiry().Seconds()),
		User:         user.ToPublic(),
	}, nil
}

// RefreshToken refreshes access token using refresh token
func (s *AuthService) RefreshToken(req *dto.RefreshTokenRequest) (*dto.TokenResponse, error) {
	// Validate refresh token
	claims, err := s.jwtManager.ValidateRefreshToken(req.RefreshToken)
	if err != nil {
		return nil, errors.ErrTokenInvalid
	}

	// Find user
	user, err := s.userRepo.FindByID(claims.UserID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to find user", err)
	}
	if user == nil {
		return nil, errors.ErrUserNotFound
	}

	// Check if user is active
	if !user.IsActive() {
		return nil, errors.Forbidden("Account is not active", nil)
	}

	// Verify refresh token matches
	if user.RefreshToken == nil || *user.RefreshToken != req.RefreshToken {
		return nil, errors.ErrTokenInvalid
	}

	// Generate new tokens
	accessToken, refreshToken, err := s.jwtManager.GenerateTokenPair(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, errors.InternalServerError("Failed to generate tokens", err)
	}

	// Update refresh token
	if err := s.userRepo.UpdateRefreshToken(user.ID, refreshToken); err != nil {
		return nil, errors.InternalServerError("Failed to save refresh token", err)
	}

	return &dto.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(s.jwtManager.GetAccessExpiry().Seconds()),
	}, nil
}

// OAuthLogin handles OAuth login (Google/Facebook)
func (s *AuthService) OAuthLogin(req *dto.OAuthLoginRequest) (*dto.AuthResponse, error) {
	// Determine provider
	var provider usermodels.AuthProvider
	switch req.Provider {
	case "google":
		provider = usermodels.ProviderGoogle
	case "facebook":
		provider = usermodels.ProviderFacebook
	default:
		return nil, errors.BadRequest("Invalid OAuth provider", nil)
	}

	// Check if user exists with this provider
	user, err := s.userRepo.FindByProvider(provider, req.ProviderID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to find user", err)
	}

	// If user doesn't exist, create new user
	if user == nil {
		// Check if email already exists with different provider
		existingUser, err := s.userRepo.FindByEmail(req.Email)
		if err != nil {
			return nil, errors.InternalServerError("Failed to check email", err)
		}
		if existingUser != nil {
			return nil, errors.Conflict("Email already registered with different provider", nil)
		}

		// Create new user
		user = &usermodels.User{
			Email:         req.Email,
			PasswordHash:  "", // No password for OAuth users
			FirstName:     req.FirstName,
			LastName:      req.LastName,
			Role:          req.Role,
			Status:        usermodels.StatusActive, // Auto-activate OAuth users
			Provider:      provider,
			ProviderID:    &req.ProviderID,
			EmailVerified: true, // OAuth emails are pre-verified
			Language:      "en",
		}

		if req.Avatar != "" {
			user.Avatar = &req.Avatar
		}

		if err := s.userRepo.Create(user); err != nil {
			return nil, errors.InternalServerError("Failed to create user", err)
		}
	} else {
		// User exists, check if active
		if !user.IsActive() {
			return nil, errors.Forbidden("Account is not active", nil)
		}

		// Update last login
		if err := s.userRepo.UpdateLastLogin(user.ID); err != nil {
			// Log but don't fail
		}
	}

	// Generate tokens
	accessToken, refreshToken, err := s.jwtManager.GenerateTokenPair(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, errors.InternalServerError("Failed to generate tokens", err)
	}

	// Save refresh token
	if err := s.userRepo.UpdateRefreshToken(user.ID, refreshToken); err != nil {
		return nil, errors.InternalServerError("Failed to save refresh token", err)
	}

	return &dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(s.jwtManager.GetAccessExpiry().Seconds()),
		User:         user.ToPublic(),
	}, nil
}

// Logout logs out a user by invalidating refresh token
func (s *AuthService) Logout(userID uuid.UUID) error {
	return s.userRepo.UpdateRefreshToken(userID, "")
}

// ChangePassword changes user password
func (s *AuthService) ChangePassword(userID uuid.UUID, req *dto.ChangePasswordRequest) error {
	// Find user
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return errors.InternalServerError("Failed to find user", err)
	}
	if user == nil {
		return errors.ErrUserNotFound
	}

	// Verify current password
	if !hash.CheckPasswordHash(req.CurrentPassword, user.PasswordHash) {
		return errors.BadRequest("Current password is incorrect", nil)
	}

	// Hash new password
	hashedPassword, err := hash.HashPassword(req.NewPassword)
	if err != nil {
		return errors.InternalServerError("Failed to hash password", err)
	}

	// Update password
	return s.userRepo.UpdateFields(userID, map[string]interface{}{
		"password_hash": hashedPassword,
		"updated_at":    time.Now(),
	})
}

// GetProfile gets user profile by ID
func (s *AuthService) GetProfile(userID uuid.UUID) (*usermodels.PublicUser, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to find user", err)
	}
	if user == nil {
		return nil, errors.ErrUserNotFound
	}

	return user.ToPublic(), nil
}

// UpdateProfile updates user profile
func (s *AuthService) UpdateProfile(userID uuid.UUID, req *dto.UpdateProfileRequest) (*usermodels.PublicUser, error) {
	// Find user
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to find user", err)
	}
	if user == nil {
		return nil, errors.ErrUserNotFound
	}

	// Build update fields
	updates := make(map[string]interface{})
	if req.FirstName != nil {
		updates["first_name"] = *req.FirstName
	}
	if req.LastName != nil {
		updates["last_name"] = *req.LastName
	}
	if req.Phone != nil {
		// Check if phone already exists
		if *req.Phone != "" {
			exists, err := s.userRepo.ExistsByPhone(*req.Phone)
			if err != nil {
				return nil, errors.InternalServerError("Failed to check phone", err)
			}
			if exists {
				existingUser, _ := s.userRepo.FindByPhone(*req.Phone)
				if existingUser != nil && existingUser.ID != userID {
					return nil, errors.ErrPhoneAlreadyExists
				}
			}
		}
		updates["phone"] = *req.Phone
	}
	if req.Avatar != nil {
		updates["avatar"] = *req.Avatar
	}
	if req.Gender != nil {
		updates["gender"] = *req.Gender
	}
	if req.Language != nil {
		updates["language"] = *req.Language
	}

	// Update user
	if len(updates) > 0 {
		updates["updated_at"] = time.Now()
		if err := s.userRepo.UpdateFields(userID, updates); err != nil {
			return nil, errors.InternalServerError("Failed to update profile", err)
		}
	}

	// Return updated user
	user, err = s.userRepo.FindByID(userID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to get updated user", err)
	}

	return user.ToPublic(), nil
}
