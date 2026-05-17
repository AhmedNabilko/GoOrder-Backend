package oauth

import (
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	appleAuthURL  = "https://appleid.apple.com/auth/authorize"
	appleTokenURL = "https://appleid.apple.com/auth/token"
)

var appleHTTPClient = &http.Client{Timeout: 10 * time.Second}

type appleTokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	IDToken      string `json:"id_token"`
}

type appleErrorResponse struct {
	Error string `json:"error"`
}

type appleUserJSON struct {
	Name  *appleUserName  `json:"name"`
	Email string          `json:"email"`
}

type appleUserName struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
}

type AppleOAuth struct {
	clientID        string
	teamID          string
	keyID           string
	privateKey      []byte
	redirectURL     string
	clientSecretTTL time.Duration
}

func NewAppleOAuth(clientID, teamID, keyID, privateKey, redirectURL string) *AppleOAuth {
	return &AppleOAuth{
		clientID:        clientID,
		teamID:          teamID,
		keyID:           keyID,
		privateKey:      []byte(privateKey),
		redirectURL:     redirectURL,
		clientSecretTTL: 5 * time.Minute,
	}
}

func (a *AppleOAuth) GetAuthURL(state string) (string, error) {
	params := url.Values{}
	params.Set("response_type", "code")
	params.Set("response_mode", "form_post")
	params.Set("client_id", a.clientID)
	params.Set("redirect_uri", a.redirectURL)
	params.Set("state", state)
	params.Set("scope", "name email")

	return appleAuthURL + "?" + params.Encode(), nil
}

func (a *AppleOAuth) ExchangeCode(code string) (*Token, error) {
	clientSecret, err := a.generateClientSecret()
	if err != nil {
		return nil, fmt.Errorf("apple: failed to generate client secret: %w", err)
	}

	data := url.Values{}
	data.Set("client_id", a.clientID)
	data.Set("client_secret", clientSecret)
	data.Set("code", code)
	data.Set("grant_type", "authorization_code")
	data.Set("redirect_uri", a.redirectURL)

	req, err := http.NewRequest(http.MethodPost, appleTokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("apple: failed to create token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := appleHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("apple: token request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("apple: failed to read token response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var errResp appleErrorResponse
		if json.Unmarshal(body, &errResp) == nil && errResp.Error != "" {
			return nil, fmt.Errorf("apple: token error: %s", errResp.Error)
		}
		return nil, fmt.Errorf("apple: token request returned status %d: %s", resp.StatusCode, string(body))
	}

	var tokenResp appleTokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, fmt.Errorf("apple: failed to decode token response: %w", err)
	}

	token := &Token{
		AccessToken: tokenResp.AccessToken,
		IDToken:     tokenResp.IDToken,
		ExpiresAt:   time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second),
	}
	if tokenResp.RefreshToken != "" {
		token.RefreshToken = tokenResp.RefreshToken
	}

	return token, nil
}

func (a *AppleOAuth) GetUserInfo(accessToken string) (*UserInfo, error) {
	token, _, err := new(jwt.Parser).ParseUnverified(accessToken, jwt.MapClaims{})
	if err != nil {
		return nil, fmt.Errorf("apple: failed to parse id_token: %w", err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("apple: invalid id_token claims")
	}

	sub, _ := claims["sub"].(string)
	if sub == "" {
		return nil, fmt.Errorf("apple: id_token missing subject claim")
	}

	email, _ := claims["email"].(string)
	emailVerified, _ := claims["email_verified"].(bool)

	return &UserInfo{
		ID:            sub,
		Email:         email,
		EmailVerified: emailVerified,
		Provider:      ProviderApple,
	}, nil
}

func (a *AppleOAuth) ParseUserJSON(userJSON string) (firstName, lastName string) {
	if userJSON == "" {
		return "", ""
	}

	var parsed appleUserJSON
	if err := json.Unmarshal([]byte(userJSON), &parsed); err != nil {
		return "", ""
	}

	if parsed.Name != nil {
		return parsed.Name.FirstName, parsed.Name.LastName
	}
	return "", ""
}

func (a *AppleOAuth) generateClientSecret() (string, error) {
	now := time.Now()

	block, _ := pem.Decode(a.privateKey)
	if block == nil {
		return "", fmt.Errorf("apple: failed to decode private key PEM")
	}

	privateKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return "", fmt.Errorf("apple: failed to parse private key: %w", err)
	}

	ecdsaKey, ok := privateKey.(*ecdsa.PrivateKey)
	if !ok {
		return "", fmt.Errorf("apple: private key is not ECDSA")
	}

	claims := jwt.MapClaims{
		"iss": a.teamID,
		"iat": now.Unix(),
		"exp": now.Add(a.clientSecretTTL).Unix(),
		"aud": "https://appleid.apple.com",
		"sub": a.clientID,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
	token.Header["kid"] = a.keyID

	signed, err := token.SignedString(ecdsaKey)
	if err != nil {
		return "", fmt.Errorf("apple: failed to sign client secret: %w", err)
	}

	return signed, nil
}
