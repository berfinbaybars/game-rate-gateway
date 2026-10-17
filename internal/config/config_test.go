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
