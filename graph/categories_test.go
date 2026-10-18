package graph

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"game-rate-gateway/graph/generated"
	"game-rate-gateway/internal/auth"
	"game-rate-gateway/internal/middleware"
	"game-rate-gateway/internal/nest"
	"game-rate-gateway/internal/services"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/golang-jwt/jwt/v5"
)

func TestCategoryGraphQLRequests(t *testing.T) {
	cases := []struct {
		name, query, method, path, body, response, code string
		authenticated                                   bool
	}{
		{name: "genre pagination", query: `{ genres(page:2,limit:3) { total totalPages hasPreviousPage data { id name description } } }`, method: "GET", path: "/genres?page=2&limit=3", response: `{"total":7,"page":2,"limit":3,"data":[{"id":1,"name":"RPG","description":"Role playing"}]}`},
		{name: "platform metadata", query: `{ platform(id:"2") { id name manufacturer releaseYear platformType } }`, method: "GET", path: "/platforms/2", response: `{"id":2,"name":"PC","manufacturer":"Various","release_year":1981,"platform_type":"computer"}`},
		{name: "create genre", query: `mutation { createGenre(input:{name:"RPG",description:"Role playing"}) { id name } }`, method: "POST", path: "/genres", body: `{"name":"RPG","description":"Role playing"}`, response: `{"id":1,"name":"RPG"}`, authenticated: true},
		{name: "create platform", query: `mutation { createPlatform(input:{name:"PC",releaseYear:1981,platformType:"computer"}) { id releaseYear } }`, method: "POST", path: "/platforms", body: `{"name":"PC","manufacturer":null,"release_year":1981,"platform_type":"computer"}`, response: `{"id":2,"name":"PC","release_year":1981}`, authenticated: true},
		{name: "clear genre description", query: `mutation { updateGenre(id:"1",input:{description:null}) { id } }`, method: "POST", path: "/genres/1", body: `{"description":null}`, response: `{"id":1,"name":"RPG"}`, authenticated: true},
		{name: "preserve omitted platform fields", query: `mutation { updatePlatform(id:"2",input:{name:"Desktop"}) { id } }`, method: "POST", path: "/platforms/2", body: `{"name":"Desktop"}`, response: `{"id":2,"name":"Desktop"}`, authenticated: true},
		{name: "clear platform metadata", query: `mutation { updatePlatform(id:"2",input:{manufacturer:null,releaseYear:null,platformType:null}) { id } }`, method: "POST", path: "/platforms/2", body: `{"manufacturer":null,"release_year":null,"platform_type":null}`, response: `{"id":2,"name":"PC"}`, authenticated: true},
		{name: "delete genre", query: `mutation { deleteGenre(id:"1") { id } }`, method: "DELETE", path: "/genres/1", response: `{"id":1,"name":"RPG"}`, authenticated: true},
		{name: "delete platform", query: `mutation { deletePlatform(id:"2") { id } }`, method: "DELETE", path: "/platforms/2", response: `{"id":2,"name":"PC"}`, authenticated: true},
		{name: "genre games", query: `{ genreGames(id:"1",page:2,limit:3) { total data { id genres { isPrimary genre { name } } } } }`, method: "GET", path: "/genres/1/games?page=2&limit=3", response: `{"total":1,"page":2,"limit":3,"data":[{"id":10,"title":"Game","genres":[{"id":3,"is_primary":true,"genre":{"id":1,"name":"RPG"}}]}]}`},
		{name: "platform games", query: `{ platformGames(id:"2") { total data { id } } }`, method: "GET", path: "/platforms/2/games?page=1&limit=20", response: `{"total":0,"page":1,"limit":20,"data":[]}`},
		{name: "create game assignments", query: `mutation { createGame(input:{title:"Game",genres:[{genreID:"1",isPrimary:true}],platforms:[{platformID:"2",releaseDate:"2026-10-01"}]}) { id } }`, method: "POST", path: "/games", body: `{"title":"Game","genres":[{"genre_id":1,"is_primary":true}],"platforms":[{"platform_id":2,"release_date":"2026-10-01"}]}`, response: `{"id":10,"title":"Game"}`, authenticated: true},
		{name: "empty assignments survive transport", query: `mutation { updateGame(id:"10",input:{genres:[],platforms:[]}) { id } }`, method: "POST", path: "/games/10", body: `{"genres":[],"platforms":[]}`, response: `{"id":10,"title":"Game"}`, authenticated: true},
		{name: "omitted assignments survive transport", query: `mutation { updateGame(id:"10",input:{title:"Renamed"}) { id } }`, method: "POST", path: "/games/10", body: `{"title":"Renamed"}`, response: `{"id":10,"title":"Renamed"}`, authenticated: true},
		{name: "invalid assignment ID", query: `mutation { updateGame(id:"10",input:{genres:[{genreID:"abc"}]}) { id } }`, code: "BAD_USER_INPUT", authenticated: true},
		{name: "invalid pagination", query: `{ genres(page:0) { total } }`, code: "BAD_USER_INPUT"},
		{name: "invalid filtered pagination", query: `{ platformGames(id:"2",limit:101) { total } }`, code: "BAD_USER_INPUT"},
		{name: "mutation requires authentication", query: `mutation { createGenre(input:{name:"RPG"}) { id } }`, code: "UNAUTHENTICATED"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Method != tc.method || r.URL.RequestURI() != tc.path {
					t.Errorf("request: %s %s, expected %s %s", r.Method, r.URL.RequestURI(), tc.method, tc.path)
				}
				if r.Header.Get("x-secret-gr8") != "test-secret" {
					t.Error("missing backend secret")
				}
				if tc.authenticated && (r.Header.Get("user-id") != "42" || r.Header.Get("role") != "USER") {
					t.Error("missing viewer identity")
				}
				if tc.body != "" {
					var actual, expected any
					if err := json.NewDecoder(r.Body).Decode(&actual); err != nil {
						t.Error(err)
					}
					if err := json.Unmarshal([]byte(tc.body), &expected); err != nil {
						t.Fatal(err)
					}
					if !reflect.DeepEqual(actual, expected) {
						t.Errorf("payload: %#v, expected %#v", actual, expected)
					}
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, tc.response)
			}))
			defer upstream.Close()
			registry := services.NewRegistry(map[services.Name]services.Config{
				services.GameService:         {BaseURL: upstream.URL, SharedSecret: "test-secret", SecretHeader: "x-secret-gr8"},
				services.GameLanguageService: {BaseURL: upstream.URL},
			})
			client, err := nest.NewClient(registry)
			if err != nil {
				t.Fatal(err)
			}
			authService := auth.NewService(auth.JWTConfig{Secret: "jwt-test", Issuer: "test"})
			server := handler.NewDefaultServer(generated.NewExecutableSchema(generated.Config{Resolvers: NewResolver(authService, client)}))
			server.SetErrorPresenter(ErrorPresenter)
			payload, _ := json.Marshal(map[string]any{"query": tc.query})
			req := httptest.NewRequest("POST", "/graphql", bytes.NewReader(payload))
			req.Header.Set("Content-Type", "application/json")
			if tc.authenticated {
				token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, auth.Claims{UserID: "42", Role: auth.RoleUser, RegisteredClaims: jwt.RegisteredClaims{Issuer: "test"}}).SignedString([]byte("jwt-test"))
				if err != nil {
					t.Fatal(err)
				}
				req.Header.Set("Authorization", "Bearer "+token)
			}
			result := httptest.NewRecorder()
			middleware.Auth(authService)(server).ServeHTTP(result, req)
			if tc.code != "" {
				if !strings.Contains(result.Body.String(), tc.code) {
					t.Errorf("expected error %s, received %s", tc.code, result.Body.String())
				}
				if calls != 0 {
					t.Errorf("unexpected %d upstream requests", calls)
				}
			} else {
				if result.Code != 200 || strings.Contains(result.Body.String(), `"errors"`) {
					t.Fatalf("GraphQL failed: %s", result.Body.String())
				}
				if calls != 1 {
					t.Errorf("expected one upstream request, got %d", calls)
				}
				if tc.name == "genre pagination" && !strings.Contains(result.Body.String(), `"totalPages":3`) {
					t.Error(result.Body.String())
				}
			}
		})
	}
}
