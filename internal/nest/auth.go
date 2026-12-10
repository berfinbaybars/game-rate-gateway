package nest

import (
	"context"
	"net/http"

	"game-rate-gateway/internal/auth"
	"game-rate-gateway/internal/services"
)

// User IDs come from PostgreSQL, so review ownership and JWT subjects share one identity.
func (c *Client) CreateAuthUser(ctx context.Context, email, password, username string) (auth.User, error) {
	var user ServiceUser
	err := c.gameService.Do(ctx, "POST", "/users", nil, map[string]any{
		"username": username, "email": email, "password": password,
	}, &user)
	if services.IsStatusCode(err, http.StatusConflict) {
		return auth.User{}, auth.ErrUserExists
	}
	if err != nil {
		// Validation errors (400) keep the backend's message, e.g. an invalid email.
		return auth.User{}, err
	}
	return authUserFromService(user), nil
}

func (c *Client) AuthenticateUser(ctx context.Context, email, password string) (auth.User, error) {
	var payload struct {
		User ServiceUser `json:"user"`
	}
	err := c.gameService.Do(ctx, "POST", "/auth/verify", nil, map[string]any{"email": email, "password": password}, &payload)
	// 400 means the input could never match an account (e.g. password too short).
	if services.IsStatusCode(err, http.StatusUnauthorized) || services.IsStatusCode(err, http.StatusBadRequest) {
		return auth.User{}, auth.ErrInvalidCredentials
	}
	if err != nil {
		return auth.User{}, err
	}
	return authUserFromService(payload.User), nil
}

func (c *Client) AuthUserByID(ctx context.Context, id string) (auth.User, error) {
	user, err := c.ServiceUserByID(ctx, id)
	if services.IsStatusCode(err, http.StatusNotFound) || services.IsStatusCode(err, http.StatusBadRequest) {
		return auth.User{}, auth.ErrUserNotFound
	}
	if err != nil {
		return auth.User{}, err
	}
	return authUserFromService(user), nil
}

func authUserFromService(user ServiceUser) auth.User {
	role := auth.Role(user.Role)
	if role != auth.RoleAdmin {
		role = auth.RoleUser
	}
	return auth.User{
		ID:           user.ID.String(),
		Email:        user.Email,
		Role:         role,
		TokenVersion: user.TokenVersion,
		Username:     user.Username,
		AvatarURL:    user.AvatarURL,
	}
}
