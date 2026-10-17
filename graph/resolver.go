package graph

import (
	"game-rate-gateway/internal/auth"
	"game-rate-gateway/internal/nest"
)

type Resolver struct {
	auth *auth.Service
	nest *nest.Client
}

func NewResolver(authService *auth.Service, nestClient *nest.Client) *Resolver {
	return &Resolver{
		auth: authService,
		nest: nestClient,
	}
}
