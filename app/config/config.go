// Package config loads process configuration from the environment.
package config

import (
	"fmt"
	"os"
)

// Config is the runtime configuration for the API process.
type Config struct {
	MongoURI  string
	Port      string
	JWTSecret string
}

// Load reads configuration from the environment.
// PORT defaults to 8080. MONGODB_URI and JWT_SECRET are required.
func Load() (Config, error) {
	cfg := Config{
		MongoURI:  os.Getenv("MONGODB_URI"),
		Port:      os.Getenv("PORT"),
		JWTSecret: os.Getenv("JWT_SECRET"),
	}
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	if cfg.MongoURI == "" {
		return Config{}, fmt.Errorf("MONGODB_URI is required")
	}
	if cfg.JWTSecret == "" {
		return Config{}, fmt.Errorf("JWT_SECRET is required")
	}
	return cfg, nil
}
