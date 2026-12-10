package graph

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"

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

func forbidden(message string) error {
	return &clientError{message: message, code: "FORBIDDEN"}
}

const internalErrorMessage = "Internal server error"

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

	if errors.Is(err, auth.ErrInvalidSignup) || errors.Is(err, auth.ErrInvalidUsername) {
		presented.Extensions = map[string]any{"code": "BAD_USER_INPUT"}
		return presented
	}
	if errors.Is(err, auth.ErrUserExists) {
		presented.Extensions = map[string]any{"code": "CONFLICT"}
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
			log.Printf("graphql: %s %s %s -> %d: %s", serviceErr.Service, serviceErr.Method, serviceErr.Path, serviceErr.StatusCode, serviceErr.Message)
			presented.Message = "A backend service is temporarily unavailable"
		}
		return presented
	}

	// Transport and decoding failures carry hostnames, URLs and payload fragments
	// (e.g. `Get "http://10.0.0.5:3000/api/v1/games/1": dial tcp ...`). Log the
	// detail and return a generic message instead.
	if isInfrastructureError(err) {
		log.Printf("graphql: internal error at %v: %v", presented.Path, err)
		presented.Message = internalErrorMessage
		presented.Extensions = map[string]any{"code": "INTERNAL_SERVER_ERROR"}
	}
	return presented
}

func isInfrastructureError(err error) bool {
	var urlErr *url.Error
	var netErr net.Error
	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	return errors.As(err, &urlErr) ||
		errors.As(err, &netErr) ||
		errors.As(err, &syntaxErr) ||
		errors.As(err, &typeErr) ||
		errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, context.Canceled) ||
		errors.Is(err, io.ErrUnexpectedEOF)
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
