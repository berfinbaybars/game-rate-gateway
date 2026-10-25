package graph

import (
	"net/http"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/vektah/gqlparser/v2/ast"

	"game-rate-gateway/graph/generated"
)

// ServerOptions controls the GraphQL handler's safety limits.
type ServerOptions struct {
	// Introspection exposes the schema to tools like Playground. Enable in development only.
	Introspection bool
	// MaxComplexity rejects operations whose computed cost exceeds this value (0 disables).
	MaxComplexity int
}

// NewServer builds the GraphQL handler with explicit transports instead of
// handler.NewDefaultServer, which enables introspection and every transport.
func NewServer(resolver *Resolver, opts ServerOptions) *handler.Server {
	srv := handler.New(generated.NewExecutableSchema(generated.Config{Resolvers: resolver}))

	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.GET{})
	srv.AddTransport(transport.POST{})

	srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))
	if opts.Introspection {
		srv.Use(extension.Introspection{})
	}
	if opts.MaxComplexity > 0 {
		srv.Use(extension.FixedComplexityLimit(opts.MaxComplexity))
	}
	srv.SetErrorPresenter(ErrorPresenter)
	return srv
}

// LimitBody caps request bodies so oversized payloads are rejected before parsing.
func LimitBody(maxBytes int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
			next.ServeHTTP(w, r)
		})
	}
}
