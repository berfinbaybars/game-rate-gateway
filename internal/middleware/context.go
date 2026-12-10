package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"game-rate-gateway/internal/auth"
)

type Viewer struct {
	UserID    string
	Email     string
	Role      auth.Role
	Username  string
	AvatarURL *string
}

var (
	ErrAuthenticationRequired = errors.New("authentication required")
	ErrInvalidToken           = auth.ErrInvalidToken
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

			// Resolves the token against the user's current role and token version.
			// Errors are stored rather than returned so public queries still work.
			user, err := authService.Authenticate(r.Context(), token)
			if err != nil {
				ctx := context.WithValue(r.Context(), authErrorKey{}, err)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}

			viewer := &Viewer{
				UserID:    user.ID,
				Email:     user.Email,
				Role:      user.Role,
				Username:  user.Username,
				AvatarURL: user.AvatarURL,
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
