# gobacktmpl

A Go backend template with OAuth2 authentication, JWT sessions, and PostgreSQL — batteries included.

## Features

- **OAuth2 with PKCE** — Google provider out of the box, extensible to others
- **JWT + Refresh Token Rotation** — Cookie-based sessions with secure token lifecycle
- **Auth Middleware** — `RequiresAuth` middleware with user ID context injection
- **PostgreSQL** — pgx driver with sqlc for type-safe queries
- **Graceful Shutdown** — Signal handling with configurable timeout
- **Dev Tooling** — mise task runner, Air hot-reload, goose migrations, Docker Compose

## Prerequisites

- [Go 1.26+](https://go.dev/dl/)
- [mise](https://mise.jdx.dev/) (task runner)
- [Air](https://github.com/air-verse/air) (hot-reload)
- [goose](https://github.com/pressly/goose) (migrations)
- [sqlc](https://sqlc.dev/) (query codegen)
- [mockery](https://vektra.github.io/mockery/v3.0/) (mock codegen)
- [Docker](https://www.docker.com/) (PostgreSQL)

## Getting Started

1. **Clone and configure:**
   ```bash
   cp .env.example .env
   ```
   Edit `.env` with your values (see [Environment Variables](#environment-variables)).

2. **Run:**
   ```bash
   mise run start
   ```
   This starts PostgreSQL via Docker Compose, runs migrations, generates sqlc/mockery code, and launches the app with hot-reload.

3. **Test:**
   ```bash
   mise run test
   ```

## Environment Variables

| Variable | Description | Example |
|----------|-------------|---------|
| `POSTGRES_DB` | Database name | `postgres` |
| `POSTGRES_USER` | Database user | `postgres` |
| `POSTGRES_PASSWORD` | Database password | `password` |
| `POSTGRES_PORT` | Database port | `5432` |
| `DATABASE_URL` | Full connection string | `postgres://postgres:password@localhost:5432/postgres?sslmode=disable` |
| `GOOGLE_CLIENT_ID` | Google OAuth client ID | — |
| `GOOGLE_CLIENT_SECRET` | Google OAuth client secret | — |
| `GOOGLE_REDIRECT_URL` | OAuth callback URL | `http://localhost:8000/auth/google/callback` |
| `JWT_SECRET` | HMAC signing key (min 32 chars) | — |

## Available Tasks

| Command | Description |
|---------|-------------|
| `mise run start` | Start everything (Docker + Air) |
| `mise run setup` | Start Docker Compose only |
| `mise run stop` | Stop Docker Compose |
| `mise run full-stop` | Stop Docker Compose and remove volumes |
| `mise run migrate-up` | Run pending migrations |
| `mise run migrate-down` | Roll back all migrations |
| `mise run create-migration <name>` | Create a new migration file |
| `mise run test [pkg]` | Run tests (default: `./...`) |

## Project Structure

```
.
├── cmd/rest/
│   ├── main.go                  # Entry point, dependency wiring
│   ├── config/                  # Configuration loading & validation
│   ├── handlers/                # HTTP handlers (auth, users, etc.)
│   ├── middleware/              # HTTP middleware (auth, logging, etc.)
│   ├── server/                  # HTTP server setup, routing, lifecycle
│   └── util/                    # Helper utilities (e.g., context keys)
├── internal/
│   ├── app.go                   # Core application struct and setup
│   ├── auth/                    # Auth business logic, JWT, OAuth providers
│   ├── data/                    # Data access layer, sqlc code, store interfaces
│   └── errs/                    # Domain error types
├── sql/
│   ├── migrations/              # goose SQL migrations
│   └── queries/                 # sqlc query definitions
├── config.yml                   # Server config (address, timeouts, etc.)
├── .env.example                 # Environment variable template
├── Dockerfile                   # Multi-stage production build
├── docker-compose.yml           # Containers for local dev
├── mise.toml                    # Task definitions
├── .air.toml                    # Hot-reload config
└── sqlc.yml                     # sqlc code generation config
```

## API Routes

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| `GET` | `/auth/{provider}` | No | Initiate OAuth flow |
| `GET` | `/auth/{provider}/callback` | No | OAuth callback |
| `POST` | `/auth/refresh` | No | Rotate refresh token |
| `POST` | `/auth/signout` | No | Sign out, delete tokens |
| `GET` | `/users/me` | Yes | Get authenticated user |

## Adding a New OAuth Provider

1. Create `internal/auth/providers/github.go` (use `google.go` as reference)
2. Register it in `main.go`:
   ```go
   oauthProviders := map[string]auth.OAuthProvider{
       "google": providers.NewGoogleProvider(...),
       "github": providers.NewGitHubProvider(...),
   }
   ```
3. The `/auth/github` and `/auth/github/callback` routes work automatically.

## Adding a Protected Route

```go
func (srv *Server) setupUserRoutes() {
    srv.router.Group(func(r chi.Router) {
        r.Use(auth.RequiresAuth(srv.jwtManager))
        r.Get("/users/me", users.HandleGetMe(srv.userStore))
        r.Put("/users/me", users.HandleUpdateMe(srv.userStore)) // new
    })
}
```

Use `util.UserIDFromContext(r.Context())` in the handler to get the authenticated user's ID.
