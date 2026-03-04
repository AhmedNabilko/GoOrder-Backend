package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/facebook"
)

// facebookHTTPClient is used for all outbound requests; a timeout prevents goroutine
// leaks when the upstream provider is slow or unresponsive.
var facebookHTTPClient = &http.Client{Timeout: 10 * time.Second}

// FacebookOAuth implements the Provider interface for Facebook OAuth2
type FacebookOAuth struct {
	config *oauth2.Config
}

// NewFacebookOAuth creates a new Facebook OAuth2 provider
func NewFacebookOAuth(appID, appSecret, redirectURL string) *FacebookOAuth {
	return &FacebookOAuth{
		config: &oauth2.Config{
			ClientID:     appID,
			ClientSecret: appSecret,
			RedirectURL:  redirectURL,
			Scopes:       []string{"email", "public_profile"},
			Endpoint:     facebook.Endpoint,
		},
	}
}

// GetAuthURL returns the Facebook authorization URL
func (f *FacebookOAuth) GetAuthURL(state string) (string, error) {
	return f.config.AuthCodeURL(state), nil
}

// ExchangeCode exchanges an authorization code for Facebook tokens
func (f *FacebookOAuth) ExchangeCode(code string) (*Token, error) {
	ctx := context.Background()
	token, err := f.config.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("facebook: failed to exchange code: %w", err)
	}

	oauthToken := &Token{
		AccessToken: token.AccessToken,
	}
	if token.RefreshToken != "" {
		oauthToken.RefreshToken = token.RefreshToken
	}

	return oauthToken, nil
}

// GetUserInfo retrieves the Facebook user's profile
func (f *FacebookOAuth) GetUserInfo(accessToken string) (*UserInfo, error) {
	const userInfoURL = "https://graph.facebook.com/me?fields=id,email,first_name,last_name,picture"

	req, err := http.NewRequest(http.MethodGet, userInfoURL, nil)
	if err != nil {
		return nil, fmt.Errorf("facebook: failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := facebookHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("facebook: failed to fetch user info: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("facebook: unexpected status %d: %s", resp.StatusCode, string(body))
	}

	var raw struct {
		ID        string `json:"id"`
		Email     string `json:"email"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Picture   struct {
			Data struct {
				URL string `json:"url"`
			} `json:"data"`
		} `json:"picture"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("facebook: failed to decode user info: %w", err)
	}

	if raw.ID == "" {
		return nil, fmt.Errorf("facebook: provider returned an empty user ID")
	}

	return &UserInfo{
		ID:            raw.ID,
		Email:         raw.Email,
		EmailVerified: false, // Facebook does not expose a verified-email claim
		FirstName:     raw.FirstName,
		LastName:      raw.LastName,
		Picture:       raw.Picture.Data.URL,
		Provider:      ProviderFacebook,
	}, nil
}
