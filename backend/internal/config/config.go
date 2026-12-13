package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"

	"github.com/joho/godotenv"
)

// Config contains the settings needed to start the HTTP server.
type Config struct {
	Host                string
	Port                string
	DatabaseURL         string
	TelegramClientID    string
	TelegramRedirectURL string
	TelegramRelayURL    string
	TelegramRelaySecret string
	SessionSecret       string
	SMTPHost            string
	SMTPPort            string
	SMTPUsername        string
	SMTPPassword        string
	SMTPFrom            string
	SMTPLocalIP         string
	CloudflareAccountID string
	CloudflareAPIToken  string
}

// Load reads the optional .env file, then uses the resulting environment.
// Values already set in the process take precedence over values in .env.
func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("read .env: %w", err)
	}

	cfg := Config{
		Host:                os.Getenv("HOST"),
		Port:                os.Getenv("PORT"),
		DatabaseURL:         os.Getenv("DATABASE_URL"),
		TelegramClientID:    os.Getenv("TELEGRAM_CLIENT_ID"),
		TelegramRedirectURL: os.Getenv("TELEGRAM_REDIRECT_URL"),
		TelegramRelayURL:    os.Getenv("TELEGRAM_RELAY_URL"),
		TelegramRelaySecret: os.Getenv("TELEGRAM_RELAY_SECRET"),
		SessionSecret:       os.Getenv("SESSION_SECRET"),
		SMTPHost:            os.Getenv("SMTP_HOST"),
		SMTPPort:            os.Getenv("SMTP_PORT"),
		SMTPUsername:        os.Getenv("SMTP_USERNAME"),
		SMTPPassword:        os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:            os.Getenv("SMTP_FROM"),
		SMTPLocalIP:         os.Getenv("SMTP_LOCAL_IP"),
		CloudflareAccountID: os.Getenv("CLOUDFLARE_ACCOUNT_ID"),
		CloudflareAPIToken:  os.Getenv("CLOUDFLARE_API_TOKEN"),
	}
	if cfg.Host == "" {
		cfg.Host = "127.0.0.1"
	}
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if cfg.TelegramClientID == "" || cfg.TelegramRedirectURL == "" {
		return Config{}, errors.New("TELEGRAM_CLIENT_ID and TELEGRAM_REDIRECT_URL are required")
	}
	if cfg.TelegramRelayURL == "" {
		return Config{}, errors.New("TELEGRAM_RELAY_URL is required")
	}
	relay, err := url.ParseRequestURI(cfg.TelegramRelayURL)
	if err != nil || relay.Scheme != "https" || relay.Host == "" || relay.User != nil || relay.RawQuery != "" || relay.Fragment != "" || (relay.Path != "" && relay.Path != "/") {
		return Config{}, errors.New("TELEGRAM_RELAY_URL must be an absolute HTTPS origin without a path")
	}
	if len(cfg.TelegramRelaySecret) < 32 {
		return Config{}, errors.New("TELEGRAM_RELAY_SECRET must contain at least 32 characters")
	}
	if len(cfg.SessionSecret) < 32 {
		return Config{}, errors.New("SESSION_SECRET must contain at least 32 characters")
	}
	redirect, err := url.ParseRequestURI(cfg.TelegramRedirectURL)
	if err != nil || redirect.Scheme != "https" || redirect.Host == "" || redirect.User != nil || redirect.Fragment != "" {
		return Config{}, errors.New("TELEGRAM_REDIRECT_URL must be an absolute HTTPS URL")
	}
	return cfg, nil
}

func (c Config) SMTPConfigured() bool {
	return c.SMTPHost != "" || c.SMTPPort != "" || c.SMTPUsername != "" || c.SMTPPassword != "" || c.SMTPFrom != ""
}

func (c Config) Address() string {
	return net.JoinHostPort(c.Host, c.Port)
}
