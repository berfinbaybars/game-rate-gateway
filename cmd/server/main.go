package main

import (
	"log"
	"net/http"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"

	"game-rate-gateway/graph"
	"game-rate-gateway/graph/generated"
	"game-rate-gateway/internal/auth"
	"game-rate-gateway/internal/config"
	"game-rate-gateway/internal/middleware"
	"game-rate-gateway/internal/nest"
	"game-rate-gateway/internal/services"
)

func main() {
	cfg := config.Load()

	serviceRegistry := services.NewRegistry(cfg.Services)
	nestClient, err := nest.NewClient(serviceRegistry)
	if err != nil {
		log.Fatal(err)
	}
	authService := auth.NewService(cfg.JWT, nestClient)
	resolver := graph.NewResolver(authService, nestClient)

	srv := handler.NewDefaultServer(generated.NewExecutableSchema(generated.Config{
		Resolvers: resolver,
	}))
	srv.SetErrorPresenter(graph.ErrorPresenter)

	mux := http.NewServeMux()
	graphqlHandler := middleware.CORS(cfg.CORSAllowedOrigins)(middleware.Auth(authService)(srv))
	mux.Handle("/", playground.Handler("Game Rate Gateway", "/graphql"))
	mux.Handle("/graphql", graphqlHandler)
	mux.Handle("/query", graphqlHandler)
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	addr := ":" + cfg.Port
	log.Printf("GraphQL gateway listening on http://localhost%s/graphql", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
