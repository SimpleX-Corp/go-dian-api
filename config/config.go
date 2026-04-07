// Package config handles configuration loading from environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds the application configuration.
type Config struct {
	// Server settings
	Address      string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration

	// DIAN settings
	CertPath string
	CertPass string
	Env      string // "hab", "habilitacion", "prod", "produccion"

	// Optional: Multi-tenant mode
	MultiTenant bool
	DBPath      string // SQLite path for tenant storage

	// Optional: API Key authentication
	APIKey string

	// Optional: CORS
	CORSOrigins []string
}

// IsProduction returns true if configured for production environment.
func (c *Config) IsProduction() bool {
	switch c.Env {
	case "prod", "produccion", "production":
		return true
	default:
		return false
	}
}

// EnvironmentName returns the normalized environment name.
func (c *Config) EnvironmentName() string {
	if c.IsProduction() {
		return "produccion"
	}
	return "habilitacion"
}

// Load loads configuration from environment variables.
func Load() (*Config, error) {
	cfg := &Config{
		Address:      getEnv("ADDRESS", ":8080"),
		ReadTimeout:  getDuration("READ_TIMEOUT", 30*time.Second),
		WriteTimeout: getDuration("WRITE_TIMEOUT", 60*time.Second),
		CertPath:     getEnv("CERT_PATH", ""),
		CertPass:     getEnv("CERT_PASS", ""),
		Env:          getEnv("DIAN_ENV", "hab"),
		MultiTenant:  getBool("MULTI_TENANT", false),
		DBPath:       getEnv("DB_PATH", "dian.db"),
		APIKey:       getEnv("API_KEY", ""),
		CORSOrigins:  []string{getEnv("CORS_ORIGINS", "*")},
	}

	// Validate
	if !cfg.MultiTenant {
		if cfg.CertPath == "" {
			return nil, fmt.Errorf("CERT_PATH is required (or enable MULTI_TENANT mode)")
		}
		if cfg.CertPass == "" {
			return nil, fmt.Errorf("CERT_PASS is required")
		}
	}

	return cfg, nil
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

func getDuration(key string, defaultVal time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return defaultVal
}

func getBool(key string, defaultVal bool) bool {
	if v := os.Getenv(key); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return defaultVal
}
