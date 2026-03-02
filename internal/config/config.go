// Package config handles application configuration
package config

import (
	"os"
)

// Config holds application configuration
type Config struct {
	Port   string // Server port
	DBPath string // SQLite database path
}

// Load reads configuration from environment variables with defaults
func Load() *Config {
	cfg := &Config{
		Port:   "8080",
		DBPath: "/data/forge.db",
	}

	if port := os.Getenv("PORT"); port != "" {
		cfg.Port = port
	}

	if dbPath := os.Getenv("DB_PATH"); dbPath != "" {
		cfg.DBPath = dbPath
	}

	return cfg
}
