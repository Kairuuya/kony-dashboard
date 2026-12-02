package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Environment       string
	InitialSetupToken string
	HTTP              HTTPConfig
	Database          DatabaseConfig
	Session           SessionConfig
	GoogleOAuth       GoogleOAuthConfig
	Storage           StorageConfig
}

type HTTPConfig struct {
	Host            string
	Port            int
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
}

type DatabaseConfig struct {
	URL             string
	MaxConns        int32
	MinConns        int32
	ConnectTimeout  time.Duration
	RequireTLS      bool
}

type SessionConfig struct {
	CookieName string
	TTL        time.Duration
	Secure     bool
}

type GoogleOAuthConfig struct {
	Enabled        bool
	ClientID       string
	ClientSecret   string
	RedirectURL    string
	AllowedDomain  string
	PostLoginPath  string
}

type StorageConfig struct {
	Endpoint  string
	Region    string
	Bucket    string
	AccessKey string
	SecretKey string
}

func Load() (Config, error) {
	env := getenvDefault("APP_ENV", "development")

	port, err := parseIntEnv("HTTP_PORT", 8080)
	if err != nil {
		return Config{}, err
	}
	if port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("invalid HTTP_PORT %d: must be between 1 and 65535", port)
	}

	readTimeout, err := parseDurationEnv("HTTP_READ_TIMEOUT", 15*time.Second)
	if err != nil {
		return Config{}, err
	}
	writeTimeout, err := parseDurationEnv("HTTP_WRITE_TIMEOUT", 30*time.Second)
	if err != nil {
		return Config{}, err
	}
	shutdownTimeout, err := parseDurationEnv("HTTP_SHUTDOWN_TIMEOUT", 10*time.Second)
	if err != nil {
		return Config{}, err
	}

	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dbURL == "" {
		return Config{}, fmt.Errorf("missing required environment variable DATABASE_URL")
	}
	maxConns, err := parseIntEnv("DB_MAX_CONNS", 15)
	if err != nil {
		return Config{}, err
	}
	minConns, err := parseIntEnv("DB_MIN_CONNS", 2)
	if err != nil {
		return Config{}, err
	}
	connectTimeout, err := parseDurationEnv("DB_CONNECT_TIMEOUT", 5*time.Second)
	if err != nil {
		return Config{}, err
	}
	requireTLS, err := parseBoolEnv("DB_REQUIRE_TLS", env == "production")
	if err != nil {
		return Config{}, err
	}

	sessionTTL, err := parseDurationEnv("SESSION_TTL", 24*time.Hour)
	if err != nil {
		return Config{}, err
	}
	sessionSecure, err := parseBoolEnv("SESSION_COOKIE_SECURE", env == "production")
	if err != nil {
		return Config{}, err
	}

	googleEnabled, err := parseBoolEnv("GOOGLE_OAUTH_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	googleCfg := GoogleOAuthConfig{
		Enabled:       googleEnabled,
		ClientID:      strings.TrimSpace(os.Getenv("GOOGLE_OAUTH_CLIENT_ID")),
		ClientSecret:  strings.TrimSpace(os.Getenv("GOOGLE_OAUTH_CLIENT_SECRET")),
		RedirectURL:   strings.TrimSpace(os.Getenv("GOOGLE_OAUTH_REDIRECT_URL")),
		AllowedDomain: strings.TrimSpace(os.Getenv("GOOGLE_OAUTH_ALLOWED_DOMAIN")),
		PostLoginPath: getenvDefault("GOOGLE_OAUTH_POST_LOGIN_PATH", "/"),
	}
	if googleCfg.Enabled {
		if googleCfg.ClientID == "" {
			return Config{}, fmt.Errorf("missing required environment variable GOOGLE_OAUTH_CLIENT_ID when GOOGLE_OAUTH_ENABLED=true")
		}
		if googleCfg.ClientSecret == "" {
			return Config{}, fmt.Errorf("missing required environment variable GOOGLE_OAUTH_CLIENT_SECRET when GOOGLE_OAUTH_ENABLED=true")
		}
		if googleCfg.RedirectURL == "" {
			return Config{}, fmt.Errorf("missing required environment variable GOOGLE_OAUTH_REDIRECT_URL when GOOGLE_OAUTH_ENABLED=true")
		}
	}

	return Config{
		Environment:       env,
		InitialSetupToken: strings.TrimSpace(os.Getenv("INITIAL_SETUP_TOKEN")),
		HTTP: HTTPConfig{
			Host:            getenvDefault("HTTP_HOST", "0.0.0.0"),
			Port:            port,
			ReadTimeout:     readTimeout,
			WriteTimeout:    writeTimeout,
			ShutdownTimeout: shutdownTimeout,
		},
		Database: DatabaseConfig{
			URL:            dbURL,
			MaxConns:       int32(maxConns),
			MinConns:       int32(minConns),
			ConnectTimeout: connectTimeout,
			RequireTLS:     requireTLS,
		},
		Session: SessionConfig{
			CookieName: getenvDefault("SESSION_COOKIE_NAME", "kony_session"),
			TTL:        sessionTTL,
			Secure:     sessionSecure,
		},
		GoogleOAuth: googleCfg,
		Storage: StorageConfig{
			Endpoint:  strings.TrimSpace(os.Getenv("S3_ENDPOINT")),
			Region:    getenvDefault("S3_REGION", "ap-southeast-1"),
			Bucket:    strings.TrimSpace(os.Getenv("S3_BUCKET")),
			AccessKey: strings.TrimSpace(os.Getenv("S3_ACCESS_KEY")),
			SecretKey: strings.TrimSpace(os.Getenv("S3_SECRET_KEY")),
		},
	}, nil
}

func getenvDefault(key, fallback string) string {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return fallback
	}
	return val
}

func parseIntEnv(key string, fallback int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid integer for %s: %w", key, err)
	}
	return parsed, nil
}

func parseBoolEnv(key string, fallback bool) (bool, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("invalid boolean for %s: %w", key, err)
	}
	return parsed, nil
}

func parseDurationEnv(key string, fallback time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	parsed, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid duration for %s: %w", key, err)
	}
	return parsed, nil
}
