# Event Manager API

A small, clean REST API for creating and managing events and users. Built with Go, Gin, and PostgreSQL. Includes JWT authentication for protected routes.

## Features

- CRUD for Events
- User signup and login (bcrypt password hashing)
- JWT-based authentication for protected routes
- Attendee registration endpoints
- Simple DB migration on startup (creates tables if missing)

## Tech stack

- Go
- Gin (HTTP framework)
- PostgreSQL (database)
- github.com/golang-jwt/jwt/v5 (JWT)
- bcrypt (password hashing)
- godotenv for local env files

## Repository layout

- `main.go` — application entrypoint
- `db/` — database initialization and migrations
- `models/` — repositories and data models (Event, User)
- `handlers/` — HTTP handlers
- `routes/` — route registration
- `middleware/` — auth and request-related helpers
- `utils/` — utilities (JWT generation, validation helpers)

## Getting started (local)

Prerequisites:

- Go 1.20+ installed
- PostgreSQL running (or adjust `DB_*` env vars to match your instance)

1. Copy `.env.example` to `.env` and update values:

```env
# example
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=event_manager
DB_SSLMODE=disable
JWT_SECRET=replace_with_a_secret
TRUSTED_PROXIES=127.0.0.1,::1
GIN_MODE=debug
PORT=8080
```

2. Start PostgreSQL and ensure the `DB_*` connection in `.env` is reachable.

3. Run the app (zsh):

```bash
export $(cat .env | xargs) # optional: load env into shell
go run .
```

The server runs on `:8080` by default.

## Important environment variables

- `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_SSLMODE` — Postgres connection
- `JWT_SECRET` — secret key used to sign JWTs. Must be set in production.
- `TRUSTED_PROXIES` — comma-separated list of trusted proxy IPs (avoid `*`). Example: `127.0.0.1,::1`.
- `GIN_MODE` — `release` for production to reduce log noise.

## Database migrations

On startup the app runs a lightweight `CREATE TABLE IF NOT EXISTS` migration for the `events` and `users` tables. For production you should use a proper migration tool (migrate, goose, or similar) and versioned SQL migrations.

## API — endpoints and examples

All endpoints accept and return JSON. Protected endpoints require an `Authorization: Bearer <token>` header.

Auth (users)

- `POST /signup` — create user
  - payload: `{ "email": "you@example.com", "password": "secret" }`
  - returns: 201 + created user (password omitted)
- `POST /login` — authenticate
  - payload: `{ "email": "you@example.com", "password": "secret" }`
  - returns: `{ "token": "<jwt>" }`

Events

- `GET /events` — list events (public)
- `GET /events/:id` — get event by id (public)
- `POST /events` — create event (protected)
  - sample payload:
    ```json
    {
      "name": "Weekly Meetup",
      "description": "Community meetup",
      "location": "Zoom",
      "datetime": "2025-09-01T19:00:00Z"
    }
    ```
- `PUT /events/:id` — update event (protected, must be owner)
- `DELETE /events/:id` — delete event (protected, must be owner)

Attendees / registration

- `POST /events/:id/register` — register authenticated user to the event
- `DELETE /events/:id/unregister` — unregister authenticated user
- `GET /events/:id/attendees` — list attendees (returns users without password)

Example: signup, login, create event (curl)

```bash
# signup
curl -s -X POST http://localhost:8080/signup \
  -H "Content-Type: application/json" \
  -d '{"email":"me@example.com","password":"pass123"}'

# login -> get token
TOKEN=$(curl -s -X POST http://localhost:8080/login -H "Content-Type: application/json" -d '{"email":"me@example.com","password":"pass123"}' | jq -r .token)

# create event
curl -s -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"name":"Test","description":"desc","location":"here","datetime":"2025-09-01T19:00:00Z"}'
```

Notes about JWT and user IDs

- Tokens use `jwt.RegisteredClaims.Subject` to store the user ID as a decimal string. The server parses it and stores `userID` in Gin context for handlers.
- To avoid owner spoofing, the `UpdateEvent` and `DeleteEvent` handlers verify that the token user id matches the event owner.

Security notes

- Do not commit `.env` to version control (there is a `.gitignore` entry). Use environment variables in production.
- Always set `JWT_SECRET` to a secure random value in production.
- Configure `TRUSTED_PROXIES` properly for your deployment environment instead of trusting all proxies.

Development & tests

- Add unit tests in `_test.go` files and run `go test ./...`.

Contributing

- Open issues or pull requests. Keep changes small and focused. Follow idiomatic Go style.

License

- This project is provided as-is. Add a LICENSE file if you plan to open-source it.

---

If you want, I can add a minimal `Makefile` or `docker-compose.yml` to simplify local development and testing. Which would help most?
