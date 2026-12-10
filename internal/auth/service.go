package auth

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Role string

var (
	ErrInvalidSignup      = errors.New("email and password with at least 8 characters are required")
	ErrInvalidUsername    = errors.New("username must be 3-50 characters of letters, digits or underscores")
	ErrUserExists         = errors.New("email or username is already taken")
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrInvalidToken covers bad signatures, expiry, revoked token versions and deleted users.
	ErrInvalidToken = errors.New("invalid or expired bearer token")
	// ErrUserNotFound is returned by a Backend when the user no longer exists.
	ErrUserNotFound = errors.New("user not found")
)

const (
	RoleUser  Role = "USER"
	RoleAdmin Role = "ADMIN"
)

const defaultUserCacheTTL = 30 * time.Second

// User is the identity stored in the game service and resolved for each request.
// Username and AvatarURL are display fields; they refresh with the user cache.
type User struct {
	ID           string
	Email        string
	Role         Role
	TokenVersion int
	Username     string
	AvatarURL    *string
}

// usernamePattern matches the game service's validation.
var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9_]{3,50}$`)

type Claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   Role   `json:"role"`
	// TokenVersion must match the user's current value; bumping it revokes older tokens.
	TokenVersion int `json:"tv"`
	jwt.RegisteredClaims
}

type JWTConfig struct {
	Secret string
	Issuer string
	TTL    time.Duration
	// UserCacheTTL bounds how long role and revocation changes can take to apply.
	UserCacheTTL time.Duration
}

// Backend owns persistent users and credentials.
type Backend interface {
	CreateAuthUser(ctx context.Context, email, password, username string) (User, error)
	AuthenticateUser(ctx context.Context, email, password string) (User, error)
	// AuthUserByID returns ErrUserNotFound when the user does not exist.
	AuthUserByID(ctx context.Context, id string) (User, error)
}

type cachedUser struct {
	user    User
	expires time.Time
}

type Service struct {
	backend Backend
	cfg     JWTConfig
	now     func() time.Time

	mu    sync.Mutex
	cache map[string]cachedUser
}

func NewService(cfg JWTConfig, backend Backend) *Service {
	if cfg.UserCacheTTL <= 0 {
		cfg.UserCacheTTL = defaultUserCacheTTL
	}
	return &Service{
		backend: backend,
		cfg:     cfg,
		now:     time.Now,
		cache:   make(map[string]cachedUser),
	}
}

func (s *Service) Signup(ctx context.Context, email, password, username string) (User, string, error) {
	email = normalizeEmail(email)
	username = strings.TrimSpace(username)
	if email == "" || len(password) < 8 {
		return User{}, "", ErrInvalidSignup
	}
	if !usernamePattern.MatchString(username) {
		return User{}, "", ErrInvalidUsername
	}
	user, err := s.backend.CreateAuthUser(ctx, email, password, username)
	if err != nil {
		return User{}, "", err
	}
	token, err := s.issueToken(user)
	return user, token, err
}

func (s *Service) Login(ctx context.Context, email, password string) (User, string, error) {
	user, err := s.backend.AuthenticateUser(ctx, normalizeEmail(email), password)
	if err != nil {
		return User{}, "", err
	}
	s.remember(user)
	token, err := s.issueToken(user)
	return user, token, err
}

// Authenticate validates the JWT and checks it against the user's current state, so
// deleted users, demoted admins and revoked tokens stop working within UserCacheTTL.
// The returned user carries the role from the database, not from the token.
func (s *Service) Authenticate(ctx context.Context, tokenString string) (User, error) {
	claims, err := s.ValidateToken(tokenString)
	if err != nil {
		return User{}, ErrInvalidToken
	}
	user, err := s.lookup(ctx, claims.UserID)
	if errors.Is(err, ErrUserNotFound) {
		return User{}, ErrInvalidToken
	}
	if err != nil {
		return User{}, err
	}
	if user.TokenVersion != claims.TokenVersion {
		return User{}, ErrInvalidToken
	}
	return user, nil
}

// Reissue drops cached state and returns a fresh token for the user's current version,
// e.g. right after a password change revoked the old ones.
func (s *Service) Reissue(ctx context.Context, id string) (User, string, error) {
	s.Forget(id)
	user, err := s.lookup(ctx, id)
	if err != nil {
		return User{}, "", err
	}
	token, err := s.issueToken(user)
	return user, token, err
}

// Forget removes a user from the cache so the next request re-reads it.
func (s *Service) Forget(id string) {
	s.mu.Lock()
	delete(s.cache, id)
	s.mu.Unlock()
}

func (s *Service) ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %s", token.Header["alg"])
		}
		return []byte(s.cfg.Secret), nil
	}, jwt.WithIssuer(s.cfg.Issuer), jwt.WithExpirationRequired())
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid || claims.UserID == "" {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

func (s *Service) lookup(ctx context.Context, id string) (User, error) {
	s.mu.Lock()
	entry, ok := s.cache[id]
	s.mu.Unlock()
	if ok && s.now().Before(entry.expires) {
		return entry.user, nil
	}
	user, err := s.backend.AuthUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			s.Forget(id)
		}
		return User{}, err
	}
	s.remember(user)
	return user, nil
}

func (s *Service) remember(user User) {
	s.mu.Lock()
	s.cache[user.ID] = cachedUser{user: user, expires: s.now().Add(s.cfg.UserCacheTTL)}
	s.mu.Unlock()
}

func (s *Service) issueToken(user User) (string, error) {
	now := s.now()
	claims := Claims{
		UserID:       user.ID,
		Email:        user.Email,
		Role:         user.Role,
		TokenVersion: user.TokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.cfg.Issuer,
			Subject:   user.ID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.cfg.TTL)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(s.cfg.Secret))
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
