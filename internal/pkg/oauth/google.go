package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

// httpClient is used for all outbound requests; a timeout prevents goroutine leaks
// when the upstream provider is slow or unresponsive.
var googleHTTPClient = &http.Client{Timeout: 10 * time.Second}

// GoogleOAuth implements the Provider interface for Google OAuth2
type GoogleOAuth struct {
	config *oauth2.Config
}

// NewGoogleOAuth creates a new Google OAuth2 provider
func NewGoogleOAuth(clientID, clientSecret, redirectURL string) *GoogleOAuth {
	return &GoogleOAuth{
		config: &oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL,
			Scopes: []string{
				"https://www.googleapis.com/auth/userinfo.email",
				"https://www.googleapis.com/auth/userinfo.profile",
			},
			Endpoint: google.Endpoint,
		},
	}
}

// GetAuthURL returns the Google authorization URL
func (g *GoogleOAuth) GetAuthURL(state string) (string, error) {
	return g.config.AuthCodeURL(state, oauth2.AccessTypeOffline), nil
}

// ExchangeCode exchanges an authorization code for Google tokens
func (g *GoogleOAuth) ExchangeCode(code string) (*Token, error) {
	ctx := context.Background()
	token, err := g.config.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("google: failed to exchange code: %w", err)
	}

	oauthToken := &Token{
		AccessToken: token.AccessToken,
	}
	if token.RefreshToken != "" {
		oauthToken.RefreshToken = token.RefreshToken
	}
	if !token.Expiry.IsZero() {
		oauthToken.ExpiresAt = token.Expiry
	}

	return oauthToken, nil
}

// GetUserInfo retrieves the Google user's profile
func (g *GoogleOAuth) GetUserInfo(accessToken string) (*UserInfo, error) {
	const userInfoURL = "https://www.googleapis.com/oauth2/v3/userinfo"

	req, err := http.NewRequest(http.MethodGet, userInfoURL, nil)
	if err != nil {
		return nil, fmt.Errorf("google: failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := googleHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("google: failed to fetch user info: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("google: unexpected status %d: %s", resp.StatusCode, string(body))
	}

	var raw struct {
		Sub           string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		GivenName     string `json:"given_name"`
		FamilyName    string `json:"family_name"`
		Picture       string `json:"picture"`
		Name          string `json:"name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("google: failed to decode user info: %w", err)
	}

	firstName := raw.GivenName
	lastName := raw.FamilyName
	if firstName == "" && raw.Name != "" {
		// Fall back to the full display name: split on the first space.
		parts := strings.SplitN(raw.Name, " ", 2)
		firstName = parts[0]
		if len(parts) == 2 {
			lastName = parts[1]
		}
	}

	return &UserInfo{
		ID:            raw.Sub,
		Email:         raw.Email,
		EmailVerified: raw.EmailVerified,
		FirstName:     firstName,
		LastName:      lastName,
		Picture:       raw.Picture,
		Provider:      ProviderGoogle,
	}, nil
}
