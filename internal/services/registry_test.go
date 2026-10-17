package services

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"testing"

	"game-rate-gateway/internal/auth"
)

func TestClientDoBuildsRequestAndForwardsIdentity(t *testing.T) {
	t.Parallel()

	registry := NewRegistry(map[Name]Config{
		GameService: {
			BaseURL:      "http://game-service/api/v1",
			SharedSecret: "shared",
			SecretHeader: "x-secret-gr8",
		},
	})
	registry.httpClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.RequestURI() != "/api/v1/games?page=2" {
			t.Errorf("unexpected request URI: %s", r.URL.RequestURI())
		}
		if got := r.Header.Get("x-secret-gr8"); got != "shared" {
			t.Errorf("unexpected shared secret: %q", got)
		}
		if got := r.Header.Get("user-id"); got != "42" {
			t.Errorf("unexpected user id: %q", got)
		}
		if got := r.Header.Get("role"); got != "ADMIN" {
			t.Errorf("unexpected role: %q", got)
		}
		return jsonResponse(http.StatusOK, `{"total":0}`), nil
	})}
	client, err := registry.Service(GameService)
	if err != nil {
		t.Fatal(err)
	}

	var response struct {
		Total int `json:"total"`
	}
	err = client.Do(context.Background(), http.MethodGet, "/games?page=2", &Identity{
		UserID: "42",
		Role:   auth.RoleAdmin,
	}, nil, &response)
	if err != nil {
		t.Fatal(err)
	}
}

func TestClientDoReturnsNestValidationMessage(t *testing.T) {
	t.Parallel()

	registry := NewRegistry(map[Name]Config{GameService: {BaseURL: "http://game-service"}})
	registry.httpClient = &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusBadRequest, `{"statusCode":400,"message":["page must not be less than 1","limit must not be greater than 100"],"error":"Bad Request"}`), nil
	})}
	client, err := registry.Service(GameService)
	if err != nil {
		t.Fatal(err)
	}

	err = client.Do(context.Background(), http.MethodGet, "/games", nil, nil, nil)
	var serviceErr *Error
	if !errors.As(err, &serviceErr) {
		t.Fatalf("expected service error, got %T: %v", err, err)
	}
	if serviceErr.StatusCode != http.StatusBadRequest {
		t.Fatalf("unexpected status: %d", serviceErr.StatusCode)
	}
	want := "page must not be less than 1; limit must not be greater than 100"
	if serviceErr.Message != want {
		t.Fatalf("unexpected message: %q", serviceErr.Message)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func jsonResponse(statusCode int, body string) *http.Response {
	return &http.Response{
		StatusCode: statusCode,
		Status:     http.StatusText(statusCode),
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(bytes.NewBufferString(body)),
	}
}
