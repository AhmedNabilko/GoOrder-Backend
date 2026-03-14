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
	"github.com/robaa12/goorder-backend/internal/pkg/logger"
)

// AuthService handles authentication business logic
type AuthService struct {
	userRepo    *repository.UserRepository
	sessionRepo *repository.SessionRepository
	jwtManager  *jwt.JWTManager
}

// NewAuthService creates a new auth service
func NewAuthService(userRepo *repository.UserRepository, sessionRepo *repository.SessionRepository, jwtManager *jwt.JWTManager) *AuthService {
	return &AuthService{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		jwtManager:  jwtManager,
	}
}

// Register registers a new user
func (s *AuthService) Register(req *dto.RegisterRequest, meta *dto.SessionMetadata) (*dto.AuthResponse, error) {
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
		Role:         usermodels.RoleCustomer,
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

	// Create session and generate tokens
	return s.createSessionAndTokens(user, meta)
}

// Login authenticates a user and returns tokens
func (s *AuthService) Login(req *dto.LoginRequest, meta *dto.SessionMetadata) (*dto.AuthResponse, error) {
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
		return nil, errors.ErrOAuthLoginRequired
	}

	// Check if password is correct
	if !hash.CheckPasswordHash(req.Password, user.PasswordHash) {
		return nil, errors.ErrInvalidCredentials
	}

	// Check if user is active
	if !user.IsActive() {
		return nil, errors.ErrAccountNotActive
	}

	if err := s.userRepo.UpdateLastLogin(user.ID); err != nil {
		logger.Error(err, "Failed to update last login")
	}

	// Create session and generate tokens
	return s.createSessionAndTokens(user, meta)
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
		return nil, errors.ErrAccountNotActive
	}

	// Find the session and verify the refresh token hash
	tokenHash := hash.HashToken(req.RefreshToken)
	session, err := s.sessionRepo.FindByID(claims.SessionID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to find session", err)
	}
	if session == nil || session.RefreshTokenHash != tokenHash {
		return nil, errors.ErrTokenInvalid
	}
	if session.ExpiresAt.Before(time.Now()) {
		return nil, errors.ErrSessionExpired
	}

	// Generate new tokens (rotate refresh token)
	accessToken, refreshToken, err := s.jwtManager.GenerateTokenPair(user.ID, user.Email, user.Role, user.TokenVersion, session.ID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to generate tokens", err)
	}

	// Update session with new refresh token hash
	newTokenHash := hash.HashToken(refreshToken)
	newExpiresAt := time.Now().Add(s.jwtManager.GetRefreshExpiry())
	if err := s.sessionRepo.UpdateLastUsed(session.ID, newTokenHash, newExpiresAt); err != nil {
		return nil, errors.InternalServerError("Failed to update session", err)
	}

	return &dto.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(s.jwtManager.GetAccessExpiry().Seconds()),
	}, nil
}

// Logout logs out the current session
func (s *AuthService) Logout(sessionID uuid.UUID) error {
	return s.sessionRepo.Delete(sessionID)
}

// ChangePassword changes user password and invalidates all other sessions
func (s *AuthService) ChangePassword(userID uuid.UUID, sessionID uuid.UUID, req *dto.ChangePasswordRequest) error {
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
		return errors.ErrIncorrectPassword
	}

	// Hash new password
	hashedPassword, err := hash.HashPassword(req.NewPassword)
	if err != nil {
		return errors.InternalServerError("Failed to hash password", err)
	}

	// Update password and increment token version to invalidate all existing tokens
	if err := s.userRepo.UpdateFields(userID, map[string]interface{}{
		"password_hash": hashedPassword,
		"token_version": user.TokenVersion + 1,
		"updated_at":    time.Now(),
	}); err != nil {
		return errors.InternalServerError("Failed to update password", err)
	}

	// Delete all sessions except the current one
	if err := s.sessionRepo.DeleteAllByUserIDExcept(userID, sessionID); err != nil {
		logger.Error(err, "Failed to delete other sessions after password change")
	}

	return nil
}

// GetRefreshExpiry returns the refresh token expiry duration
func (s *AuthService) GetRefreshExpiry() time.Duration {
	return s.jwtManager.GetRefreshExpiry()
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

// GetActiveSessions returns all active sessions for a user
func (s *AuthService) GetActiveSessions(userID uuid.UUID, currentSessionID uuid.UUID) (*dto.SessionListResponse, error) {
	sessions, err := s.sessionRepo.FindActiveByUserID(userID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to get sessions", err)
	}

	result := make([]dto.SessionResponse, len(sessions))
	for i, session := range sessions {
		result[i] = dto.SessionResponse{
			ID:         session.ID,
			IPAddress:  session.IPAddress,
			UserAgent:  session.UserAgent,
			ClientType: session.ClientType,
			LastUsedAt: session.LastUsedAt,
			CreatedAt:  session.CreatedAt,
			IsCurrent:  session.ID == currentSessionID,
		}
	}

	return &dto.SessionListResponse{Sessions: result}, nil
}

// RevokeSession deletes a specific session belonging to the user
func (s *AuthService) RevokeSession(userID uuid.UUID, sessionID uuid.UUID) error {
	session, err := s.sessionRepo.FindByID(sessionID)
	if err != nil {
		return errors.InternalServerError("Failed to find session", err)
	}
	if session == nil || session.UserID != userID {
		return errors.ErrSessionNotFound
	}

	return s.sessionRepo.Delete(sessionID)
}

// CreateSessionAndTokens creates a new session record and generates a JWT token pair.
// Exported so OAuthService can reuse it.
func (s *AuthService) CreateSessionAndTokens(user *usermodels.User, meta *dto.SessionMetadata) (*dto.AuthResponse, error) {
	return s.createSessionAndTokens(user, meta)
}

func (s *AuthService) createSessionAndTokens(user *usermodels.User, meta *dto.SessionMetadata) (*dto.AuthResponse, error) {
	// Create session first to get its ID
	sessionID := uuid.New()

	// Generate tokens with the session ID embedded
	accessToken, refreshToken, err := s.jwtManager.GenerateTokenPair(user.ID, user.Email, user.Role, user.TokenVersion, sessionID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to generate tokens", err)
	}

	// Hash the refresh token for secure storage
	tokenHash := hash.HashToken(refreshToken)

	clientType := "unknown"
	ipAddress := ""
	userAgent := ""
	if meta != nil {
		clientType = meta.ClientType
		ipAddress = meta.IPAddress
		userAgent = meta.UserAgent
	}

	session := &usermodels.UserSession{
		ID:               sessionID,
		UserID:           user.ID,
		RefreshTokenHash: tokenHash,
		IPAddress:        ipAddress,
		UserAgent:        userAgent,
		ClientType:       clientType,
		ExpiresAt:        time.Now().Add(s.jwtManager.GetRefreshExpiry()),
		LastUsedAt:       time.Now(),
	}

	if err := s.sessionRepo.Create(session); err != nil {
		return nil, errors.InternalServerError("Failed to create session", err)
	}

	return &dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(s.jwtManager.GetAccessExpiry().Seconds()),
		User:         user.ToPublic(),
	}, nil
}
