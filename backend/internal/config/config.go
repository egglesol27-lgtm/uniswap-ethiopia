package config

import (
	"errors"
	"fmt"
	"net/mail"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv           string
	AppPort          int
	DatabaseURL      string
	JWTAccessSecret  string
	JWTRefreshSecret string
	JWTAccessTTL     time.Duration
	JWTRefreshTTL    time.Duration
	SMTPHost         string
	SMTPPort         int
	SMTPUsername     string
	SMTPPassword     string
	SMTPFromEmail    string
	AppPublicURL     string
	SMTPConfigured   bool
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("load environment file: %w", err)
	}

	var cfg Config

	cfg.AppEnv = os.Getenv("APP_ENV")
	if cfg.AppEnv == "" {
		cfg.AppEnv = "development"
	}

	portValue := os.Getenv("APP_PORT")
	if portValue == "" {
		portValue = "8080"
	}

	port, err := strconv.Atoi(portValue)
	if err != nil || port < 1 || port > 65535 {
		return Config{}, errors.New("APP_PORT must be a valid port between 1 and 65535")
	}
	cfg.AppPort = port

	cfg.DatabaseURL, err = required("DATABASE_URL")
	if err != nil {
		return Config{}, err
	}

	cfg.JWTAccessSecret, err = required("JWT_ACCESS_SECRET")
	if err != nil {
		return Config{}, err
	}

	cfg.JWTRefreshSecret, err = required("JWT_REFRESH_SECRET")
	if err != nil {
		return Config{}, err
	}

	if len(cfg.JWTAccessSecret) < 32 {
		return Config{}, errors.New("JWT_ACCESS_SECRET must contain at least 32 characters")
	}

	if len(cfg.JWTRefreshSecret) < 32 {
		return Config{}, errors.New("JWT_REFRESH_SECRET must contain at least 32 characters")
	}

	if cfg.JWTAccessSecret == cfg.JWTRefreshSecret {
		return Config{}, errors.New("access and refresh JWT secrets must be different")
	}

	cfg.JWTAccessTTL, err = parseDuration("JWT_ACCESS_TTL", "15m")
	if err != nil {
		return Config{}, err
	}

	cfg.JWTRefreshTTL, err = parseDuration("JWT_REFRESH_TTL", "168h")
	if err != nil {
		return Config{}, err
	}

	// SMTP is optional until a provider and verified sender are configured.
	cfg.SMTPHost = os.Getenv("SMTP_HOST")
	cfg.SMTPUsername = os.Getenv("SMTP_USERNAME")
	cfg.SMTPPassword = os.Getenv("SMTP_PASSWORD")
	cfg.SMTPFromEmail = os.Getenv("SMTP_FROM_EMAIL")
	cfg.AppPublicURL = os.Getenv("APP_PUBLIC_URL")

	smtpPortValue := os.Getenv("SMTP_PORT")
	if smtpPortValue == "" {
		smtpPortValue = "587"
	}
	cfg.SMTPPort, err = strconv.Atoi(smtpPortValue)
	if err != nil || cfg.SMTPPort < 1 || cfg.SMTPPort > 65535 {
		return Config{}, errors.New("SMTP_PORT must be a valid port between 1 and 65535")
	}

	smtpValues := []string{cfg.SMTPHost, cfg.SMTPUsername, cfg.SMTPPassword, cfg.SMTPFromEmail, cfg.AppPublicURL}
	configuredCount := 0
	for _, value := range smtpValues {
		if value != "" {
			configuredCount++
		}
	}
	if configuredCount != 0 && configuredCount != len(smtpValues) {
		return Config{}, errors.New("SMTP_HOST, SMTP_USERNAME, SMTP_PASSWORD, SMTP_FROM_EMAIL, and APP_PUBLIC_URL must all be configured together")
	}
	if configuredCount == len(smtpValues) {
		parsedEmail, parseErr := mail.ParseAddress(cfg.SMTPFromEmail)
		if parseErr != nil || parsedEmail.Address != cfg.SMTPFromEmail {
			return Config{}, errors.New("SMTP_FROM_EMAIL must be a valid email address")
		}
		cfg.SMTPConfigured = true
	}
	return cfg, nil
}

func required(key string) (string, error) {
	value := os.Getenv(key)
	if value == "" {
		return "", fmt.Errorf("required environment variable %s is missing", key)
	}
	return value, nil
}

func parseDuration(key, fallback string) (time.Duration, error) {
	value := os.Getenv(key)
	if value == "" {
		value = fallback
	}

	duration, err := time.ParseDuration(value)
	if err != nil || duration <= 0 {
		return 0, fmt.Errorf("%s must be a valid positive duration", key)
	}

	return duration, nil
}
