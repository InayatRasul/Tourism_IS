// Package config loads application configuration from environment variables.
package config

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"os"
	"strings"
	"time"
)

// Config holds all runtime configuration for the API.
type Config struct {
	AppEnv      string
	HTTPPort    string
	DatabaseURL string
	JWTSecret   string
	JWTTTL      time.Duration
	DBTimeout   time.Duration
	CORSOrigins []string
	TOTPEncKey  []byte // 32-byte AES key that encrypts 2FA secrets at rest
	TOTPIssuer  string // name shown in the authenticator app
}

// IsDev reports whether the app runs in development mode (enables seeding).
func (c Config) IsDev() bool { return c.AppEnv == "dev" }

// Load reads configuration from the environment, applying defaults.
func Load() (Config, error) {
	c := Config{
		AppEnv:      getenv("APP_ENV", "dev"),
		HTTPPort:    getenv("HTTP_PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		CORSOrigins: splitCSV(getenv("CORS_ORIGINS", "http://localhost:5173")),
		TOTPIssuer:  getenv("TOTP_ISSUER", "Tourism IS"),
	}
	var err error
	if c.JWTTTL, err = time.ParseDuration(getenv("JWT_TTL", "24h")); err != nil {
		return c, fmt.Errorf("JWT_TTL: %w", err)
	}
	if c.DBTimeout, err = time.ParseDuration(getenv("DB_TIMEOUT", "2s")); err != nil {
		return c, fmt.Errorf("DB_TIMEOUT: %w", err)
	}
	if c.DatabaseURL == "" {
		return c, fmt.Errorf("DATABASE_URL is required")
	}
	if c.JWTSecret == "" {
		return c, fmt.Errorf("JWT_SECRET is required")
	}
	if !c.IsDev() {
		// Outside development the secrets must be real, not the sample values.
		if len(c.JWTSecret) < 32 || strings.HasPrefix(strings.ToLower(c.JWTSecret), "change-me") {
			return c, fmt.Errorf("JWT_SECRET must be at least 32 random characters when APP_ENV is not dev")
		}
		if os.Getenv("TOTP_ENC_KEY") == "" {
			return c, fmt.Errorf("TOTP_ENC_KEY is required when APP_ENV is not dev (generate with: openssl rand -base64 32)")
		}
	}
	if raw := os.Getenv("TOTP_ENC_KEY"); raw != "" {
		key, err := base64.StdEncoding.DecodeString(raw)
		if err != nil || len(key) != 32 {
			return c, fmt.Errorf("TOTP_ENC_KEY must be base64 of exactly 32 bytes")
		}
		c.TOTPEncKey = key
	} else {
		// Dev convenience only: derive a stable key so `docker compose up` works with no extra setup.
		sum := sha256.Sum256([]byte("tis-totp-dev-key|" + c.JWTSecret))
		c.TOTPEncKey = sum[:]
	}
	return c, nil
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func splitCSV(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
