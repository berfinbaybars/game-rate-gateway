package config

import (
	"bufio"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"game-rate-gateway/internal/auth"
	"game-rate-gateway/internal/services"
)

type Config struct {
	Port               string
	CORSAllowedOrigins []string
	JWT                auth.JWTConfig
	Services           map[services.Name]services.Config
}

func Load() Config {
	loadEnvFile(".env")

	return Config{
		Port:               getEnv("PORT", "8080"),
		CORSAllowedOrigins: getCSVEnv("CORS_ALLOWED_ORIGINS", "http://localhost:3000,http://localhost:5173"),
		JWT: auth.JWTConfig{
			Secret: getEnv("JWT_SECRET", "dev-secret-change-me"),
			Issuer: getEnv("JWT_ISSUER", "game-rate-gateway"),
			TTL:    getDurationEnv("JWT_TTL", 24*time.Hour),
		},
		Services: map[services.Name]services.Config{
			services.GameService: {
				BaseURL:      getEnv("GAME_SERVICE_BASE_URL", getEnv("NEST_BASE_URL", "http://localhost:3000/api/v1")),
				SharedSecret: getEnv("GAME_SERVICE_SHARED_SECRET", getEnv("NEST_SHARED_SECRET", "dev-shared-secret")),
				SecretHeader: getEnv("GAME_SERVICE_SECRET_HEADER", "x-secret-gr8"),
			},
			services.GameLanguageService: {
				BaseURL:      getEnv("GAME_LANGUAGE_SERVICE_BASE_URL", "http://localhost:3001"),
				SharedSecret: getEnv("GAME_LANGUAGE_SERVICE_SHARED_SECRET", getEnv("NEST_SHARED_SECRET", "dev-shared-secret")),
				SecretHeader: getEnv("GAME_LANGUAGE_SERVICE_SECRET_HEADER", "x-secret"),
			},
		},
	}
}

func loadEnvFile(path string) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	for key, value := range parseEnv(file) {
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, value)
		}
	}
}

func parseEnv(reader io.Reader) map[string]string {
	values := make(map[string]string)
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		key, value, ok := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if !ok || key == "" {
			continue
		}

		value = strings.TrimSpace(value)
		if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'')) {
			if unquoted, err := strconv.Unquote(value); err == nil {
				value = unquoted
			} else if value[0] == '\'' {
				value = value[1 : len(value)-1]
			}
		}

		values[key] = value
	}
	return values
}

func getCSVEnv(key, fallback string) []string {
	value := getEnv(key, fallback)
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getDurationEnv(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}
