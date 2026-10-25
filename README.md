# Game Rate Gateway

Barebones Go GraphQL gateway for a game rating app.

## Responsibilities

- Public GraphQL API via gqlgen.
- End-user auth: signup/login against Game Rate Service users, JWT issuance and validation.
- Authorization: catalog mutations need role `ADMIN`; account mutations need the user themselves (or an admin).
- Each authenticated request re-checks the user's role and `token_version` (cached for `AUTH_USER_CACHE_TTL`, 30s by default), so demotions, deletions and password changes take effect quickly.
- Resolver calls to backend REST services with `x-secret`, `user-id`, and `role` headers.
- Named service registry so the gateway can call multiple services, such as `game-service` and `game-language-service`.
- Browser-ready CORS, structured GraphQL errors, and frontend pagination metadata.

## Run

```bash
cp .env.example .env
go mod tidy
go run ./cmd/server
```

The gateway loads `.env` automatically and preserves any variables already set by the shell. Change `PORT` in `.env` when the default port is occupied.

With `APP_ENV=development`, GraphQL Playground runs at `http://localhost:8080/` and introspection is enabled. With any other `APP_ENV`, both are off and the gateway refuses to start unless `JWT_SECRET` and `GAME_SERVICE_SHARED_SECRET` are set to non-placeholder values of at least 32 characters.

Other safeguards: HTTP server timeouts, a 1 MiB request body limit, a query complexity limit (`GRAPHQL_MAX_COMPLEXITY`, default 500), and internal errors (network failures, timeouts) are logged and returned as `Internal server error` with code `INTERNAL_SERVER_ERROR`. Frontend applications should send requests to `http://localhost:8080/graphql`. The older `/query` path remains available as an alias.

The gateway health endpoint is `GET http://localhost:8080/health`.

## Generate GraphQL Code

After editing `graph/schema.graphqls`:

```bash
go run github.com/99designs/gqlgen generate
```

## Services

Configured services live in [internal/config/config.go](/Users/berfinbaybars/Desktop/Coding/Game%20Rate%20Gateway/internal/config/config.go) and use the reusable client in [internal/services/registry.go](/Users/berfinbaybars/Desktop/Coding/Game%20Rate%20Gateway/internal/services/registry.go).

The first configured services are:

- `game-service` via `GAME_SERVICE_BASE_URL`
- `game-language-service` via `GAME_LANGUAGE_SERVICE_BASE_URL`

The current game service is mounted at `/api/v1` and expects its shared secret in `x-secret-gr8`, so local configuration defaults to:

```env
GAME_SERVICE_BASE_URL=http://localhost:3000/api/v1
GAME_SERVICE_SECRET_HEADER=x-secret-gr8
CORS_ALLOWED_ORIGINS=http://localhost:3000,http://localhost:5173
```

To add another backend service:

1. Add a service name constant in `internal/services/registry.go`.
2. Add its env-backed config in `internal/config/config.go`.
3. Add a typed wrapper method in the service adapter that owns that domain, or create a new adapter package if it is a new domain.

## Game Service Endpoints Exposed

This gateway currently expects REST endpoints shaped like:

- `GET /games?page=&limit=`
- `GET /games/{id}`
- `POST /games`
- `POST /games/{id}`
- `DELETE /games/{id}`
- `GET /developers?page=&limit=`
- `GET /developers/{id}`
- `POST /developers`
- `POST /developers/{id}`
- `DELETE /developers/{id}`
- `GET /publishers?page=&limit=`
- `GET /publishers/{id}`
- `POST /publishers`
- `POST /publishers/{id}`
- `DELETE /publishers/{id}`
- `GET /users?page=&limit=`
- `GET /users/{id}`
- `POST /users`
- `POST /users/{id}`
- `POST /users/{id}/password`
- `DELETE /users/{id}`


## Expected Game Language Service Endpoints

- `GET /games/{id}/languages`

GraphQL query:

```graphql
query {
  gameLanguages(gameId: "1") {
    id
    language
    title
  }
}
```

Authenticated calls include:

- the service-specific shared-secret header (`x-secret-gr8` for the current game service)
- `user-id: <authenticated user id>`
- `role: USER|ADMIN`

## Frontend Contract

List queries return `total`, `page`, `limit`, `totalPages`, `hasNextPage`, `hasPreviousPage`, and `data`. Detail queries return `null` when the service returns a 404.

GraphQL errors include a stable `extensions.code` such as `BAD_USER_INPUT`, `UNAUTHENTICATED`, `FORBIDDEN`, `NOT_FOUND`, `CONFLICT`, or `UPSTREAM_SERVICE_ERROR`. Service errors also identify the backend in `extensions.service`.

Send the gateway JWT on authenticated mutations:

```http
Authorization: Bearer <token>
```

Ready-to-use operations are in [docs/frontend.graphql](/Users/berfinbaybars/Desktop/Coding/Game%20Rate%20Gateway/docs/frontend.graphql).

Authorization rules:

- Catalog mutations (games, developers, publishers, genres, platforms) and `createServiceUser` require `ADMIN` (`FORBIDDEN` otherwise).
- `serviceUsers` is admin-only. `serviceUser(id)` is public, but `email` is `null` unless the viewer is that user or an admin.
- `updateServiceUser` and `deleteServiceUser` require the user themselves or an admin.
- `updateServiceUserPassword` is self-only. It revokes all existing tokens and returns a new `AuthPayload` with a fresh token.
- `signup` returns `CONFLICT` for a taken email; other validation errors keep the backend's message as `BAD_USER_INPUT`.

Promote an admin directly in the database: `UPDATE users SET role = 'ADMIN' WHERE email = '...';`

## Known Service Issues

- Publishers, genres, and platforms are registered by the backend.
- The `game-language-service` repository was not present beside these projects, so its configured `/games/{id}/languages` contract could not be verified locally.

## Genres and platforms

Queries: `genre(id:)`, `genres(page:, limit:)`, `platform(id:)`,
`platforms(page:, limit:)`, `genreGames(id:, page:, limit:)`, and
`platformGames(id:, page:, limit:)`. Page results include totals and page navigation.

Authenticated mutations: `createGenre`, `updateGenre`, `deleteGenre`,
`createPlatform`, `updatePlatform`, and `deletePlatform`. Update inputs distinguish
omitted nullable metadata (preserve) from explicit `null` (clear). The backend
validates field lengths, positive reference IDs, unique names, and release years.

Game create/update inputs accept `genres: [{genreId: "1", isPrimary: true}]`
and `platforms: [{platformId: "2", releaseDate: "2026-10-01"}]`.
Omitted arrays preserve assignments; empty arrays clear them; supplied arrays
replace them atomically. GraphQL `null` arrays behave like omission. At most one
genre may be primary. Deleting a genre/platform removes its assignments and
preserves games. Existing game relation response fields remain compatible.

The REST client calls the corresponding `/genres` and `/platforms` CRUD routes
and `/:id/games` routes, forwarding the backend secret and authenticated identity.
Apply the backend's tracked primary-genre migration before deployment.

Run `go test ./...` for the gateway checks, including GraphQL HTTP requests against
a mocked backend. `go run github.com/99designs/gqlgen generate` regenerates the
schema execution code; resolver implementations are maintained manually with
`preserve_resolver: true`.

## Reviews and persistent identity

Signup/login use Game Rate Service users and credentials (`POST /users`, `POST /auth/verify`). JWT
subjects are database user IDs, so authenticated review ownership refers to the
same users as the review foreign keys. Signup keeps its existing email/password
input and generates a unique initial username; users can change it through the
existing profile update operation.

Public review queries are `review(id)`, `gameReviews(id, page, limit)`, and
`userReviews(id, page, limit)`. Authenticated mutations are `createReview(input)`,
`updateReview(id, input)`, and `deleteReview(id)`. The gateway forwards the verified
JWT identity to the backend; review inputs never accept an author ID.

```graphql
mutation {
  createReview(input: {gameId: "1", rating: 10, content: "Great"}) {
    id rating author { id username avatarUrl }
  }
}
```

Ratings are GraphQL `Int` values from 1–10. Update inputs distinguish omitted
fields from explicit null: omitting content preserves it, `content: null` clears
it, and `rating: null` is invalid. Review authors exclude email and credentials.
`Game.reviewCount` and `Game.averageRating` expose backend summaries; an unrated
game has count zero and null average. Averages may be fractional.

The backend's integer-rating migration must be applied before using review
operations. Run `go test ./...` to verify gateway behavior and authentication.
