package fcm

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type FirebaseConfig struct {
	ServiceAccount string
}

type serviceAccount struct {
	Type                    string `json:"type"`
	ProjectID               string `json:"project_id"`
	PrivateKeyID            string `json:"private_key_id"`
	PrivateKey              string `json:"private_key"`
	ClientEmail             string `json:"client_email"`
	ClientID                string `json:"client_id"`
	AuthURI                 string `json:"auth_uri"`
	TokenURI                string `json:"token_uri"`
	AuthProviderX509CertURL string `json:"auth_provider_x509_cert_url"`
	ClientX509CertURL       string `json:"client_x509_cert_url"`
}

type Client struct {
	cfg         *FirebaseConfig
	httpClient  *http.Client
	sa          *serviceAccount
	token       string
	tokenExpiry time.Time
}

func NewClient(cfg *FirebaseConfig) *Client {
	var sa *serviceAccount

	raw := cfg.ServiceAccount
	if raw == "" {
		raw = os.Getenv("FIREBASE_SERVICE_ACCOUNT")
	}

	if raw != "" {
		decoded, err := base64.StdEncoding.DecodeString(raw)
		if err == nil {
			var saParsed serviceAccount
			if err := json.Unmarshal(decoded, &saParsed); err == nil && saParsed.ProjectID != "" {
				sa = &saParsed
			}
		}
	}

	if sa == nil && os.Getenv("GOOGLE_CLOUD_PROJECT") != "" {
		sa = &serviceAccount{
			ProjectID:   os.Getenv("GOOGLE_CLOUD_PROJECT"),
			PrivateKey:  "",
			ClientEmail: "",
		}
	}

	return &Client{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		sa:         sa,
	}
}

func (c *Client) getAccessToken() (string, error) {
	if c.token != "" && time.Now().Before(c.tokenExpiry.Add(-30*time.Second)) {
		return c.token, nil
	}

	if c.sa == nil || c.sa.PrivateKey == "" {
		return "", fmt.Errorf("FIREBASE_SERVICE_ACCOUNT not configured")
	}

	claims := jwt.MapClaims{
		"iss": c.sa.ClientEmail,
		"sub": c.sa.ClientEmail,
		"aud": "https://oauth2.googleapis.com/token",
		"iat": time.Now().Unix(),
		"exp": time.Now().Add(1 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	privateKey := c.sa.PrivateKey
	tokenString, err := token.SignedString([]byte(privateKey))
	if err != nil {
		return "", fmt.Errorf("failed to sign JWT: %w", err)
	}

	req, _ := http.NewRequest("POST", "https://oauth2.googleapis.com/token", nil)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.URL.RawQuery = "grant_type=jwt_bearer&assertion=" + tokenString

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var tr struct {
		AccessToken string
		ExpiresIn   int
	}
	if err := json.NewDecoder(resp.Body).Decode(&tr); err != nil {
		return "", fmt.Errorf("failed to decode access token response: %w", err)
	}

	c.token = tr.AccessToken
	c.tokenExpiry = time.Now().Add(time.Duration(tr.ExpiresIn) * time.Second)
	return c.token, nil
}

func (c *Client) ProjectID() string {
	if c.sa != nil {
		return c.sa.ProjectID
	}
	return ""
}

type NotificationPayload struct {
	Title string         `json:"title"`
	Body  string         `json:"body"`
	Data  map[string]any `json:"data,omitempty"`
}

type androidCfg struct {
	Priority string `json:"priority"`
	TTL      string `json:"ttl"`
}

type fcmMessage struct {
	Token        string              `json:"token,omitempty"`
	Topic        string              `json:"topic,omitempty"`
	Notification NotificationPayload `json:"notification"`
	Data         map[string]any      `json:"data,omitempty"`
	Android      androidCfg          `json:"android"`
}

func (c *Client) Send(ctx context.Context, token string, payload NotificationPayload) error {
	accessToken, err := c.getAccessToken()
	if err != nil {
		return err
	}

	msg := fcmMessage{
		Token:        token,
		Notification: payload,
		Data:         payload.Data,
		Android:      androidCfg{Priority: "HIGH", TTL: "24h"},
	}

	body, _ := json.Marshal(msg)
	projectID := c.ProjectID()
	if projectID == "" {
		projectID = os.Getenv("FIREBASE_PROJECT_ID")
	}

	req, _ := http.NewRequestWithContext(ctx, "POST",
		fmt.Sprintf("https://fcm.googleapis.com/v1/projects/%s/messages:send", projectID),
		bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("FCM error: %d", resp.StatusCode)
	}
	return nil
}

func (c *Client) SendToMultiple(ctx context.Context, tokens []string, payload NotificationPayload) error {
	if len(tokens) == 0 {
		return nil
	}

	for _, token := range tokens {
		if err := c.Send(ctx, token, payload); err != nil {
			return err
		}
	}
	return nil
}

func (c *Client) SendToTopic(ctx context.Context, topic string, payload NotificationPayload) error {
	accessToken, err := c.getAccessToken()
	if err != nil {
		return err
	}

	msg := fcmMessage{
		Topic:        topic,
		Notification: payload,
		Data:         payload.Data,
		Android:      androidCfg{Priority: "HIGH", TTL: "24h"},
	}

	body, _ := json.Marshal(msg)
	projectID := c.ProjectID()
	if projectID == "" {
		projectID = os.Getenv("FIREBASE_PROJECT_ID")
	}

	req, _ := http.NewRequestWithContext(ctx, "POST",
		fmt.Sprintf("https://fcm.googleapis.com/v1/projects/%s/messages:send", projectID),
		bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("FCM error: %d", resp.StatusCode)
	}
	return nil
}
