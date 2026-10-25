package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/99designs/gqlgen/graphql/playground"

	"game-rate-gateway/graph"
	"game-rate-gateway/internal/auth"
	"game-rate-gateway/internal/config"
	"game-rate-gateway/internal/middleware"
	"game-rate-gateway/internal/nest"
	"game-rate-gateway/internal/services"
)

const maxRequestBodyBytes = 1 << 20 // 1 MiB

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if cfg.IsDevelopment() {
		log.Print("APP_ENV=development: Playground and introspection enabled, dev secrets allowed")
	}

	serviceRegistry := services.NewRegistry(cfg.Services)
	nestClient, err := nest.NewClient(serviceRegistry)
	if err != nil {
		log.Fatal(err)
	}

	authService := auth.NewService(cfg.JWT, nestClient)
	resolver := graph.NewResolver(authService, nestClient)
	srv := graph.NewServer(resolver, graph.ServerOptions{
		Introspection: cfg.IsDevelopment(),
		MaxComplexity: cfg.MaxQueryComplexity,
	})

	mux := http.NewServeMux()
	graphqlHandler := middleware.CORS(cfg.CORSAllowedOrigins)(
		graph.LimitBody(maxRequestBodyBytes)(middleware.Auth(authService)(srv)),
	)
	if cfg.IsDevelopment() {
		mux.Handle("/", playground.Handler("Game Rate Gateway", "/graphql"))
	}
	mux.Handle("/graphql", graphqlHandler)
	mux.Handle("/query", graphqlHandler)
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("GraphQL gateway listening on http://localhost%s/graphql", server.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	log.Print("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}
