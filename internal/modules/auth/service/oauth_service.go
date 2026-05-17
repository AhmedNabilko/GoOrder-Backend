package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/modules/auth/dto"
	authomodels "github.com/robaa12/goorder-backend/internal/modules/auth/models"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
	"github.com/robaa12/goorder-backend/internal/modules/user/repository"
	"github.com/robaa12/goorder-backend/internal/pkg/cache"
	"github.com/robaa12/goorder-backend/internal/pkg/oauth"
	"google.golang.org/api/idtoken"
)

const (
	oauthStateExpiry = 5 * time.Minute
	oauthStatePrefix = "oauth:state:"
)

// OAuthService handles server-side OAuth2 flows
type OAuthService struct {
	userRepo      *repository.UserRepository
	oauthRepo     *repository.OAuthRepository
	authService   *AuthService
	redisClient   *cache.RedisClient
	googleOAuth   oauth.Provider
	facebookOAuth oauth.Provider
	appleOAuth    oauth.Provider
	googleClients []string
}

// NewOAuthService creates a new OAuth service
func NewOAuthService(
	userRepo *repository.UserRepository,
	oauthRepo *repository.OAuthRepository,
	authService *AuthService,
	redisClient *cache.RedisClient,
	googleOAuth oauth.Provider,
	facebookOAuth oauth.Provider,
	appleOAuth oauth.Provider,
	googleClients []string,
) *OAuthService {
	return &OAuthService{
		userRepo:      userRepo,
		oauthRepo:     oauthRepo,
		authService:   authService,
		redisClient:   redisClient,
		googleOAuth:   googleOAuth,
		facebookOAuth: facebookOAuth,
		appleOAuth:    appleOAuth,
		googleClients: googleClients,
	}
}

// GetAuthorizationURL generates a state token, stores it in Redis, and returns
// the provider's authorization URL along with the state value.
func (s *OAuthService) GetAuthorizationURL(provider string) (authURL string, state string, err error) {
	p, err := s.resolveProvider(provider)
	if err != nil {
		return "", "", err
	}

	state, err = generateState()
	if err != nil {
		return "", "", errors.InternalServerError("Failed to generate state token", err)
	}

	ctx := context.Background()
	key := oauthStatePrefix + state
	if err := s.redisClient.Set(ctx, key, provider, oauthStateExpiry); err != nil {
		return "", "", errors.InternalServerError("Failed to store state token", err)
	}

	authURL, err = p.GetAuthURL(state)
	if err != nil {
		return "", "", errors.InternalServerError("Failed to generate authorization URL", err)
	}
	return authURL, state, nil
}

// HandleCallback validates the state, exchanges the code, and either signs in or
// registers the user. Returns an AuthResponse with JWT tokens on success.
func (s *OAuthService) HandleCallback(provider, code, state string, meta *dto.SessionMetadata) (*dto.AuthResponse, error) {
	// Validate and consume the state token
	if err := s.validateAndConsumeState(state, provider); err != nil {
		return nil, err
	}

	p, err := s.resolveProvider(provider)
	if err != nil {
		return nil, err
	}

	// Exchange the authorization code for tokens
	oauthToken, err := p.ExchangeCode(code)
	if err != nil {
		return nil, errors.BadRequest("Failed to exchange OAuth code", err)
	}

	// Fetch user info from the provider.
	// Some providers (e.g. Apple) return user info in an id_token rather than
	// requiring a separate API call with the access token.
	userInfoAccessToken := oauthToken.AccessToken
	if oauthToken.IDToken != "" {
		userInfoAccessToken = oauthToken.IDToken
	}
	userInfo, err := p.GetUserInfo(userInfoAccessToken)
	if err != nil {
		return nil, errors.BadRequest("Failed to fetch user info from provider", err)
	}

	if userInfo.Email == "" {
		return nil, errors.BadRequest("OAuth provider did not return an email address", nil)
	}

	// Find or create the user
	user, err := s.findOrCreateUser(provider, userInfo)
	if err != nil {
		return nil, err
	}

	// Upsert the OAuth provider record
	if err := s.upsertOAuthProvider(user.ID, provider, userInfo.ID, oauthToken); err != nil {
		return nil, err
	}

	// Create session and generate JWT token pair
	return s.authService.CreateSessionAndTokens(user, meta)
}

// LinkProvider links an OAuth provider to an already-authenticated user's account.
func (s *OAuthService) LinkProvider(userID uuid.UUID, req *dto.OAuthLinkRequest) error {
	// Verify user exists
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return errors.InternalServerError("Failed to find user", err)
	}
	if user == nil {
		return errors.ErrUserNotFound
	}

	p, err := s.resolveProvider(req.Provider)
	if err != nil {
		return err
	}

	// Exchange the code
	oauthToken, err := p.ExchangeCode(req.Code)
	if err != nil {
		return errors.BadRequest("Failed to exchange OAuth code", err)
	}

	// Get user info from provider
	userInfo, err := p.GetUserInfo(oauthToken.AccessToken)
	if err != nil {
		return errors.BadRequest("Failed to fetch user info from provider", err)
	}

	// Ensure the provider account is not already linked to a different user
	existing, err := s.oauthRepo.FindByProvider(req.Provider, userInfo.ID)
	if err != nil {
		return errors.InternalServerError("Failed to check provider link", err)
	}
	if existing != nil && existing.UserID != userID {
		return errors.Conflict("This OAuth account is already linked to a different user", nil)
	}

	// Upsert the link
	return s.upsertOAuthProvider(userID, req.Provider, userInfo.ID, oauthToken)
}

// HandleAppleCallback handles Apple's form_post callback, which includes an id_token
// and optionally a user JSON string (first login only).
func (s *OAuthService) HandleAppleCallback(code, idToken, userJSON, state string, meta *dto.SessionMetadata) (*dto.AuthResponse, error) {
	if err := s.validateAndConsumeState(state, oauth.ProviderApple); err != nil {
		return nil, err
	}

	if code == "" {
		return nil, errors.BadRequest("Missing authorization code", nil)
	}

	oauthToken, err := s.appleOAuth.ExchangeCode(code)
	if err != nil {
		return nil, errors.BadRequest("Failed to exchange Apple authorization code", err)
	}

	// Use id_token from the callback if available, otherwise from the token exchange.
	userInfoAccessToken := idToken
	if userInfoAccessToken == "" {
		userInfoAccessToken = oauthToken.IDToken
	}
	if userInfoAccessToken == "" {
		userInfoAccessToken = oauthToken.AccessToken
	}

	userInfo, err := s.appleOAuth.GetUserInfo(userInfoAccessToken)
	if err != nil {
		return nil, errors.BadRequest("Failed to parse Apple user info", err)
	}

	// Apple only sends the user's name on the very first login via the user JSON param.
	// Apply it here so the user record is created with the real name.
	if userJSON != "" {
		if appleProvider, ok := s.appleOAuth.(*oauth.AppleOAuth); ok {
			firstName, lastName := appleProvider.ParseUserJSON(userJSON)
			if firstName != "" {
				userInfo.FirstName = firstName
			}
			if lastName != "" {
				userInfo.LastName = lastName
			}
		}
	}

	if userInfo.Email == "" {
		return nil, errors.BadRequest("Apple did not return an email address", nil)
	}

	user, err := s.findOrCreateUser(oauth.ProviderApple, userInfo)
	if err != nil {
		return nil, err
	}

	if err := s.upsertOAuthProvider(user.ID, oauth.ProviderApple, userInfo.ID, oauthToken); err != nil {
		return nil, err
	}

	return s.authService.CreateSessionAndTokens(user, meta)
}

// HandleAppleMobileVerify validates an Apple authorization code from a mobile app
// (native ASAuthorizationAppleIDButton) and returns an AuthResponse.
// Unlike the web flow, mobile apps obtain the code directly from the OS SDK,
// so there is no state to validate.
func (s *OAuthService) HandleAppleMobileVerify(code, idToken, userJSON string, meta *dto.SessionMetadata) (*dto.AuthResponse, error) {
	if code == "" {
		return nil, errors.BadRequest("Missing authorization code", nil)
	}

	oauthToken, err := s.appleOAuth.ExchangeCode(code)
	if err != nil {
		return nil, errors.BadRequest("Failed to exchange Apple authorization code", err)
	}

	// Use id_token from the mobile SDK if provided, otherwise from the token exchange.
	userInfoAccessToken := idToken
	if userInfoAccessToken == "" {
		userInfoAccessToken = oauthToken.IDToken
	}
	if userInfoAccessToken == "" {
		userInfoAccessToken = oauthToken.AccessToken
	}

	userInfo, err := s.appleOAuth.GetUserInfo(userInfoAccessToken)
	if err != nil {
		return nil, errors.BadRequest("Failed to parse Apple user info", err)
	}

	if userJSON != "" {
		if appleProvider, ok := s.appleOAuth.(*oauth.AppleOAuth); ok {
			firstName, lastName := appleProvider.ParseUserJSON(userJSON)
			if firstName != "" {
				userInfo.FirstName = firstName
			}
			if lastName != "" {
				userInfo.LastName = lastName
			}
		}
	}

	if userInfo.Email == "" {
		return nil, errors.BadRequest("Apple did not return an email address", nil)
	}

	user, err := s.findOrCreateUser(oauth.ProviderApple, userInfo)
	if err != nil {
		return nil, err
	}

	if err := s.upsertOAuthProvider(user.ID, oauth.ProviderApple, userInfo.ID, oauthToken); err != nil {
		return nil, err
	}

	return s.authService.CreateSessionAndTokens(user, meta)
}

// VerifyGoogleMobile validates a Google ID token from a mobile app and returns an AuthResponse
func (s *OAuthService) VerifyGoogleMobile(ctx context.Context, req *dto.GoogleVerifyRequest, meta *dto.SessionMetadata) (*dto.AuthResponse, error) {
	var payload *idtoken.Payload
	var err error

	for _, audience := range s.googleClients {
		if audience == "" {
			continue
		}
		payload, err = idtoken.Validate(ctx, req.IDToken, audience)
		if err == nil {
			break
		}
	}

	if payload == nil {
		return nil, errors.Unauthorized("Invalid Google token", err)
	}

	email, ok := payload.Claims["email"].(string)
	if !ok || email == "" {
		return nil, errors.BadRequest("Google token does not contain an email", nil)
	}

	emailVerified, _ := payload.Claims["email_verified"].(bool)
	firstName, _ := payload.Claims["given_name"].(string)
	lastName, _ := payload.Claims["family_name"].(string)
	picture, _ := payload.Claims["picture"].(string)

	userInfo := &oauth.UserInfo{
		ID:            payload.Subject,
		Email:         email,
		EmailVerified: emailVerified,
		FirstName:     firstName,
		LastName:      lastName,
		Picture:       picture,
		Provider:      oauth.ProviderGoogle,
	}

	user, err := s.findOrCreateUser(oauth.ProviderGoogle, userInfo)
	if err != nil {
		return nil, err
	}

	// For mobile, we don't have an OAuth code to exchange for access/refresh tokens.
	// We just link the provider using the ID as verification.
	emptyToken := &oauth.Token{}
	if err := s.upsertOAuthProvider(user.ID, oauth.ProviderGoogle, userInfo.ID, emptyToken); err != nil {
		return nil, err
	}

	return s.authService.CreateSessionAndTokens(user, meta)
}

// --- private helpers ---

func (s *OAuthService) resolveProvider(provider string) (oauth.Provider, error) {
	switch provider {
	case oauth.ProviderGoogle:
		return s.googleOAuth, nil
	case oauth.ProviderFacebook:
		return s.facebookOAuth, nil
	case oauth.ProviderApple:
		return s.appleOAuth, nil
	default:
		return nil, errors.BadRequest(fmt.Sprintf("Unsupported OAuth provider: %s", provider), nil)
	}
}

func (s *OAuthService) validateAndConsumeState(state, provider string) error {
	ctx := context.Background()
	key := oauthStatePrefix + state

	// Atomically get-and-delete the state key to prevent TOCTOU replay attacks.
	storedProvider, err := s.redisClient.GetDel(ctx, key)
	if err != nil {
		return errors.InternalServerError("Failed to validate state token", err)
	}
	if storedProvider == "" {
		return errors.BadRequest("Invalid or expired OAuth state token", nil)
	}
	if storedProvider != provider {
		return errors.BadRequest("OAuth state token does not match provider", nil)
	}
	return nil
}

func (s *OAuthService) findOrCreateUser(provider string, info *oauth.UserInfo) (*usermodels.User, error) {
	// 1. Check if already linked via oauth_providers table
	op, err := s.oauthRepo.FindByProvider(provider, info.ID)
	if err != nil {
		return nil, errors.InternalServerError("Failed to find OAuth provider record", err)
	}
	if op != nil {
		user, err := s.userRepo.FindByID(op.UserID)
		if err != nil {
			return nil, errors.InternalServerError("Failed to find linked user", err)
		}
		if user == nil {
			return nil, errors.ErrUserNotFound
		}
		if !user.IsActive() {
			return nil, errors.Forbidden("Account is not active", nil)
		}
		_ = s.userRepo.UpdateLastLogin(user.ID)
		return user, nil
	}

	// 2. Check if a user with the same email already exists
	existingUser, err := s.userRepo.FindByEmail(info.Email)
	if err != nil {
		return nil, errors.InternalServerError("Failed to check email", err)
	}
	if existingUser != nil {
		// Only auto-link when the provider has verified the email address.
		// An unverified email could be forged by the OAuth provider, allowing
		// an attacker to take over an existing account.
		if !info.EmailVerified {
			return nil, errors.Conflict("An account with this email already exists. Please log in and link your "+provider+" account manually.", nil)
		}
		if !existingUser.IsActive() {
			return nil, errors.Forbidden("Account is not active", nil)
		}
		_ = s.userRepo.UpdateLastLogin(existingUser.ID)
		return existingUser, nil
	}

	// 3. Create a brand-new user
	authProvider := usermodels.AuthProvider(provider)

	// Generate a unique placeholder phone for OAuth users
	// Format: oauth_{provider}_{uuid} to ensure uniqueness
	placeholderPhone := fmt.Sprintf("oauth_%s_%s", provider, uuid.New().String()[:8])

	user := &usermodels.User{
		Email:         info.Email,
		Phone:         placeholderPhone,
		PasswordHash:  "",
		FirstName:     info.FirstName,
		LastName:      info.LastName,
		Role:          usermodels.RoleCustomer,
		Status:        usermodels.StatusActive,
		Provider:      authProvider,
		ProviderID:    &info.ID,
		EmailVerified: info.EmailVerified,
		Language:      "en",
	}
	if info.Picture != "" {
		user.Avatar = &info.Picture
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, errors.InternalServerError("Failed to create user", err)
	}

	return user, nil
}

func (s *OAuthService) upsertOAuthProvider(userID uuid.UUID, provider, providerUserID string, token *oauth.Token) error {
	op := &authomodels.OAuthProvider{
		UserID:         userID,
		Provider:       provider,
		ProviderUserID: providerUserID,
	}

	if token != nil {
		if token.AccessToken != "" {
			op.AccessToken = &token.AccessToken
		}
		if token.RefreshToken != "" {
			op.RefreshToken = &token.RefreshToken
		}
		if !token.ExpiresAt.IsZero() {
			op.ExpiresAt = &token.ExpiresAt
		}
	}

	if err := s.oauthRepo.Upsert(op); err != nil {
		return errors.InternalServerError("Failed to save OAuth provider link", err)
	}
	return nil
}

// generateState creates a cryptographically random 32-byte hex string
func generateState() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
