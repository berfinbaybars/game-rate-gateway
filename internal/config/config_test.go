package config

import (
	"strings"
	"testing"
)

func TestParseEnv(t *testing.T) {
	t.Parallel()

	values := parseEnv(strings.NewReader(`
# comment
PORT=8078
export JWT_ISSUER="game-rate-gateway"
CORS_ALLOWED_ORIGINS='http://localhost:3000,http://localhost:5173'
INVALID_LINE
`))

	if values["PORT"] != "8078" {
		t.Fatalf("unexpected port: %q", values["PORT"])
	}
	if values["JWT_ISSUER"] != "game-rate-gateway" {
		t.Fatalf("unexpected issuer: %q", values["JWT_ISSUER"])
	}
	if values["CORS_ALLOWED_ORIGINS"] != "http://localhost:3000,http://localhost:5173" {
		t.Fatalf("unexpected origins: %q", values["CORS_ALLOWED_ORIGINS"])
	}
	if _, exists := values["INVALID_LINE"]; exists {
		t.Fatal("invalid lines must be ignored")
	}
}

func TestLoadSecretPolicy(t *testing.T) {
	for _, key := range []string{"JWT_SECRET", "GAME_SERVICE_SHARED_SECRET", "NEST_SHARED_SECRET", "GAME_LANGUAGE_SERVICE_SHARED_SECRET"} {
		t.Setenv(key, "")
	}
	long := strings.Repeat("s", 32)

	t.Setenv("APP_ENV", "development")
	cfg, err := Load()
	if err != nil || cfg.JWT.Secret == "" || !cfg.IsDevelopment() {
		t.Fatalf("development should fall back to dev secrets: %v %+v", err, cfg.JWT)
	}

	t.Setenv("APP_ENV", "production")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "JWT_SECRET is not set") {
		t.Fatalf("expected missing JWT secret error, got %v", err)
	}

	t.Setenv("JWT_SECRET", "change-me-in-dev")
	t.Setenv("GAME_SERVICE_SHARED_SECRET", "short")
	_, err = Load()
	if err == nil || !strings.Contains(err.Error(), "placeholder") || !strings.Contains(err.Error(), "at least 32") {
		t.Fatalf("expected placeholder and length errors, got %v", err)
	}

	t.Setenv("JWT_SECRET", long)
	t.Setenv("GAME_SERVICE_SHARED_SECRET", long+"x")
	cfg, err = Load()
	if err != nil || cfg.IsDevelopment() {
		t.Fatalf("expected valid production config: %v", err)
	}
}
