package graph

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"game-rate-gateway/internal/auth"
	"game-rate-gateway/internal/middleware"
	"game-rate-gateway/internal/nest"
	"game-rate-gateway/internal/services"
)

type upstreamCall struct {
	method, path, userID, role string
	body                       map[string]any
}

// runGraphQL sends one operation through the real middleware and handler against a
// fake game service. token may be empty for anonymous requests.
func runGraphQL(t *testing.T, query, token string, respond func(w http.ResponseWriter, r *http.Request)) (string, []upstreamCall) {
	t.Helper()
	var calls []upstreamCall
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		call := upstreamCall{method: r.Method, path: r.URL.RequestURI(), userID: r.Header.Get("user-id"), role: r.Header.Get("role")}
		_ = json.NewDecoder(r.Body).Decode(&call.body)
		calls = append(calls, call)
		w.Header().Set("Content-Type", "application/json")
		respond(w, r)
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

	payload, _ := json.Marshal(map[string]any{"query": query})
	req := httptest.NewRequest("POST", "/graphql", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	result := httptest.NewRecorder()
	middleware.Auth(authService)(server).ServeHTTP(result, req)
	return result.Body.String(), calls
}

func respondJSON(body string) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, body) }
}

const serviceUserJSON = `{"id":42,"username":"player","email":"user@example.com","role":"USER","token_version":0}`

func TestCatalogMutationsRequireAdmin(t *testing.T) {
	for _, query := range []string{
		`mutation { createGame(input:{title:"G"}) { id } }`,
		`mutation { deleteDeveloper(id:"1") { id } }`,
		`mutation { updatePublisher(id:"1",input:{name:"P"}) { id } }`,
		`mutation { createGenre(input:{name:"RPG"}) { id } }`,
		`mutation { deletePlatform(id:"2") { id } }`,
		`mutation { createServiceUser(input:{username:"u",email:"u@example.com",password:"password1"}) { id } }`,
	} {
		body, calls := runGraphQL(t, query, testToken(t, "42", 0), respondJSON(`{}`))
		if !strings.Contains(body, `"FORBIDDEN"`) || len(calls) != 0 {
			t.Errorf("%s: expected FORBIDDEN without upstream calls, got %s (%d calls)", query, body, len(calls))
		}
	}
}

func TestUserMutationsRequireSelfOrAdmin(t *testing.T) {
	// A regular user may not touch another account.
	for _, query := range []string{
		`mutation { updateServiceUser(id:"7",input:{bio:"x"}) { id } }`,
		`mutation { deleteServiceUser(id:"7") { id } }`,
		`mutation { updateServiceUserPassword(id:"7",input:{currentPassword:"a",newPassword:"b"}) { token } }`,
	} {
		body, calls := runGraphQL(t, query, testToken(t, "42", 0), respondJSON(`{}`))
		if !strings.Contains(body, `"FORBIDDEN"`) || len(calls) != 0 {
			t.Errorf("%s: expected FORBIDDEN, got %s", query, body)
		}
	}

	// Admins can edit others but cannot change another user's password.
	body, calls := runGraphQL(t, `mutation { updateServiceUser(id:"42",input:{bio:"x"}) { id email } }`, testToken(t, "1", 0), respondJSON(serviceUserJSON))
	if strings.Contains(body, `"errors"`) || len(calls) != 1 || calls[0].userID != "1" || calls[0].role != "ADMIN" {
		t.Fatalf("admin update: %s %+v", body, calls)
	}
	body, _ = runGraphQL(t, `mutation { updateServiceUserPassword(id:"42",input:{currentPassword:"a",newPassword:"b"}) { token } }`, testToken(t, "1", 0), respondJSON(`{}`))
	if !strings.Contains(body, `"FORBIDDEN"`) {
		t.Fatalf("admin password change for another user: %s", body)
	}

	// Users can edit themselves.
	body, calls = runGraphQL(t, `mutation { updateServiceUser(id:"42",input:{bio:"x"}) { id } }`, testToken(t, "42", 0), respondJSON(serviceUserJSON))
	if strings.Contains(body, `"errors"`) || len(calls) != 1 {
		t.Fatalf("self update: %s", body)
	}
}

func TestServiceUserEmailVisibility(t *testing.T) {
	query := `{ serviceUser(id:"42") { id username email } }`
	cases := []struct {
		name, token string
		wantEmail   bool
	}{
		{"anonymous", "", false},
		{"other user", testToken(t, "7", 0), false},
		{"self", testToken(t, "42", 0), true},
		{"admin", testToken(t, "1", 0), true},
	}
	for _, tc := range cases {
		body, _ := runGraphQL(t, query, tc.token, respondJSON(serviceUserJSON))
		if strings.Contains(body, `"errors"`) {
			t.Fatalf("%s: %s", tc.name, body)
		}
		hasEmail := strings.Contains(body, "user@example.com")
		if hasEmail != tc.wantEmail || (!tc.wantEmail && !strings.Contains(body, `"email":null`)) {
			t.Errorf("%s: unexpected email visibility in %s", tc.name, body)
		}
	}
}

func TestServiceUsersListIsAdminOnly(t *testing.T) {
	page := `{"total":1,"page":1,"limit":20,"data":[` + serviceUserJSON + `]}`
	body, calls := runGraphQL(t, `{ serviceUsers { total data { email } } }`, "", respondJSON(page))
	if !strings.Contains(body, "UNAUTHENTICATED") || len(calls) != 0 {
		t.Fatalf("anonymous list: %s", body)
	}
	body, _ = runGraphQL(t, `{ serviceUsers { total } }`, testToken(t, "42", 0), respondJSON(page))
	if !strings.Contains(body, "FORBIDDEN") {
		t.Fatalf("user list: %s", body)
	}
	body, calls = runGraphQL(t, `{ serviceUsers { total data { email } } }`, testToken(t, "1", 0), respondJSON(page))
	if !strings.Contains(body, "user@example.com") || len(calls) != 1 || calls[0].role != "ADMIN" {
		t.Fatalf("admin list: %s", body)
	}
}

func TestRevokedTokenVersionIsRejected(t *testing.T) {
	body, _ := runGraphQL(t, `{ me { id } }`, testToken(t, "42", 1), respondJSON(`{}`))
	if !strings.Contains(body, "UNAUTHENTICATED") {
		t.Fatalf("stale token version should be rejected: %s", body)
	}
	body, _ = runGraphQL(t, `{ me { id role } }`, testToken(t, "999", 0), respondJSON(`{}`))
	if !strings.Contains(body, "UNAUTHENTICATED") {
		t.Fatalf("deleted user should be rejected: %s", body)
	}
	body, _ = runGraphQL(t, `{ me { id role } }`, testToken(t, "1", 0), respondJSON(`{}`))
	if !strings.Contains(body, `"role":"ADMIN"`) {
		t.Fatalf("role should come from the backend: %s", body)
	}
}

func TestInternalErrorsAreMasked(t *testing.T) {
	// Close the connection mid-request: the Go error contains the upstream address.
	body, _ := runGraphQL(t, `{ game(id:"1") { id } }`, "", func(w http.ResponseWriter, _ *http.Request) {
		hijacker, _ := w.(http.Hijacker)
		conn, _, _ := hijacker.Hijack()
		_ = conn.Close()
	})
	if !strings.Contains(body, internalErrorMessage) || !strings.Contains(body, "INTERNAL_SERVER_ERROR") || strings.Contains(body, "127.0.0.1") {
		t.Fatalf("expected masked error, got %s", body)
	}

	// Backend 5xx keeps its classification but hides the backend's message.
	body, _ = runGraphQL(t, `{ game(id:"1") { id } }`, "", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = io.WriteString(w, `{"message":"relation \"games\" does not exist"}`)
	})
	if strings.Contains(body, "relation") || !strings.Contains(body, "UPSTREAM_SERVICE_ERROR") {
		t.Fatalf("expected hidden 5xx detail, got %s", body)
	}

	// Validation errors are still descriptive.
	body, _ = runGraphQL(t, `{ game(id:"1") { nope } }`, "", respondJSON(`{}`))
	if !strings.Contains(body, "nope") {
		t.Fatalf("validation errors should stay visible: %s", body)
	}
}

func TestPasswordChangeReturnsFreshToken(t *testing.T) {
	body, calls := runGraphQL(t, `mutation { updateServiceUserPassword(id:"42",input:{currentPassword:"old-password",newPassword:"new-password"}) { token user { id } } }`, testToken(t, "42", 0), respondJSON(serviceUserJSON))
	if strings.Contains(body, `"errors"`) || !strings.Contains(body, `"token":"ey`) {
		t.Fatalf("expected a fresh token: %s", body)
	}
	if len(calls) != 1 || calls[0].path != "/users/42/password" {
		t.Fatalf("unexpected calls: %+v", calls)
	}
}

func TestIntrospectionDisabledByDefault(t *testing.T) {
	body, _ := runGraphQL(t, `{ __schema { queryType { name } } }`, "", respondJSON(`{}`))
	if !strings.Contains(body, "introspection disabled") {
		t.Fatalf("introspection should be off without ServerOptions.Introspection: %s", body)
	}
}
