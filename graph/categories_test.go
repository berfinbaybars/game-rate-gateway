package graph

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"game-rate-gateway/internal/auth"
	"game-rate-gateway/internal/middleware"
	"game-rate-gateway/internal/nest"
	"game-rate-gateway/internal/services"
	"github.com/golang-jwt/jwt/v5"
)

// stubBackend resolves test identities without an extra upstream request:
// user 42 is a regular user, user 1 is an admin.
type stubBackend struct{}

func (stubBackend) CreateAuthUser(context.Context, string, string, string) (auth.User, error) {
	return auth.User{}, errors.New("not used")
}

func (stubBackend) AuthenticateUser(context.Context, string, string) (auth.User, error) {
	return auth.User{}, errors.New("not used")
}

func (stubBackend) AuthUserByID(_ context.Context, id string) (auth.User, error) {
	switch id {
	case "42":
		return auth.User{ID: "42", Email: "user@example.com", Role: auth.RoleUser, Username: "player"}, nil
	case "1":
		return auth.User{ID: "1", Email: "admin@example.com", Role: auth.RoleAdmin}, nil
	}
	return auth.User{}, auth.ErrUserNotFound
}

func testToken(t *testing.T, userID string, tokenVersion int) string {
	t.Helper()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, auth.Claims{
		UserID:       userID,
		TokenVersion: tokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "test",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}).SignedString([]byte("jwt-test"))
	if err != nil {
		t.Fatal(err)
	}
	return token
}

// isCatalogMutation reports whether a test query needs the admin role.
func isCatalogMutation(query string) bool {
	return strings.HasPrefix(query, "mutation") && !strings.Contains(strings.ToLower(query), "review")
}

func TestCategoryGraphQLRequests(t *testing.T) {
	cases := []struct {
		name, query, method, path, body, response, code string
		authenticated                                   bool
		status                                          int
	}{
		{name: "fractional review rejected", query: `mutation { createReview(input:{gameId:"1",rating:7.5}) { id } }`, code: "GRAPHQL_VALIDATION_FAILED", authenticated: true},
		{name: "missing review is null", query: `{ review(id:"99") { id } }`, method: "GET", path: "/reviews/99", status: 404, response: `{"message":"Review not found"}`},
		{name: "review ownership error", query: `mutation { deleteReview(id:"3") { id } }`, method: "DELETE", path: "/reviews/3", status: 403, response: `{"message":"Only the author can change this review"}`, code: "FORBIDDEN", authenticated: true},
		{name: "duplicate review error", query: `mutation { createReview(input:{gameId:"1",rating:8}) { id } }`, method: "POST", path: "/reviews", status: 409, response: `{"message":"You already reviewed this game"}`, code: "CONFLICT", authenticated: true},
		{name: "review details", query: `{ review(id:"3") { id gameId userId rating content voteScore author { id username avatarUrl } createdAt updatedAt } }`, method: "GET", path: "/reviews/3", response: `{"id":3,"game_id":1,"user_id":42,"rating":10,"content":null,"vote_score":0,"user":{"id":42,"username":"reviewer","avatar_url":null},"created_at":"2026-10-18T00:00:00Z","updated_at":"2026-10-18T00:00:00Z"}`},
		{name: "game reviews pagination", query: `{ gameReviews(id:"1",page:2,limit:3) { total totalPages hasPreviousPage data { id rating author { username } } } }`, method: "GET", path: "/games/1/reviews?page=2&limit=3", response: `{"total":4,"page":2,"limit":3,"data":[{"id":3,"game_id":1,"user_id":42,"rating":10,"content":null,"vote_score":0,"user":{"id":42,"username":"reviewer","avatar_url":null},"created_at":"2026-10-18T00:00:00Z","updated_at":"2026-10-18T00:00:00Z"}]}`},
		{name: "user reviews empty", query: `{ userReviews(id:"42") { total data { id } } }`, method: "GET", path: "/users/42/reviews?page=1&limit=20", response: `{"total":0,"page":1,"limit":20,"data":[]}`},
		{name: "create review", query: `mutation { createReview(input:{gameId:"1",rating:10}) { id rating author { username } } }`, method: "POST", path: "/reviews", body: `{"game_id":1,"rating":10,"content":null}`, response: `{"id":3,"game_id":1,"user_id":42,"rating":10,"content":null,"vote_score":0,"user":{"id":42,"username":"reviewer","avatar_url":null},"created_at":"2026-10-18T00:00:00Z","updated_at":"2026-10-18T00:00:00Z"}`, authenticated: true},
		{name: "update review content clear", query: `mutation { updateReview(id:"3",input:{content:null}) { id } }`, method: "POST", path: "/reviews/3", body: `{"content":null}`, response: `{"id":3,"game_id":1,"user_id":42,"rating":10,"content":null,"vote_score":0,"user":{"id":42,"username":"reviewer","avatar_url":null},"created_at":"2026-10-18T00:00:00Z","updated_at":"2026-10-18T00:00:00Z"}`, authenticated: true},
		{name: "update review preserves omitted content", query: `mutation { updateReview(id:"3",input:{rating:1}) { id } }`, method: "POST", path: "/reviews/3", body: `{"rating":1}`, response: `{"id":3,"game_id":1,"user_id":42,"rating":10,"content":null,"vote_score":0,"user":{"id":42,"username":"reviewer","avatar_url":null},"created_at":"2026-10-18T00:00:00Z","updated_at":"2026-10-18T00:00:00Z"}`, authenticated: true},
		{name: "delete review", query: `mutation { deleteReview(id:"3") { id } }`, method: "DELETE", path: "/reviews/3", response: `{"id":3,"game_id":1,"user_id":42,"rating":10,"content":null,"vote_score":0,"user":{"id":42,"username":"reviewer","avatar_url":null},"created_at":"2026-10-18T00:00:00Z","updated_at":"2026-10-18T00:00:00Z"}`, authenticated: true},
		{name: "rating summary", query: `{ game(id:"1") { id reviewCount averageRating } }`, method: "GET", path: "/games/1", response: `{"id":1,"title":"Game","review_count":2,"average_rating":7.5}`},
		{name: "unrated summary", query: `{ game(id:"1") { id reviewCount averageRating } }`, method: "GET", path: "/games/1", response: `{"id":1,"title":"Game","review_count":0,"average_rating":null}`},
		{name: "invalid low rating", query: `mutation { createReview(input:{gameId:"1",rating:0}) { id } }`, code: "BAD_USER_INPUT", authenticated: true},
		{name: "invalid high rating", query: `mutation { updateReview(id:"3",input:{rating:11}) { id } }`, code: "BAD_USER_INPUT", authenticated: true},
		{name: "null rating", query: `mutation { updateReview(id:"3",input:{rating:null}) { id } }`, code: "BAD_USER_INPUT", authenticated: true},
		{name: "bad game ID", query: `mutation { createReview(input:{gameId:"abc",rating:8}) { id } }`, code: "BAD_USER_INPUT", authenticated: true},
		{name: "bad review ID", query: `{ review(id:"abc") { id } }`, code: "BAD_USER_INPUT", authenticated: false},
		{name: "bad review pagination", query: `{ gameReviews(id:"1",limit:101) { total } }`, code: "BAD_USER_INPUT", authenticated: false},
		{name: "review creation unauthenticated", query: `mutation { createReview(input:{gameId:"1",rating:8}) { id } }`, code: "UNAUTHENTICATED", authenticated: false},
		{name: "review update unauthenticated", query: `mutation { updateReview(id:"3",input:{rating:8}) { id } }`, code: "UNAUTHENTICATED", authenticated: false},
		{name: "review delete unauthenticated", query: `mutation { deleteReview(id:"3") { id } }`, code: "UNAUTHENTICATED", authenticated: false},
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
		{name: "create game assignments", query: `mutation { createGame(input:{title:"Game",genres:[{genreId:"1",isPrimary:true}],platforms:[{platformId:"2",releaseDate:"2026-10-01"}]}) { id } }`, method: "POST", path: "/games", body: `{"title":"Game","genres":[{"genre_id":1,"is_primary":true}],"platforms":[{"platform_id":2,"release_date":"2026-10-01"}]}`, response: `{"id":10,"title":"Game"}`, authenticated: true},
		{name: "empty assignments survive transport", query: `mutation { updateGame(id:"10",input:{genres:[],platforms:[]}) { id } }`, method: "POST", path: "/games/10", body: `{"genres":[],"platforms":[]}`, response: `{"id":10,"title":"Game"}`, authenticated: true},
		{name: "omitted assignments survive transport", query: `mutation { updateGame(id:"10",input:{title:"Renamed"}) { id } }`, method: "POST", path: "/games/10", body: `{"title":"Renamed"}`, response: `{"id":10,"title":"Renamed"}`, authenticated: true},
		{name: "invalid assignment ID", query: `mutation { updateGame(id:"10",input:{genres:[{genreId:"abc"}]}) { id } }`, code: "BAD_USER_INPUT", authenticated: true},
		{name: "invalid pagination", query: `{ genres(page:0) { total } }`, code: "BAD_USER_INPUT"},
		{name: "invalid filtered pagination", query: `{ platformGames(id:"2",limit:101) { total } }`, code: "BAD_USER_INPUT"},
		{name: "mutation requires authentication", query: `mutation { createGenre(input:{name:"RPG"}) { id } }`, code: "UNAUTHENTICATED"},
		{name: "clear game relations and dates", query: `mutation { updateGame(id:"10",input:{developerId:null,publisherId:"4",releaseDate:null,description:null}) { id } }`, method: "POST", path: "/games/10", body: `{"developer_id":null,"publisher_id":4,"release_date":null,"description":null}`, response: `{"id":10,"title":"Game"}`, authenticated: true},
		{name: "null game title rejected", query: `mutation { updateGame(id:"10",input:{title:null}) { id } }`, code: "BAD_USER_INPUT", authenticated: true},
		{name: "invalid developer ID", query: `mutation { updateGame(id:"10",input:{developerId:"x"}) { id } }`, code: "BAD_USER_INPUT", authenticated: true},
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
				wantID, wantRole := "42", "USER"
				if isCatalogMutation(tc.query) {
					wantID, wantRole = "1", "ADMIN"
				}
				if tc.authenticated && (r.Header.Get("user-id") != wantID || r.Header.Get("role") != wantRole) {
					t.Errorf("viewer identity: %s/%s, expected %s/%s", r.Header.Get("user-id"), r.Header.Get("role"), wantID, wantRole)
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
				if tc.status != 0 {
					w.WriteHeader(tc.status)
				}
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
			authService := auth.NewService(auth.JWTConfig{Secret: "jwt-test", Issuer: "test"}, stubBackend{})
			server := NewServer(NewResolver(authService, client), ServerOptions{MaxComplexity: 500})
			payload, _ := json.Marshal(map[string]any{"query": tc.query})
			req := httptest.NewRequest("POST", "/graphql", bytes.NewReader(payload))
			req.Header.Set("Content-Type", "application/json")
			if tc.authenticated {
				userID := "42"
				if isCatalogMutation(tc.query) {
					userID = "1"
				}
				req.Header.Set("Authorization", "Bearer "+testToken(t, userID, 0))
			}
			result := httptest.NewRecorder()
			middleware.Auth(authService)(server).ServeHTTP(result, req)
			if tc.code != "" {
				if !strings.Contains(result.Body.String(), tc.code) {
					t.Errorf("expected error %s, received %s", tc.code, result.Body.String())
				}
				expectedCalls := 0
				if tc.status != 0 {
					expectedCalls = 1
				}
				if calls != expectedCalls {
					t.Errorf("upstream requests: got %d, expected %d", calls, expectedCalls)
				}
			} else {
				if result.Code != 200 || strings.Contains(result.Body.String(), `"errors"`) {
					t.Fatalf("GraphQL failed: %s", result.Body.String())
				}
				if calls != 1 {
					t.Errorf("expected one upstream request, got %d", calls)
				}
				if tc.name == "missing review is null" && !strings.Contains(result.Body.String(), `"review":null`) {
					t.Error(result.Body.String())
				}
				if tc.name == "rating summary" && (!strings.Contains(result.Body.String(), `"reviewCount":2`) || !strings.Contains(result.Body.String(), `"averageRating":7.5`)) {
					t.Error(result.Body.String())
				}
				if tc.name == "unrated summary" && !strings.Contains(result.Body.String(), `"averageRating":null`) {
					t.Error(result.Body.String())
				}
				if tc.name == "review details" && (!strings.Contains(result.Body.String(), `"gameId":"1"`) || !strings.Contains(result.Body.String(), `"username":"reviewer"`)) {
					t.Error(result.Body.String())
				}
				if tc.name == "genre pagination" && !strings.Contains(result.Body.String(), `"totalPages":3`) {
					t.Error(result.Body.String())
				}
			}
		})
	}
}
