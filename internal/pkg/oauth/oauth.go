package oauth

import "time"

// Provider name constants
const (
	ProviderGoogle   = "google"
	ProviderFacebook = "facebook"
	ProviderApple    = "apple"
)

// UserInfo holds the user information returned by an OAuth provider
type UserInfo struct {
	Provider      string // e.g. "google", "github"
	ID            string // Provider-specific unique user identifier
	Email         string
	FirstName     string
	LastName      string
	Picture       string
	EmailVerified bool
}

// Token holds the token pair returned by an OAuth provider
type Token struct {
	AccessToken  string
	RefreshToken string
	ExpiresAt    time.Time
	IDToken      string // For providers like Apple that return an id_token
}

// Provider is the common interface for all OAuth2 providers
type Provider interface {
	// GetAuthURL returns the authorization URL the user should be redirected to.
	// state is an opaque value used for CSRF protection.
	GetAuthURL(state string) (string, error)

	// ExchangeCode exchanges the authorization code for an access token.
	ExchangeCode(code string) (*Token, error)

	// GetUserInfo retrieves the authenticated user's profile from the provider.
	GetUserInfo(accessToken string) (*UserInfo, error)
}
