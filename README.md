# Chirpy

A Twitter-like REST API built in Go as part of [Boot.dev's HTTP Servers in Go](https://www.boot.dev/) course.

> **Note:** This is a learning project built incrementally lesson by lesson. The somewhat chaotic file and code layout reflects that learning process rather than a polished production architecture. All Go code, SQL queries, migrations, and tests were written by hand—AI agents were used only to write and polish this `README.md`.

## What It Does & What I Focused On

Chirpy is a backend HTTP server with user accounts, authentication, microblog posts ("chirps"), basic admin metrics, and a webhook integration for upgrading users to "Chirpy Red."

While following the course, I intentionally leaned on **modern Go and PostgreSQL defaults** wherever possible instead of older patterns or extra third-party packages:

- **Go 1.27+** standard library features: `encoding/json/v2`, stdlib `uuid`, and `net/http` method + path parameter routing (`GET /api/chirps/{chirpID}`).
- **PostgreSQL 18+** native `uuidv7()` primary key defaults.
- **Argon2id** (`github.com/alexedwards/argon2id`) for password hashing.
- **JWT + Refresh Tokens** (`github.com/golang-jwt/jwt/v5`): 1-hour access tokens paired with 60-day database-backed refresh tokens that can be revoked.
- **Type-safe SQL** generated with [`sqlc`](https://sqlc.dev/) and schema migrations managed with [`goose`](https://github.com/pressly/goose).

## Prerequisites

- **Go 1.27+** (required for `encoding/json/v2` and stdlib `uuid`)
- **PostgreSQL 18+** (required for `uuidv7()` in migrations)
- **[Goose](https://github.com/pressly/goose)** (to apply database migrations)
- **[sqlc](https://sqlc.dev/)** *(optional—only needed if you modify SQL queries/schema)*

## Installation & Running Locally

1. **Clone the repository:**

   ```bash
   git clone https://github.com/ppieniazek/chirpy.git
   cd chirpy
   ```

2. **Create a PostgreSQL database** (for example, `chirpy`).

3. **Create a `.env` file** in the project root:

   ```env
   DB_URL="postgres://user:password@localhost:5432/chirpy?sslmode=disable"
   PLATFORM="dev"
   TOKEN_SECRET="replace-with-a-random-secret"
   POLKA_KEY="replace-with-a-webhook-api-key"
   ```

   *Tip: You can generate a random `TOKEN_SECRET` with `openssl rand -base64 64`.*
   *All four environment variables are required at startup.*

4. **Run database migrations:**

   ```bash
   goose -dir sql/schema postgres "$DB_URL" up
   ```

5. **Start the server:**

   ```bash
   go run .
   ```

   The server listens on `http://localhost:8080`.

## API Endpoints

| Method | Path | Auth | Description |
| :--- | :--- | :--- | :--- |
| `GET` | `/app/` | None | Serves static files and increments the visit counter |
| `GET` | `/api/healthz` | None | Health check (`200 OK`) |
| `POST` | `/api/users` | None | Register a new user (`email`, `password`) |
| `PUT` | `/api/users` | `Bearer <JWT>` | Update the authenticated user's credentials |
| `POST` | `/api/login` | None | Log in and receive a JWT access token (1h) + refresh token (60d) |
| `POST` | `/api/refresh` | `Bearer <Refresh Token>` | Issue a new JWT access token from a valid refresh token |
| `POST` | `/api/revoke` | `Bearer <Refresh Token>` | Revoke an active refresh token |
| `GET` | `/api/chirps` | None | List chirps (supports `?author_id=<uuid>` and `?sort=asc\|desc`) |
| `GET` | `/api/chirps/{chirpID}` | None | Get a single chirp by UUID |
| `POST` | `/api/chirps` | `Bearer <JWT>` | Create a chirp (140-char max, basic profanity filter) |
| `DELETE` | `/api/chirps/{chirpID}` | `Bearer <JWT>` | Delete a chirp owned by the authenticated user |
| `POST` | `/api/polka/webhooks` | `ApiKey <POLKA_KEY>` | Handle `user.upgraded` webhook events (Chirpy Red) |
| `GET` | `/admin/metrics` | None | HTML page showing `/app/` hit count |
| `POST` | `/admin/reset` | `PLATFORM=dev` | Delete all users and reset hit count (dev only) |

## Development Commands

- **Run unit tests:**

  ```bash
  go test ./...
  ```

- **Regenerate `sqlc` database code** (after editing files in `sql/queries/` or `sql/schema/`):

  ```bash
  sqlc generate
  ```

- **Roll back the latest migration:**

  ```bash
  goose -dir sql/schema postgres "$DB_URL" down
  ```
