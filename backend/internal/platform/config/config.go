package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	AppEnv      string
	HTTP        HTTPConfig
	DatabaseURL string
	Logto       LogtoConfig
	Auth        AuthConfig
	LogLevel    string
}

type HTTPConfig struct {
	Host               string
	Port               string
	CORSAllowedOrigins []string
}

func (c HTTPConfig) Addr() string {
	return c.Host + ":" + c.Port
}

type LogtoConfig struct {
	Issuer   string
	Audience string
}

type AuthConfig struct {
	Disabled bool
}

func Load() (Config, error) {
	appEnv := getEnv("APP_ENV", "local")
	cfg := Config{
		AppEnv: appEnv,
		HTTP: HTTPConfig{
			Host:               getEnv("HTTP_HOST", "0.0.0.0"),
			Port:               getEnv("HTTP_PORT", "8080"),
			CORSAllowedOrigins: splitCSV(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")),
		},
		DatabaseURL: os.Getenv("DATABASE_URL"),
		Logto: LogtoConfig{
			Issuer:   strings.TrimRight(os.Getenv("LOGTO_ISSUER"), "/"),
			Audience: os.Getenv("LOGTO_AUDIENCE"),
		},
		Auth: AuthConfig{
			Disabled: getBoolEnv("AUTH_DISABLED", appEnv == "local"),
		},
		LogLevel: getEnv("LOG_LEVEL", "info"),
	}

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if !cfg.Auth.Disabled && cfg.Logto.Issuer == "" {
		return Config{}, errors.New("LOGTO_ISSUER is required")
	}
	if !cfg.Auth.Disabled && cfg.Logto.Audience == "" {
		return Config{}, errors.New("LOGTO_AUDIENCE is required")
	}
	if cfg.HTTP.Port == "" {
		return Config{}, fmt.Errorf("HTTP_PORT is required")
	}

	return cfg, nil
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getBoolEnv(key string, fallback bool) bool {
	value := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	switch value {
	case "":
		return fallback
	case "1", "true", "yes", "y", "on":
		return true
	case "0", "false", "no", "n", "off":
		return false
	default:
		return fallback
	}
}

func splitCSV(value string) []string {
	values := strings.Split(value, ",")
	result := make([]string, 0, len(values))
	for _, item := range values {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
