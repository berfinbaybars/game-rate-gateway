# Game Rate Gateway

Barebones Go GraphQL gateway for a game rating app.

## Responsibilities

- Public GraphQL API via gqlgen.
- End-user auth with signup/login, bcrypt password hashing, and JWT issuance.
- JWT validation middleware for frontend requests.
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

GraphQL Playground runs at `http://localhost:8080/`. Frontend applications should send requests to `http://localhost:8080/graphql`. The older `/query` path remains available as an alias.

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

Review operations are intentionally not in the GraphQL schema yet because `game-service` does not currently expose review routes.

## Expected Game Language Service Endpoints

- `GET /games/{id}/languages`

GraphQL query:

```graphql
query {
  gameLanguages(gameID: "1") {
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

The current auth store is process-local and is suitable only for development. Restarting the gateway clears accounts; persistent auth storage is the next production requirement.

## Known Service Issues

- Publishers, genres, and platforms are registered by the backend.
- `CreateUserDto` accepts `avatarUrl` while Prisma stores `avatar_url`. The gateway works around this by creating the user first and then applying the avatar through the update endpoint.
- The `game-language-service` repository was not present beside these projects, so its configured `/games/{id}/languages` contract could not be verified locally.

## Genres and platforms

Queries: `genre(id:)`, `genres(page:, limit:)`, `platform(id:)`,
`platforms(page:, limit:)`, `genreGames(id:, page:, limit:)`, and
`platformGames(id:, page:, limit:)`. Page results include totals and page navigation.

Authenticated mutations: `createGenre`, `updateGenre`, `deleteGenre`,
`createPlatform`, `updatePlatform`, and `deletePlatform`. Update inputs distinguish
omitted nullable metadata (preserve) from explicit `null` (clear). The backend
validates field lengths, positive reference IDs, unique names, and release years.

Game create/update inputs accept `genres: [{genreID: "1", isPrimary: true}]`
and `platforms: [{platformID: "2", releaseDate: "2026-10-01"}]`.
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

Production signup/login now use Game Rate Service users and credentials. JWT
subjects are database user IDs, so authenticated review ownership refers to the
same users as the review foreign keys. Signup keeps its existing email/password
input and generates a unique initial username; users can change it through the
existing profile update operation. Local test instances may still use the auth
service's in-memory implementation. Existing development accounts created only
in memory must sign up again against the persistent backend.

Public review queries are `review(id)`, `gameReviews(id, page, limit)`, and
`userReviews(id, page, limit)`. Authenticated mutations are `createReview(input)`,
`updateReview(id, input)`, and `deleteReview(id)`. The gateway forwards the verified
JWT identity to the backend; review inputs never accept an author ID.

```graphql
mutation {
  createReview(input: {gameID: "1", rating: 10, content: "Great"}) {
    id rating author { id username avatarURL }
  }
}
```

Ratings are GraphQL `Int` values from 1–10. Update inputs distinguish omitted
fields from explicit null: omitting content preserves it, `content: null` clears
it, and `rating: null` is invalid. Review authors exclude email and credentials.
`Game.review_count` and `Game.average_rating` expose backend summaries; an unrated
game has count zero and null average. Averages may be fractional.

The backend's integer-rating migration must be applied before using review
operations. Run `go test ./...` to verify gateway behavior and authentication.
