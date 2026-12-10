package nest

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"game-rate-gateway/internal/auth"
	"game-rate-gateway/internal/services"
)

func TestPersistentAuthenticationIdentity(t *testing.T) {
	paths := []string{}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		if r.Header.Get("x-secret-gr8") != "test-secret" {
			t.Error("missing backend secret")
		}
		w.Header().Set("Content-Type", "application/json")
		user := map[string]any{"id": 812, "username": "reviewer", "email": "user@example.com", "role": "ADMIN", "token_version": 3}
		switch r.URL.Path {
		case "/users":
			var input map[string]any
			if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
				t.Fatal(err)
			}
			if input["email"] != "user@example.com" || input["password"] != "password123" || input["username"] != "reviewer" {
				t.Errorf("unexpected signup payload: %v", input)
			}
			_ = json.NewEncoder(w).Encode(user)
		case "/auth/verify":
			var input map[string]any
			if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
				t.Fatal(err)
			}
			if input["email"] != "user@example.com" || input["password"] != "password123" {
				t.Error(input)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"user": user})
		case "/users/812":
			_ = json.NewEncoder(w).Encode(user)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	defer upstream.Close()
	registry := services.NewRegistry(map[services.Name]services.Config{
		services.GameService:         {BaseURL: upstream.URL, SharedSecret: "test-secret", SecretHeader: "x-secret-gr8"},
		services.GameLanguageService: {BaseURL: upstream.URL},
	})
	client, err := NewClient(registry)
	if err != nil {
		t.Fatal(err)
	}
	cfg := auth.JWTConfig{Secret: "secret", Issuer: "test", TTL: time.Hour}
	service := auth.NewService(cfg, client)
	user, token, err := service.Signup(context.Background(), "USER@example.com", "password123", " reviewer ")
	if err != nil {
		t.Fatal(err)
	}
	if user.ID != "812" || user.Username != "reviewer" {
		t.Fatalf("wrong persistent identity: %+v", user)
	}
	claims, err := service.ValidateToken(token)
	if err != nil || claims.UserID != "812" {
		t.Fatalf("wrong token claims: %v %v", claims, err)
	}
	// A fresh auth service has no memory of signup, but can still log in using the database.
	restarted := auth.NewService(cfg, client)
	user, _, err = restarted.Login(context.Background(), "user@example.com", "password123")
	if err != nil || user.ID != "812" {
		t.Fatalf("login after restart: %v %v", user, err)
	}
	if user.Role != auth.RoleAdmin || user.TokenVersion != 3 {
		t.Fatalf("role and token version must come from the backend: %+v", user)
	}
	// A third instance with an empty cache resolves the token through the backend.
	fresh := auth.NewService(cfg, client)
	me, err := fresh.Authenticate(context.Background(), token)
	if err != nil || me.ID != "812" || me.Role != auth.RoleAdmin {
		t.Fatalf("persistent token lookup failed: %+v %v", me, err)
	}
	if len(paths) != 3 {
		t.Errorf("unexpected requests: %v", paths)
	}
}

func TestSignupValidatesUsernameLocally(t *testing.T) {
	service := auth.NewService(auth.JWTConfig{Secret: "secret", Issuer: "test", TTL: time.Hour}, nil)
	for _, username := range []string{"", "ab", "has space", "dash-name", strings.Repeat("x", 51)} {
		if _, _, err := service.Signup(context.Background(), "a@example.com", "password123", username); !errors.Is(err, auth.ErrInvalidUsername) {
			t.Errorf("%q: expected ErrInvalidUsername, got %v", username, err)
		}
	}
}

func TestAuthErrorMapping(t *testing.T) {
	status := http.StatusConflict
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"message":"email must be an email"}`))
	}))
	defer upstream.Close()
	registry := services.NewRegistry(map[services.Name]services.Config{
		services.GameService:         {BaseURL: upstream.URL},
		services.GameLanguageService: {BaseURL: upstream.URL},
	})
	client, err := NewClient(registry)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	if _, err := client.CreateAuthUser(ctx, "a@example.com", "password123", "player"); !errors.Is(err, auth.ErrUserExists) {
		t.Fatalf("409 should map to ErrUserExists, got %v", err)
	}
	status = http.StatusBadRequest
	if _, err := client.CreateAuthUser(ctx, "bad", "password123", "player"); errors.Is(err, auth.ErrUserExists) || !services.IsStatusCode(err, http.StatusBadRequest) {
		t.Fatalf("400 must keep the validation error, got %v", err)
	}
	status = http.StatusUnauthorized
	if _, err := client.AuthenticateUser(ctx, "a@example.com", "wrong"); !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Fatalf("401 should map to ErrInvalidCredentials, got %v", err)
	}
	status = http.StatusNotFound
	if _, err := client.AuthUserByID(ctx, "9"); !errors.Is(err, auth.ErrUserNotFound) {
		t.Fatalf("404 should map to ErrUserNotFound, got %v", err)
	}
	status = http.StatusBadGateway
	if _, err := client.AuthUserByID(ctx, "9"); err == nil || errors.Is(err, auth.ErrUserNotFound) {
		t.Fatalf("5xx must surface as an upstream error, got %v", err)
	}
}
