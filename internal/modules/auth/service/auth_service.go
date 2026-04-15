package service

import (
	"crypto/rand"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/auth/dto"
	authmodels "github.com/robaa12/goorder-backend/internal/modules/auth/models"
	authRepo "github.com/robaa12/goorder-backend/internal/modules/auth/repository"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
	userrepo "github.com/robaa12/goorder-backend/internal/modules/user/repository"
	"github.com/robaa12/goorder-backend/internal/pkg/email"
	"github.com/robaa12/goorder-backend/internal/pkg/hash"
	"github.com/robaa12/goorder-backend/internal/pkg/jwt"
	"github.com/robaa12/goorder-backend/internal/pkg/logger"
	"github.com/robaa12/goorder-backend/internal/pkg/sms"
	"gorm.io/gorm"
)

// AuthService handles authentication business logic
type AuthService struct {
	userRepo         *userrepo.UserRepository
	sessionRepo      *userrepo.SessionRepository
	verificationRepo *authRepo.VerificationRepository
	jwtManager       *jwt.JWTManager
	emailService     *email.EmailService
	smsService       *sms.SMSService
}

// NewAuthService creates a new auth service
func NewAuthService(userRepo *userrepo.UserRepository, sessionRepo *userrepo.SessionRepository, verificationRepo *authRepo.VerificationRepository, jwtManager *jwt.JWTManager, emailService *email.EmailService, smsService *sms.SMSService) *AuthService {
	return &AuthService{
		userRepo:         userRepo,
		sessionRepo:      sessionRepo,
		verificationRepo: verificationRepo,
		jwtManager:       jwtManager,
		emailService:     emailService,
		smsService:       smsService,
	}
}

// Register registers a new user
func (s *AuthService) Register(req *dto.RegisterRequest, meta *dto.SessionMetadata) (*dto.MessageResponse, error) {
	// Check if email already exists
	exists, err := s.userRepo.ExistsByEmail(req.Email)
	if err != nil {
		return nil, errors.InternalServerError("Failed to check email existence", err)
	}
	if exists {
		return nil, errors.ErrEmailAlreadyExists
	}

	// Check if phone already exists (if provided)
	exists, err = s.userRepo.ExistsByPhone(req.Phone)
	if err != nil {
		return nil, errors.InternalServerError("Failed to check phone existence", err)
	}
	if exists {
		return nil, errors.ErrPhoneAlreadyExists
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
		Phone:        req.Phone,
		Role:         usermodels.RoleCustomer,
		Status:       usermodels.StatusActive,
		Provider:     usermodels.ProviderLocal,
		Language:     language,
	}

	otpCode, err := generateVerificationCode()
	if err != nil {
		return nil, errors.InternalServerError("Failed to generate verification code", err)
	}

	otp := &authmodels.UserOTP{
		Purpose:   "email_verification",
		Code:      otpCode,
		Used:      false,
		ExpiresAt: time.Now().UTC().Add(15 * time.Minute),
	}

	err = s.userRepo.RegisterWithOTP(user, otp, func() error {
		return s.emailService.SendAccountVerificationEmail(user.Email, otpCode)
	})
	if err != nil {
		return nil, err
	}
	return &dto.MessageResponse{Message: "Please activate your account"}, nil
}

// VerifyOTP verifies a user's OTP using email or phone.
func (s *AuthService) VerifyOTP(req *dto.VerifyOTPRequest) (*dto.MessageResponse, error) {
	var (
		user    *usermodels.User
		err     error
		purpose string
	)

	if req.Email != "" {
		user, err = s.userRepo.FindByEmail(req.Email)
		purpose = "email_verification"
	} else {
		user, err = s.userRepo.FindByPhone(req.Phone)
		purpose = "phone_verification"
	}

	if err != nil {
		return nil, errors.InternalServerError("Failed to find user", err)
	}
	if user == nil {
		return nil, errors.ErrUserNotFound
	}

	otp, err := s.verificationRepo.FindActiveByUserIDAndCode(user.ID, purpose, req.OTP)
	if err != nil {
		return nil, err
	}
	if otp == nil {
		return nil, errors.ErrTokenInvalid
	}

	if req.Email != "" {
		if !user.EmailVerified {
			if err := s.userRepo.VerifyEmail(user.ID); err != nil {
				return nil, err
			}
		}
	} else {
		if !user.PhoneVerified {
			if err := s.userRepo.VerifyPhone(user.ID); err != nil {
				return nil, err
			}
		}
	}

	if err := s.verificationRepo.MarkUsed(otp.ID); err != nil {
		return nil, err
	}

	return &dto.MessageResponse{Message: "Account verified successfully"}, nil
}

// ResendOTP sends a new verification OTP by email or SMS.
func (s *AuthService) ResendOTP(req *dto.ResendOTPRequest) (*dto.MessageResponse, error) {
	var (
		user    *usermodels.User
		err     error
		purpose string
	)

	if req.Email != "" {
		user, err = s.userRepo.FindByEmail(req.Email)
		purpose = "email_verification"
	} else {
		user, err = s.userRepo.FindByPhone(req.Phone)
		purpose = "phone_verification"
	}

	if err != nil {
		return nil, errors.InternalServerError("Failed to find user", err)
	}
	if user == nil {
		return nil, errors.ErrUserNotFound
	}

	if req.Email != "" {
		if user.EmailVerified {
			return nil, errors.BadRequest("Account already verified", nil)
		}
	} else {
		if user.PhoneVerified {
			return nil, errors.BadRequest("Account already verified", nil)
		}
	}

	otpCode, err := generateVerificationCode()
	if err != nil {
		return nil, errors.InternalServerError("Failed to generate verification code", err)
	}

	otp := &authmodels.UserOTP{
		Purpose:   purpose,
		Code:      otpCode,
		Used:      false,
		ExpiresAt: time.Now().UTC().Add(15 * time.Minute),
	}

	err = s.userRepo.ResendVerificationOTP(user, otp, func() error {
		if req.Email != "" {
			return s.emailService.SendAccountVerificationEmail(user.Email, otpCode)
		}
		return s.smsService.SendVerificationSMS(user.Phone, otpCode)
	})
	if err != nil {
		return nil, err
	}

	if req.Email != "" {
		return &dto.MessageResponse{Message: "Verification OTP resent via email"}, nil
	}
	return &dto.MessageResponse{Message: "Verification OTP resent via SMS"}, nil
}

// ForgotPassword sends a password reset OTP to either email or phone.
func (s *AuthService) ForgotPassword(req *dto.ForgotPasswordRequest) (*dto.MessageResponse, error) {
	var (
		user *usermodels.User
		err  error
	)

	if req.Email != "" {
		user, err = s.userRepo.FindByEmail(req.Email)
	} else {
		user, err = s.userRepo.FindByPhone(req.Phone)
	}

	if err != nil {
		return nil, errors.InternalServerError("Failed to find user", err)
	}
	if user == nil {
		return nil, errors.ErrUserNotFound
	}

	if user.Provider != usermodels.ProviderLocal {
		return nil, errors.ErrOAuthLoginRequired
	}

	otpCode, err := generateVerificationCode()
	if err != nil {
		return nil, errors.InternalServerError("Failed to generate verification code", err)
	}

	otp := &authmodels.UserOTP{
		Purpose:   "password_reset",
		Code:      otpCode,
		Used:      false,
		ExpiresAt: time.Now().UTC().Add(15 * time.Minute),
	}

	err = s.userRepo.ResendVerificationOTP(user, otp, func() error {
		if req.Email != "" {
			return s.emailService.SendPasswordResetEmail(user.Email, otpCode)
		}
		return s.smsService.SendPasswordResetSMS(user.Phone, otpCode)
	})
	if err != nil {
		return nil, err
	}

	if req.Email != "" {
		return &dto.MessageResponse{Message: "Password reset OTP sent via email"}, nil
	}
	return &dto.MessageResponse{Message: "Password reset OTP sent via SMS"}, nil
}

// ResetPassword verifies the provided OTP and updates the user's password.
func (s *AuthService) ResetPassword(req *dto.ResetPasswordRequest) (*dto.MessageResponse, error) {
	var (
		user    *usermodels.User
		err     error
		purpose string
	)

	if req.Email != "" {
		user, err = s.userRepo.FindByEmail(req.Email)
		purpose = "password_reset"
	} else {
		user, err = s.userRepo.FindByPhone(req.Phone)
		purpose = "password_reset"
	}

	if err != nil {
		return nil, errors.InternalServerError("Failed to find user", err)
	}
	if user == nil {
		return nil, errors.ErrUserNotFound
	}

	if user.Provider != usermodels.ProviderLocal {
		return nil, errors.ErrOAuthLoginRequired
	}

	otp, err := s.verificationRepo.FindActiveByUserIDAndCode(user.ID, purpose, req.OTP)
	if err != nil {
		return nil, err
	}
	if otp == nil {
		return nil, errors.ErrTokenInvalid
	}

	hashedPassword, err := hash.HashPassword(req.NewPassword)
	if err != nil {
		return nil, errors.InternalServerError("Failed to hash password", err)
	}

	if err := s.userRepo.UpdateFields(user.ID, map[string]any{
		"password_hash": hashedPassword,
		"token_version": gorm.Expr("token_version + 1"),
	}); err != nil {
		return nil, err
	}

	if err := s.verificationRepo.MarkUsed(otp.ID); err != nil {
		return nil, err
	}

	return &dto.MessageResponse{Message: "Password reset successfully"}, nil
}

// Login authenticates a user and returns tokens
func (s *AuthService) Login(req *dto.LoginRequest, meta *dto.SessionMetadata) (*dto.AuthResponse, error) {
	var (
		user *usermodels.User
		err  error
	)

	if req.Email != "" {
		// Find user by email
		user, err = s.userRepo.FindByEmail(req.Email)
	} else {
		// Find user by phone
		user, err = s.userRepo.FindByPhone(req.Phone)
	}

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

	// Check verification status based on login method
	if req.Email != "" && !user.EmailVerified {
		return nil, errors.ErrAccountNotVerified
	}
	if req.Phone != "" && !user.PhoneVerified {
		return nil, errors.ErrAccountNotVerified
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
	accessToken, refreshToken, err := s.jwtManager.GenerateTokenPair(user.ID, user.Email, user.Phone, user.Role, user.TokenVersion, session.ID)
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
	if err := s.userRepo.UpdateFields(userID, map[string]any{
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

func generateVerificationCode() (string, error) {
	b := make([]byte, 3)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	code := int(b[0])<<16 | int(b[1])<<8 | int(b[2])
	return fmt.Sprintf("%06d", code%1000000), nil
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
	accessToken, refreshToken, err := s.jwtManager.GenerateTokenPair(user.ID, user.Email, user.Phone, user.Role, user.TokenVersion, sessionID)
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
