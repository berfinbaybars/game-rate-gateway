package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"game-rate-gateway/internal/auth"
)

type Viewer struct {
	UserID string
	Email  string
	Role   auth.Role
}

var (
	ErrAuthenticationRequired = errors.New("authentication required")
	ErrInvalidToken           = errors.New("invalid or expired bearer token")
)

type viewerKey struct{}
type authErrorKey struct{}

func Auth(authService *auth.Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := bearerToken(r.Header.Get("Authorization"))
			if token == "" {
				next.ServeHTTP(w, r)
				return
			}

			claims, err := authService.ValidateToken(token)
			if err != nil {
				ctx := context.WithValue(r.Context(), authErrorKey{}, ErrInvalidToken)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}

			viewer := &Viewer{
				UserID: claims.UserID,
				Email:  claims.Email,
				Role:   claims.Role,
			}
			ctx := context.WithValue(r.Context(), viewerKey{}, viewer)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func AuthErrorFromContext(ctx context.Context) error {
	err, _ := ctx.Value(authErrorKey{}).(error)
	return err
}

func ViewerFromContext(ctx context.Context) (*Viewer, bool) {
	viewer, ok := ctx.Value(viewerKey{}).(*Viewer)
	return viewer, ok
}

func bearerToken(header string) string {
	if header == "" {
		return ""
	}

	prefix := "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(header, prefix))
}
