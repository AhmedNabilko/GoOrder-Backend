package config

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server     ServerConfig
	Database   DatabaseConfig
	JWT        JWTConfig
	Redis      RedisConfig
	AWS        AWSConfig
	PayMob     PayMobConfig
	OAuth      OAuthConfig
	FCM        FCMConfig
	Firebase   FirebaseConfig
	Email      EmailConfig
	Promotions PromotionsConfig
	App        AppConfig
	SMS        SMSConfig
	Bunny      BunnyConfig
	AI         AIConfig
}

// AIConfig holds the configuration for the AI orchestration module.
type AIConfig struct {
	Provider       string        // LLM provider identifier: "openai" or "gemini"
	APIKey         string        // LLM provider API key
	BaseURL        string        // Base URL override (empty = use provider default)
	Model          string        // Model name, e.g. "gpt-4o" or "gemini-2.0-flash"
	MaxTokens      int           // Maximum response tokens
	Temperature    float64       // Sampling temperature (0.0–2.0)
	SystemPrompt   string        // Base system prompt injected on every request
	SessionTTL     time.Duration // Redis session TTL (default 30m)
	MaxMessages    int           // Sliding-window max messages per session (default 20)
	ToolTimeout    time.Duration // Default per-tool execution timeout (default 10s)
	RateLimit      int           // Requests per minute per user (default 10)
	IdempotencyTTL time.Duration // Idempotency key TTL (default 5m)
	Environment    string        // Server environment ("development" or "production")
}

type ServerConfig struct {
	Port        string
	Environment string
}

type DatabaseConfig struct {
	Host            string
	Port            string
	User            string
	Password        string
	DBName          string
	SSLMode         string
	TimeZone        string
	LogLevel        string
	MaxIdleConns    int
	MaxOpenConns    int
	ConnMaxLifetime int
}

type JWTConfig struct {
	Secret        string
	AccessExpiry  time.Duration
	RefreshExpiry time.Duration
}

type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
}

type AWSConfig struct {
	Region          string
	AccessKeyID     string
	SecretAccessKey string
	S3BucketName    string
	R2AccountID     string // Cloudflare account ID (required for R2 endpoint)
	R2PublicDomain  string // Optional custom domain; empty = use pub-<bucket>.r2.dev
}

type PayMobConfig struct {
	APIKey         string
	SecretKey      string
	IntegrationID  string
	BaseURL        string
	PaymentMethods []int
}

type OAuthConfig struct {
	Google   OAuthProvider
	Facebook OAuthProvider
}

type OAuthProvider struct {
	ClientID        string
	ClientSecret    string
	RedirectURL     string
	MobileClientIDs []string
}

type FCMConfig struct {
	ServerKey string
	SenderID  string
}

type FirebaseConfig struct {
	ServiceAccount string
}

type EmailConfig struct {
	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPassword string
}

type AppConfig struct {
	Name        string
	FrontendURL string
	BackendURL  string
}

type PromotionsConfig struct {
	EvaluationTimeoutMs       int
	AbuseWindowMinutes        int
	DefaultMaxInvalidAttempts int
}

type SMSConfig struct {
	ApiUrl      string
	ApiKey      string
	ApiEmail    string
	ApiPassword string
	SenderID    string
	Timeout     time.Duration
	CACertPEM   string
	InsecureTLS bool
}

type BunnyConfig struct {
	StorageKey  string
	StorageZone string
	APIKey      string
	Timeout     time.Duration
}

func LoadConfig() (*Config, error) {
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")
	viper.AutomaticEnv()

	// Set defaults
	viper.SetDefault("PORT", "8080")
	viper.SetDefault("ENV", "development")
	viper.SetDefault("APP_NAME", "GoOrder")
	viper.SetDefault("DB_HOST", "localhost")
	viper.SetDefault("DB_PORT", "5432")
	viper.SetDefault("DB_SSLMODE", "disable")
	viper.SetDefault("DB_TIMEZONE", "UTC")
	viper.SetDefault("DB_LOG_LEVEL", "info")
	viper.SetDefault("DB_MAX_IDLE_CONNS", 10)
	viper.SetDefault("DB_MAX_OPEN_CONNS", 100)
	viper.SetDefault("DB_CONN_MAX_LIFETIME", 60)
	viper.SetDefault("REDIS_HOST", "localhost")
	viper.SetDefault("REDIS_PORT", "6379")
	viper.SetDefault("REDIS_DB", 0)
	viper.SetDefault("PROMOTIONS_EVALUATION_TIMEOUT_MS", 300)
	viper.SetDefault("PROMOTIONS_ABUSE_WINDOW_MINUTES", 60)
	viper.SetDefault("PROMOTIONS_DEFAULT_MAX_INVALID_ATTEMPTS", 10)
	viper.SetDefault("SMS_TIMEOUT", 10)
	viper.SetDefault("BUNNY_TIMEOUT", 60)
	// AI orchestration defaults
	viper.SetDefault("AI_PROVIDER", "openai")
	viper.SetDefault("AI_MODEL", "gpt-4o")
	viper.SetDefault("AI_MAX_TOKENS", 1024)
	viper.SetDefault("AI_TEMPERATURE", 0.3)
	viper.SetDefault("AI_SESSION_TTL", "30m")
	viper.SetDefault("AI_MAX_MESSAGES", 20)
	viper.SetDefault("AI_TOOL_TIMEOUT", "10s")
	viper.SetDefault("AI_RATE_LIMIT", 10)
	viper.SetDefault("AI_IDEMPOTENCY_TTL", "5m")

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
		// Config file not found; using defaults and environment variables
	}

	config := &Config{
		Server: ServerConfig{
			Port:        viper.GetString("PORT"),
			Environment: viper.GetString("ENV"),
		},
		Database: DatabaseConfig{
			Host:            viper.GetString("DB_HOST"),
			Port:            viper.GetString("DB_PORT"),
			User:            viper.GetString("DB_USER"),
			Password:        viper.GetString("DB_PASSWORD"),
			DBName:          viper.GetString("DB_NAME"),
			SSLMode:         viper.GetString("DB_SSLMODE"),
			TimeZone:        viper.GetString("DB_TIMEZONE"),
			LogLevel:        viper.GetString("DB_LOG_LEVEL"),
			MaxIdleConns:    viper.GetInt("DB_MAX_IDLE_CONNS"),
			MaxOpenConns:    viper.GetInt("DB_MAX_OPEN_CONNS"),
			ConnMaxLifetime: viper.GetInt("DB_CONN_MAX_LIFETIME"),
		},
		JWT: JWTConfig{
			Secret:        viper.GetString("JWT_SECRET"),
			AccessExpiry:  viper.GetDuration("JWT_ACCESS_EXPIRY"),
			RefreshExpiry: viper.GetDuration("JWT_REFRESH_EXPIRY"),
		},
		Redis: RedisConfig{
			Host:     viper.GetString("REDIS_HOST"),
			Port:     viper.GetString("REDIS_PORT"),
			Password: viper.GetString("REDIS_PASSWORD"),
			DB:       viper.GetInt("REDIS_DB"),
		},
		AWS: AWSConfig{
			Region:          viper.GetString("AWS_REGION"),
			AccessKeyID:     viper.GetString("AWS_ACCESS_KEY_ID"),
			SecretAccessKey: viper.GetString("AWS_SECRET_ACCESS_KEY"),
			S3BucketName:    viper.GetString("S3_BUCKET_NAME"),
			R2AccountID:     viper.GetString("R2_ACCOUNT_ID"),
			R2PublicDomain:  viper.GetString("R2_PUBLIC_DOMAIN"),
		},
		PayMob: PayMobConfig{
			APIKey:         viper.GetString("PAYMOB_API_KEY"),
			SecretKey:      viper.GetString("PAYMOB_SECRET_KEY"),
			IntegrationID:  viper.GetString("PAYMOB_INTEGRATION_ID"),
			BaseURL:        viper.GetString("PAYMOB_BASE_URL"),
			PaymentMethods: parseIntSlice(viper.GetString("PAYMOB_PAYMENT_METHODS")),
		},
		OAuth: OAuthConfig{
			Google: OAuthProvider{
				ClientID:        viper.GetString("GOOGLE_CLIENT_ID"),
				ClientSecret:    viper.GetString("GOOGLE_CLIENT_SECRET"),
				RedirectURL:     viper.GetString("GOOGLE_REDIRECT_URL"),
				MobileClientIDs: parseStringSlice(viper.GetString("GOOGLE_MOBILE_CLIENT_IDS")),
			},
			Facebook: OAuthProvider{
				ClientID:     viper.GetString("FACEBOOK_APP_ID"),
				ClientSecret: viper.GetString("FACEBOOK_APP_SECRET"),
				RedirectURL:  viper.GetString("FACEBOOK_REDIRECT_URL"),
			},
		},
		FCM: FCMConfig{
			ServerKey: viper.GetString("FCM_SERVER_KEY"),
			SenderID:  viper.GetString("FCM_SENDER_ID"),
		},
		Firebase: FirebaseConfig{
			ServiceAccount: viper.GetString("FIREBASE_SERVICE_ACCOUNT"),
		},
		Email: EmailConfig{
			SMTPHost:     viper.GetString("SMTP_HOST"),
			SMTPPort:     viper.GetInt("SMTP_PORT"),
			SMTPUser:     viper.GetString("SMTP_USER"),
			SMTPPassword: viper.GetString("SMTP_PASSWORD"),
		},
		Promotions: PromotionsConfig{
			EvaluationTimeoutMs:       viper.GetInt("PROMOTIONS_EVALUATION_TIMEOUT_MS"),
			AbuseWindowMinutes:        viper.GetInt("PROMOTIONS_ABUSE_WINDOW_MINUTES"),
			DefaultMaxInvalidAttempts: viper.GetInt("PROMOTIONS_DEFAULT_MAX_INVALID_ATTEMPTS"),
		},
		App: AppConfig{
			Name:        viper.GetString("APP_NAME"),
			FrontendURL: viper.GetString("FRONTEND_URL"),
			BackendURL:  viper.GetString("BACKEND_URL"),
		},
		SMS: SMSConfig{
			ApiUrl:      viper.GetString("SMS_API_URL"),
			ApiKey:      viper.GetString("SMS_API_KEY"),
			ApiEmail:    viper.GetString("SMS_API_EMAIL"),
			ApiPassword: viper.GetString("SMS_API_PASSWORD"),
			SenderID:    viper.GetString("SMS_SENDER_ID"),
			Timeout:     viper.GetDuration("SMS_TIMEOUT") * time.Second,
			CACertPEM:   viper.GetString("SMS_CA_CERT_PEM"),
			InsecureTLS: viper.GetBool("SMS_INSECURE_SKIP_VERIFY"),
		},
		Bunny: BunnyConfig{
			StorageKey:  viper.GetString("BUNNY_STORAGE_KEY"),
			StorageZone: viper.GetString("BUNNY_STORAGE_ZONE"),
			APIKey:      viper.GetString("BUNNY_API_KEY"),
			Timeout:     viper.GetDuration("BUNNY_TIMEOUT") * time.Second,
		},
		AI: AIConfig{
			Provider:       viper.GetString("AI_PROVIDER"),
			APIKey:         viper.GetString("AI_API_KEY"),
			BaseURL:        viper.GetString("AI_BASE_URL"),
			Model:          viper.GetString("AI_MODEL"),
			MaxTokens:      viper.GetInt("AI_MAX_TOKENS"),
			Temperature:    viper.GetFloat64("AI_TEMPERATURE"),
			SystemPrompt:   viper.GetString("AI_SYSTEM_PROMPT"),
			SessionTTL:     viper.GetDuration("AI_SESSION_TTL"),
			MaxMessages:    viper.GetInt("AI_MAX_MESSAGES"),
			ToolTimeout:    viper.GetDuration("AI_TOOL_TIMEOUT"),
			RateLimit:      viper.GetInt("AI_RATE_LIMIT"),
			IdempotencyTTL: viper.GetDuration("AI_IDEMPOTENCY_TTL"),
			Environment:    viper.GetString("ENV"),
		},
	}

	return config, nil
}

// Validate checks that all required configuration values are present.
func (c *Config) Validate() error {
	var missing []string

	if c.JWT.Secret == "" {
		missing = append(missing, "JWT_SECRET")
	}
	if c.Database.User == "" {
		missing = append(missing, "DB_USER")
	}
	if c.Database.Password == "" {
		missing = append(missing, "DB_PASSWORD")
	}
	if c.Database.DBName == "" {
		missing = append(missing, "DB_NAME")
	}
	if c.Bunny.APIKey == "" {
		missing = append(missing, "BUNNY_API_KEY")
	}
	if c.Bunny.StorageZone == "" {
		missing = append(missing, "BUNNY_STORAGE_ZONE")
	}
	if c.Bunny.StorageKey == "" {
		missing = append(missing, "BUNNY_STORAGE_KEY")
	}

	if len(missing) > 0 {
		return fmt.Errorf("missing required configuration: %v", missing)
	}
	return nil
}

func (c *DatabaseConfig) GetDSN() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode)
}

func (c *RedisConfig) GetAddress() string {
	return fmt.Sprintf("%s:%s", c.Host, c.Port)
}

func parseIntSlice(value string) []int {
	if value == "" {
		return nil
	}
	result := []int{}
	for s := range strings.SplitSeq(value, ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if n, err := strconv.Atoi(s); err == nil {
			result = append(result, n)
		}
	}
	return result
}

func parseStringSlice(value string) []string {
	if value == "" {
		return nil
	}

	result := []string{}
	for s := range strings.SplitSeq(value, ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		result = append(result, s)
	}

	if len(result) == 0 {
		return nil
	}

	return result
}
