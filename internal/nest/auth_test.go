package nest

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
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
		user := map[string]any{"id": 812, "username": "reviewer", "email": "user@example.com"}
		switch r.URL.Path {
		case "/users":
			var input map[string]any
			if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
				t.Fatal(err)
			}
			if input["email"] != "user@example.com" || input["password"] != "password123" || input["username"] == "" {
				t.Errorf("unexpected signup payload: %v", input)
			}
			_ = json.NewEncoder(w).Encode(user)
		case "/auth/login":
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
	user, token, err := service.Signup(context.Background(), "USER@example.com", "password123")
	if err != nil {
		t.Fatal(err)
	}
	if user.ID != "812" {
		t.Fatalf("wrong persistent ID: %s", user.ID)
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
	if me, ok := restarted.UserByID(context.Background(), "812"); !ok || me.ID != "812" {
		t.Fatal("persistent me lookup failed")
	}
	if len(paths) != 3 {
		t.Errorf("unexpected requests: %v", paths)
	}
}
