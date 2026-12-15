package config

import "testing"

func TestLoadRequiresMongoAndSecret(t *testing.T) {
	t.Setenv("MONGODB_URI", "")
	t.Setenv("JWT_SECRET", "")
	t.Setenv("PORT", "")
	t.Setenv("ADMIN_USERNAME", "")
	t.Setenv("ADMIN_PASSWORD", "")
	t.Setenv("ADMIN_EMAIL", "")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadDefaultsPort(t *testing.T) {
	t.Setenv("MONGODB_URI", "mongodb://localhost:27017")
	t.Setenv("JWT_SECRET", "local-dev-jwt-secret-change-me")
	t.Setenv("PORT", "")
	t.Setenv("ADMIN_USERNAME", "")
	t.Setenv("ADMIN_PASSWORD", "")
	t.Setenv("ADMIN_EMAIL", "")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "8080" {
		t.Fatalf("port = %q", cfg.Port)
	}
}

func TestLoadRejectsPartialAdminConfig(t *testing.T) {
	t.Setenv("MONGODB_URI", "mongodb://localhost:27017")
	t.Setenv("JWT_SECRET", "local-dev-jwt-secret-change-me")
	t.Setenv("PORT", "")
	t.Setenv("ADMIN_USERNAME", "local-admin")
	t.Setenv("ADMIN_PASSWORD", "")
	t.Setenv("ADMIN_EMAIL", "")

	_, err := Load()
	if err == nil {
		t.Fatal("Load() error = nil, want partial admin configuration rejected")
	}
}

func TestLoadReadsCompleteAdminConfig(t *testing.T) {
	t.Setenv("MONGODB_URI", "mongodb://localhost:27017")
	t.Setenv("JWT_SECRET", "local-dev-jwt-secret-change-me")
	t.Setenv("PORT", "")
	t.Setenv("ADMIN_USERNAME", "local-admin")
	t.Setenv("ADMIN_PASSWORD", "local-admin-password")
	t.Setenv("ADMIN_EMAIL", "local-admin@localhost")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Admin.Username != "local-admin" || cfg.Admin.Password != "local-admin-password" || cfg.Admin.Email != "local-admin@localhost" {
		t.Fatalf("admin = %+v", cfg.Admin)
	}
}
