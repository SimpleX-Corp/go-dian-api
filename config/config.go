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

	// Mode: SP (Software Propio) or PT (Proveedor Tecnológico)
	// SP: Single certificate for everything
	// PT: PT cert for WS-Security, client certs for XAdES
	Mode string

	// PT Mode only: PT certificate (for WS-Security signing)
	PTCertPath string
	PTCertPass string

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
		Mode:         getEnv("DIAN_MODE", "SP"),
		PTCertPath:   getEnv("PT_CERT_PATH", ""),
		PTCertPass:   getEnv("PT_CERT_PASS", ""),
		MultiTenant:  getBool("MULTI_TENANT", false),
		DBPath:       getEnv("DB_PATH", "dian.db"),
		APIKey:       getEnv("API_KEY", ""),
		CORSOrigins:  []string{getEnv("CORS_ORIGINS", "*")},
	}

	// Validate
	if !cfg.MultiTenant {
		if cfg.IsPTMode() {
			// PT mode requires both PT and client certificates
			if cfg.PTCertPath == "" {
				return nil, fmt.Errorf("PT_CERT_PATH is required in PT mode")
			}
			if cfg.PTCertPass == "" {
				return nil, fmt.Errorf("PT_CERT_PASS is required in PT mode")
			}
			if cfg.CertPath == "" {
				return nil, fmt.Errorf("CERT_PATH (client cert) is required in PT mode")
			}
			if cfg.CertPass == "" {
				return nil, fmt.Errorf("CERT_PASS (client cert) is required in PT mode")
			}
		} else {
			// SP mode requires single certificate
			if cfg.CertPath == "" {
				return nil, fmt.Errorf("CERT_PATH is required (or enable MULTI_TENANT mode)")
			}
			if cfg.CertPass == "" {
				return nil, fmt.Errorf("CERT_PASS is required")
			}
		}
	}

	return cfg, nil
}

// IsPTMode returns true if configured as Proveedor Tecnológico.
func (c *Config) IsPTMode() bool {
	return c.Mode == "PT" || c.Mode == "pt"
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
