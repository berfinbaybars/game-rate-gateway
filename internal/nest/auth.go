package nest

import (
	"context"
	"crypto/rand"
	"net/http"

	"game-rate-gateway/internal/auth"
	"game-rate-gateway/internal/services"
)

// User IDs come from PostgreSQL, so review ownership and JWT subjects share one identity.
func (c *Client) CreateAuthUser(ctx context.Context, email, password string) (auth.User, error) {
	var user ServiceUser
	err := c.gameService.Do(ctx, "POST", "/users", nil, map[string]any{
		"username": "user_" + rand.Text(), "email": email, "password": password,
	}, &user)
	if services.IsStatusCode(err, http.StatusBadRequest) || services.IsStatusCode(err, http.StatusConflict) {
		return auth.User{}, auth.ErrUserExists
	}
	return auth.User{ID: user.ID.String(), Email: user.Email, Role: auth.RoleUser}, err
}
func (c *Client) AuthenticateUser(ctx context.Context, email, password string) (auth.User, error) {
	var payload struct {
		User ServiceUser `json:"user"`
	}
	err := c.gameService.Do(ctx, "POST", "/auth/login", nil, map[string]any{"email": email, "password": password}, &payload)
	if services.IsStatusCode(err, http.StatusUnauthorized) {
		return auth.User{}, auth.ErrInvalidCredentials
	}
	return auth.User{ID: payload.User.ID.String(), Email: payload.User.Email, Role: auth.RoleUser}, err
}
func (c *Client) AuthUserByID(ctx context.Context, id string) (auth.User, bool) {
	user, err := c.ServiceUserByID(ctx, id)
	return auth.User{ID: user.ID.String(), Email: user.Email, Role: auth.RoleUser}, err == nil
}
