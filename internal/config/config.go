package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

// Config represents the application configuration
type Config struct {
	Database  DatabaseConfig
	Server    ServerConfig
	Logging   LoggingConfig
	Clerk     ClerkConfig
	JWT       JWTConfig
	SIWE      SIWEConfig
	KYC       KYCConfig
	WebSocket WebSocketConfig
	RateLimit RateLimitConfig
	CORS      CORSConfig
	Paxeer    PaxeerConfig
}

// DatabaseConfig holds Postgres configuration
type DatabaseConfig struct {
	URL             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// ServerConfig holds server configuration
type ServerConfig struct {
	Address      string
	HTTPPort     int
	Environment  string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

// LoggingConfig holds logging configuration
type LoggingConfig struct {
	Level  string
	Format string
}

// ClerkConfig holds Clerk authentication configuration
type ClerkConfig struct {
	SecretKey      string
	PublishableKey string
	APIURL         string
}

// JWTConfig holds JWT token configuration
type JWTConfig struct {
	Secret        string
	Expiry        time.Duration
	RefreshExpiry time.Duration
}

// SIWEConfig holds Sign-In with Ethereum configuration
type SIWEConfig struct {
	Domain   string
	NonceTTL time.Duration
}

// KYCConfig holds KYC provider configuration
type KYCConfig struct {
	WebhookSecret string
	ProviderURL   string
}

// WebSocketConfig holds WebSocket configuration
type WebSocketConfig struct {
	Enabled     bool
	PingPeriod  time.Duration
	PongTimeout time.Duration
}

// RateLimitConfig holds rate limiting configuration
type RateLimitConfig struct {
	Enabled      bool
	RequestsPerMinute int
}

// CORSConfig holds CORS configuration
type CORSConfig struct {
	AllowedOrigins []string
}

// PaxeerConfig holds Paxeer network configuration
type PaxeerConfig struct {
	RPCURL             string
	ChainID            int
	DeployerPrivateKey string
}

// Load reads configuration from environment variables and config files
func Load() (*Config, error) {
	v := viper.New()

	// Set default values
	setDefaults(v)

	// Read from environment variables
	v.AutomaticEnv()

	// Optionally read from config file
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath("./configs")
	v.AddConfigPath(".")

	// Config file is optional
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
	}

	config := &Config{
		Database: DatabaseConfig{
			URL:             v.GetString("DATABASE_URL"),
			MaxOpenConns:    v.GetInt("DATABASE_MAX_OPEN_CONNS"),
			MaxIdleConns:    v.GetInt("DATABASE_MAX_IDLE_CONNS"),
			ConnMaxLifetime: v.GetDuration("DATABASE_CONN_MAX_LIFETIME"),
		},
		Server: ServerConfig{
			HTTPPort:    v.GetInt("HTTP_PORT"),
			Environment: v.GetString("ENVIRONMENT"),
		},
		Logging: LoggingConfig{
			Level:  v.GetString("LOG_LEVEL"),
			Format: v.GetString("LOG_FORMAT"),
		},
		Clerk: ClerkConfig{
			SecretKey:      v.GetString("CLERK_SECRET_KEY"),
			PublishableKey: v.GetString("CLERK_PUBLISHABLE_KEY"),
			APIURL:         v.GetString("CLERK_API_URL"),
		},
		JWT: JWTConfig{
			Secret:        v.GetString("JWT_SECRET"),
			Expiry:        v.GetDuration("JWT_EXPIRY"),
			RefreshExpiry: v.GetDuration("JWT_REFRESH_EXPIRY"),
		},
		SIWE: SIWEConfig{
			Domain:   v.GetString("SIWE_DOMAIN"),
			NonceTTL: v.GetDuration("SIWE_NONCE_TTL"),
		},
		KYC: KYCConfig{
			WebhookSecret: v.GetString("KYC_WEBHOOK_SECRET"),
			ProviderURL:   v.GetString("KYC_PROVIDER_API_URL"),
		},
		WebSocket: WebSocketConfig{
			Enabled:     v.GetBool("WEBSOCKET_ENABLED"),
			PingPeriod:  v.GetDuration("WEBSOCKET_PING_PERIOD"),
			PongTimeout: v.GetDuration("WEBSOCKET_PONG_TIMEOUT"),
		},
		RateLimit: RateLimitConfig{
			Enabled:           v.GetBool("RATE_LIMIT_ENABLED"),
			RequestsPerMinute: v.GetInt("RATE_LIMIT_REQUESTS_PER_MINUTE"),
		},
		CORS: CORSConfig{
			AllowedOrigins: v.GetStringSlice("CORS_ALLOWED_ORIGINS"),
		},
		Paxeer: PaxeerConfig{
			RPCURL:             v.GetString("PAXEER_RPC_URL"),
			ChainID:            v.GetInt("PAXEER_CHAIN_ID"),
			DeployerPrivateKey: v.GetString("PAXEER_DEPLOYER_PRIVATE_KEY"),
		},
	}

	// Validate configuration
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return config, nil
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.Database.URL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}

	if c.Server.HTTPPort <= 0 || c.Server.HTTPPort > 65535 {
		return fmt.Errorf("invalid HTTP_PORT: %d", c.Server.HTTPPort)
	}

	validEnvs := map[string]bool{
		"development": true,
		"staging":     true,
		"production":  true,
	}
	if !validEnvs[c.Server.Environment] {
		return fmt.Errorf("invalid ENVIRONMENT: %s (must be development, staging, or production)", c.Server.Environment)
	}

	if c.Clerk.SecretKey == "" {
		return fmt.Errorf("CLERK_SECRET_KEY is required")
	}

	if c.JWT.Secret == "" {
		return fmt.Errorf("JWT_SECRET is required")
	}

	if c.SIWE.Domain == "" {
		return fmt.Errorf("SIWE_DOMAIN is required")
	}

	return nil
}

// IsProd returns true if running in production
func (c *Config) IsProd() bool {
	return c.Server.Environment == "production"
}

// IsDev returns true if running in development
func (c *Config) IsDev() bool {
	return c.Server.Environment == "development"
}

func setDefaults(v *viper.Viper) {
	// Database defaults
	v.SetDefault("DATABASE_URL", "postgresql://postgres:postgres@localhost:5432/chainflow_account_manager?sslmode=disable")
	v.SetDefault("DATABASE_MAX_OPEN_CONNS", 50)
	v.SetDefault("DATABASE_MAX_IDLE_CONNS", 25)
	v.SetDefault("DATABASE_CONN_MAX_LIFETIME", "5m")

	// Server defaults
	v.SetDefault("HTTP_PORT", 8001)
	v.SetDefault("ENVIRONMENT", "development")

	// Logging defaults
	v.SetDefault("LOG_LEVEL", "info")
	v.SetDefault("LOG_FORMAT", "json")

	// Clerk defaults
	v.SetDefault("CLERK_API_URL", "https://api.clerk.com/v1")

	// JWT defaults
	v.SetDefault("JWT_EXPIRY", "24h")
	v.SetDefault("JWT_REFRESH_EXPIRY", "168h")

	// SIWE defaults
	v.SetDefault("SIWE_DOMAIN", "chainflowtrading.com")
	v.SetDefault("SIWE_NONCE_TTL", "10m")

	// WebSocket defaults
	v.SetDefault("WEBSOCKET_ENABLED", true)
	v.SetDefault("WEBSOCKET_PATH", "/ws")
	v.SetDefault("WEBSOCKET_PING_INTERVAL", "30s")
	v.SetDefault("WEBSOCKET_PONG_TIMEOUT", "60s")

	// Rate limit defaults
	v.SetDefault("RATE_LIMIT_ENABLED", true)
	v.SetDefault("RATE_LIMIT_REQUESTS_PER_SECOND", 100)

	// CORS defaults
	v.SetDefault("CORS_ALLOWED_ORIGINS", []string{
		"http://localhost:3000",
		"http://localhost:3001",
	})

	// Paxeer defaults
	v.SetDefault("PAXEER_CHAIN_ID", 229)
}
