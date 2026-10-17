package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"game-rate-gateway/internal/auth"
)

const (
	GameService         Name = "game-service"
	GameLanguageService Name = "game-language-service"
)

type Name string

type Config struct {
	BaseURL      string
	SharedSecret string
	SecretHeader string
}

type Identity struct {
	UserID string
	Role   auth.Role
}

type Registry struct {
	services   map[Name]Config
	httpClient *http.Client
}

func NewRegistry(configs map[Name]Config) *Registry {
	return &Registry{
		services: configs,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (r *Registry) Service(name Name) (*Client, error) {
	cfg, ok := r.services[name]
	if !ok {
		return nil, fmt.Errorf("service %q is not configured", name)
	}
	if cfg.BaseURL == "" {
		return nil, fmt.Errorf("service %q has an empty base URL", name)
	}

	return &Client{
		name:       name,
		cfg:        cfg,
		httpClient: r.httpClient,
	}, nil
}

type Client struct {
	name       Name
	cfg        Config
	httpClient *http.Client
}

type Error struct {
	Service    Name
	StatusCode int
	Method     string
	Path       string
	Message    string
}

func (e *Error) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return fmt.Sprintf("%s request failed with status %d", e.Service, e.StatusCode)
}

func IsStatusCode(err error, statusCode int) bool {
	var serviceErr *Error
	return errors.As(err, &serviceErr) && serviceErr.StatusCode == statusCode
}

func (c *Client) Do(ctx context.Context, method, path string, identity *Identity, body any, out any) error {
	var requestBody *bytes.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		requestBody = bytes.NewReader(payload)
	} else {
		requestBody = bytes.NewReader(nil)
	}

	req, err := http.NewRequestWithContext(ctx, method, joinURL(c.cfg.BaseURL, path), requestBody)
	if err != nil {
		return err
	}

	secretHeader := c.cfg.SecretHeader
	if secretHeader == "" {
		secretHeader = "x-secret"
	}
	if c.cfg.SharedSecret != "" {
		req.Header.Set(secretHeader, c.cfg.SharedSecret)
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	if identity != nil {
		req.Header.Set("user-id", identity.UserID)
		req.Header.Set("role", string(identity.Role))
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return c.responseError(resp, method, path)
	}

	if out == nil {
		return nil
	}
	err = json.NewDecoder(resp.Body).Decode(out)
	if errors.Is(err, io.EOF) {
		return nil
	}
	return err
}

func (c *Client) responseError(resp *http.Response, method, path string) error {
	var payload struct {
		Message json.RawMessage `json:"message"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&payload)

	return &Error{
		Service:    c.name,
		StatusCode: resp.StatusCode,
		Method:     method,
		Path:       path,
		Message:    errorMessage(payload.Message, resp.Status),
	}
}

func errorMessage(raw json.RawMessage, fallback string) string {
	var message string
	if json.Unmarshal(raw, &message) == nil && message != "" {
		return message
	}

	var messages []string
	if json.Unmarshal(raw, &messages) == nil && len(messages) > 0 {
		return strings.Join(messages, "; ")
	}

	return fallback
}

func joinURL(baseURL, path string) string {
	return strings.TrimRight(baseURL, "/") + "/" + strings.TrimLeft(path, "/")
}
