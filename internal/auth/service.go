package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type Role string

var (
	ErrInvalidSignup      = errors.New("email and password with at least 8 characters are required")
	ErrUserExists         = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

const (
	RoleUser  Role = "USER"
	RoleAdmin Role = "ADMIN"
)

type User struct {
	ID           string
	Email        string
	Role         Role
	PasswordHash []byte
}

type Claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   Role   `json:"role"`
	jwt.RegisteredClaims
}

type JWTConfig struct {
	Secret string
	Issuer string
	TTL    time.Duration
}

// Backend supplies persistent service-user identities in production.
type Backend interface {
	CreateAuthUser(context.Context, string, string) (User, error)
	AuthenticateUser(context.Context, string, string) (User, error)
	AuthUserByID(context.Context, string) (User, bool)
}

type Service struct {
	backend Backend
	cfg     JWTConfig
	mu      sync.RWMutex
	users   map[string]User
	next    int
}

func NewService(cfg JWTConfig, backends ...Backend) *Service {
	var backend Backend
	if len(backends) > 0 {
		backend = backends[0]
	}
	return &Service{
		backend: backend,
		cfg:     cfg,
		users:   make(map[string]User),
		next:    1,
	}
}

func (s *Service) Signup(ctx context.Context, email, password string) (User, string, error) {
	_ = ctx

	email = normalizeEmail(email)
	if email == "" || len(password) < 8 {
		return User{}, "", ErrInvalidSignup
	}

	if s.backend != nil {
		user, err := s.backend.CreateAuthUser(ctx, email, password)
		if err != nil {
			return User{}, "", err
		}
		token, err := s.issueToken(user)
		return user, token, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, "", err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[email]; exists {
		return User{}, "", ErrUserExists
	}

	user := User{
		ID:           fmt.Sprintf("%d", s.next),
		Email:        email,
		Role:         RoleUser,
		PasswordHash: hash,
	}
	s.next++
	s.users[email] = user

	token, err := s.issueToken(user)
	return user, token, err
}

func (s *Service) Login(ctx context.Context, email, password string) (User, string, error) {
	_ = ctx

	if s.backend != nil {
		user, err := s.backend.AuthenticateUser(ctx, normalizeEmail(email), password)
		if err != nil {
			return User{}, "", err
		}
		token, err := s.issueToken(user)
		return user, token, err
	}
	s.mu.RLock()
	user, ok := s.users[normalizeEmail(email)]
	s.mu.RUnlock()
	if !ok {
		return User{}, "", ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword(user.PasswordHash, []byte(password)); err != nil {
		return User{}, "", ErrInvalidCredentials
	}

	token, err := s.issueToken(user)
	return user, token, err
}

func (s *Service) ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %s", token.Header["alg"])
		}
		return []byte(s.cfg.Secret), nil
	}, jwt.WithIssuer(s.cfg.Issuer))
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

func (s *Service) UserByID(ctx context.Context, id string) (User, bool) {
	if s.backend != nil {
		return s.backend.AuthUserByID(ctx, id)
	}
	_ = ctx

	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, user := range s.users {
		if user.ID == id {
			return user, true
		}
	}
	return User{}, false
}

func (s *Service) issueToken(user User) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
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
