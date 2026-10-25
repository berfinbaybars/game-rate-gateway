package config

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"game-rate-gateway/internal/auth"
	"game-rate-gateway/internal/services"
)

type Config struct {
	AppEnv             string
	Port               string
	CORSAllowedOrigins []string
	JWT                auth.JWTConfig
	Services           map[services.Name]services.Config
	// MaxQueryComplexity caps the cost of a single GraphQL operation.
	MaxQueryComplexity int
}

// IsDevelopment enables dev-only conveniences: Playground, introspection and
// fallback secrets.
func (c Config) IsDevelopment() bool {
	return c.AppEnv == "development"
}

const (
	devJWTSecret    = "dev-secret-change-me"
	devSharedSecret = "dev-shared-secret"
	minSecretLength = 32
)

// Placeholder values shipped in .env.example; they are never accepted outside development.
var placeholderSecrets = map[string]bool{
	devJWTSecret:                 true,
	devSharedSecret:              true,
	"change-me-in-dev":           true,
	"replace-with-shared-secret": true,
}

// Load reads configuration from the environment (and .env). Outside development it
// refuses to start with missing, placeholder or short secrets.
func Load() (Config, error) {
	loadEnvFile(".env")

	cfg := Config{
		AppEnv:             strings.ToLower(getEnv("APP_ENV", "development")),
		Port:               getEnv("PORT", "8080"),
		CORSAllowedOrigins: getCSVEnv("CORS_ALLOWED_ORIGINS", "http://localhost:3000,http://localhost:5173"),
		JWT: auth.JWTConfig{
			Secret:       os.Getenv("JWT_SECRET"),
			Issuer:       getEnv("JWT_ISSUER", "game-rate-gateway"),
			TTL:          getDurationEnv("JWT_TTL", 24*time.Hour),
			UserCacheTTL: getDurationEnv("AUTH_USER_CACHE_TTL", 30*time.Second),
		},
		Services: map[services.Name]services.Config{
			services.GameService: {
				BaseURL:      getEnv("GAME_SERVICE_BASE_URL", getEnv("NEST_BASE_URL", "http://localhost:3000/api/v1")),
				SharedSecret: getEnv("GAME_SERVICE_SHARED_SECRET", os.Getenv("NEST_SHARED_SECRET")),
				SecretHeader: getEnv("GAME_SERVICE_SECRET_HEADER", "x-secret-gr8"),
			},
			services.GameLanguageService: {
				BaseURL:      getEnv("GAME_LANGUAGE_SERVICE_BASE_URL", "http://localhost:3001"),
				SharedSecret: getEnv("GAME_LANGUAGE_SERVICE_SHARED_SECRET", os.Getenv("NEST_SHARED_SECRET")),
				SecretHeader: getEnv("GAME_LANGUAGE_SERVICE_SECRET_HEADER", "x-secret"),
			},
		},
		MaxQueryComplexity: getIntEnv("GRAPHQL_MAX_COMPLEXITY", 500),
	}
	return cfg, cfg.applySecretPolicy()
}

func (c *Config) applySecretPolicy() error {
	if c.IsDevelopment() {
		if c.JWT.Secret == "" {
			c.JWT.Secret = devJWTSecret
		}
		for name, svc := range c.Services {
			if svc.SharedSecret == "" {
				svc.SharedSecret = devSharedSecret
				c.Services[name] = svc
			}
		}
		return nil
	}

	var problems []string
	if err := checkSecret("JWT_SECRET", c.JWT.Secret); err != "" {
		problems = append(problems, err)
	}
	// The game service is required; other services are validated once they are used.
	if err := checkSecret("GAME_SERVICE_SHARED_SECRET", c.Services[services.GameService].SharedSecret); err != "" {
		problems = append(problems, err)
	}
	if len(problems) > 0 {
		return fmt.Errorf("refusing to start with APP_ENV=%s: %s", c.AppEnv, strings.Join(problems, "; "))
	}
	return nil
}

func checkSecret(name, value string) string {
	switch {
	case value == "":
		return name + " is not set"
	case placeholderSecrets[value]:
		return name + " still has a placeholder value"
	case len(value) < minSecretLength:
		return fmt.Sprintf("%s must be at least %d characters", name, minSecretLength)
	}
	return ""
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

func getIntEnv(key string, fallback int) int {
	value, err := strconv.Atoi(os.Getenv(key))
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}
