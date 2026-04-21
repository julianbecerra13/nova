package config

import (
	"errors"
	"os"
	"strconv"
)

type Config struct {
	Port            string
	Env             string
	DatabaseURL     string
	AnthropicAPIKey string
	ResendAPIKey    string
	FromEmail       string
	FromName        string
	JWTSecret       string
	WebhookSecret   string
	MaxEmailsHour   int
	MaxEmailsDay    int
}

func Load() (*Config, error) {
	c := &Config{
		Port:            getenv("PORT", "8080"),
		Env:             getenv("ENV", "development"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		AnthropicAPIKey: os.Getenv("ANTHROPIC_API_KEY"),
		ResendAPIKey:    os.Getenv("RESEND_API_KEY"),
		FromEmail:       os.Getenv("FROM_EMAIL"),
		FromName:        getenv("FROM_NAME", "Julian Becerra"),
		JWTSecret:       os.Getenv("JWT_SECRET"),
		WebhookSecret:   os.Getenv("WEBHOOK_SECRET"),
		MaxEmailsHour:   getenvInt("MAX_EMAILS_PER_HOUR", 10),
		MaxEmailsDay:    getenvInt("MAX_EMAILS_PER_DAY", 40),
	}

	if c.DatabaseURL == "" {
		return nil, errors.New("DATABASE_URL is required")
	}
	if c.AnthropicAPIKey == "" {
		return nil, errors.New("ANTHROPIC_API_KEY is required")
	}
	return c, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getenvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
