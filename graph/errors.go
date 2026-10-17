package graph

import (
	"context"
	"errors"
	"net/http"

	"github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/gqlerror"

	"game-rate-gateway/internal/auth"
	"game-rate-gateway/internal/middleware"
	"game-rate-gateway/internal/services"
)

type clientError struct {
	message string
	code    string
}

func (e *clientError) Error() string { return e.message }

func badUserInput(message string) error {
	return &clientError{message: message, code: "BAD_USER_INPUT"}
}

func ErrorPresenter(ctx context.Context, err error) *gqlerror.Error {
	presented := graphql.DefaultErrorPresenter(ctx, err)

	var clientErr *clientError
	if errors.As(err, &clientErr) {
		presented.Message = clientErr.message
		presented.Extensions = map[string]any{"code": clientErr.code}
		return presented
	}

	if errors.Is(err, middleware.ErrAuthenticationRequired) ||
		errors.Is(err, middleware.ErrInvalidToken) ||
		errors.Is(err, auth.ErrInvalidCredentials) {
		presented.Extensions = map[string]any{"code": "UNAUTHENTICATED"}
		return presented
	}

	if errors.Is(err, auth.ErrInvalidSignup) || errors.Is(err, auth.ErrUserExists) {
		presented.Extensions = map[string]any{"code": "BAD_USER_INPUT"}
		return presented
	}

	var serviceErr *services.Error
	if errors.As(err, &serviceErr) {
		code := serviceErrorCode(serviceErr.StatusCode)
		presented.Extensions = map[string]any{
			"code":       code,
			"httpStatus": serviceErr.StatusCode,
			"service":    string(serviceErr.Service),
		}
		if serviceErr.StatusCode >= http.StatusInternalServerError {
			presented.Message = "A backend service is temporarily unavailable"
		}
	}

	return presented
}

func serviceErrorCode(statusCode int) string {
	switch statusCode {
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		return "BAD_USER_INPUT"
	case http.StatusUnauthorized:
		return "UNAUTHENTICATED"
	case http.StatusForbidden:
		return "FORBIDDEN"
	case http.StatusNotFound:
		return "NOT_FOUND"
	case http.StatusConflict:
		return "CONFLICT"
	default:
		return "UPSTREAM_SERVICE_ERROR"
	}
}
