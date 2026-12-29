package config

import (
	"fmt"
	"os"
)

// Config holds application settings read from the environment.
type Config struct {
	DatabaseURL string
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return nil, fmt.Errorf("DATABASE_URL is not set")
	}
	return &Config{DatabaseURL: dsn}, nil
}
