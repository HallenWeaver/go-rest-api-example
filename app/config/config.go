package config

import (
	"fmt"
	"os"
)

// AdminAccount is the optional bootstrap admin. All three fields are set, or all three are empty.
type AdminAccount struct {
	Username string
	Password string
	Email    string
}

// Config is the runtime configuration for the API process.
type Config struct {
	MongoURI  string
	Port      string
	JWTSecret string
	Admin     AdminAccount
}

// Load reads configuration from the environment.
// PORT defaults to 8080. MONGODB_URI and JWT_SECRET are required.
// ADMIN_USERNAME, ADMIN_PASSWORD, and ADMIN_EMAIL must all be set or all be empty.
func Load() (Config, error) {
	cfg := Config{
		MongoURI:  os.Getenv("MONGODB_URI"),
		Port:      os.Getenv("PORT"),
		JWTSecret: os.Getenv("JWT_SECRET"),
		Admin: AdminAccount{
			Username: os.Getenv("ADMIN_USERNAME"),
			Password: os.Getenv("ADMIN_PASSWORD"),
			Email:    os.Getenv("ADMIN_EMAIL"),
		},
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
	adminFields := 0
	for _, value := range []string{cfg.Admin.Username, cfg.Admin.Password, cfg.Admin.Email} {
		if value != "" {
			adminFields++
		}
	}
	if adminFields != 0 && adminFields != 3 {
		return Config{}, fmt.Errorf("ADMIN_USERNAME, ADMIN_PASSWORD, and ADMIN_EMAIL must all be set or all be empty")
	}
	return cfg, nil
}
