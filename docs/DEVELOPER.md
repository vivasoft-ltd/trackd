# Developer Guide

This guide explains how the trackd code is organized and how to work on it. Read the [README](../README.md) first to get the project running.

---

## The big picture

The code is split into **layers**. Each layer has one job, and it only calls the layer below it.

```text
cmd         starts the app and connects all the parts
 ↓
server      HTTP: reads requests, sends responses
 ↓
service     business rules
 ↓
repository  saves and loads data (database, cache)
```

All layers share the basic types in `internal/domain` (like `Group`, `Member`, `Ping`).

Why layers? Because each part stays small and easy to test. You can test a service without a real database by giving it a fake one.

---

## Folders

### `cmd/` — commands

The program has three commands:

| Command | What it does |
|---------|--------------|
| `serve` | Starts the server |
| `migrate` | Creates or updates the database tables |
| `healthcheck` | Used by Docker to check that the server is alive |

`cmd/server.go` is the best file to read first. It creates every part by hand and connects them. Then it runs three things side by side: the HTTP server, the ping writer, and the live tracker. When you press Ctrl+C, it stops all three cleanly.

The SQL files for the database are in `cmd/migrations/`.

### `config/` — settings

Reads the YAML config file (for example `config/default_config.yaml`). The secret AppKey is **not** in the file. It comes from the `APP_KEY` environment variable.

The server checks the config when it starts and stops with a clear error if something is wrong. For example, the AppKey must be at least 32 characters.

### `internal/domain/` — basic types

- The main types: `Group`, `Member`, `Ping`, and pagination.
- The errors that decide the HTTP status code: `ErrValidation`, `ErrNotFound`, `ErrForbidden`, `ErrUnauthorized`, `ErrUnavailable`.

This package does not import any other package from the project.

### `internal/server/` — HTTP

| File | What it does |
|------|--------------|
| `http.go` | Creates the server and starts it |
| `endpoints.go` | The list of routes |
| `middlewares.go` | Checks the AppKey and track tokens |
| `handlers.go` | One function per route, plus the WebSocket |
| `request.go` | Checks that requests are valid |
| `response.go` | Turns errors into HTTP status codes |
| `track_token.go` | Creates short-lived tokens for live tracking |

### `internal/service/` — business rules

| Type | What it does |
|------|--------------|
| `EntityService` | Creates and manages groups and members |
| `PingService` | Accepts new pings and reads ping history |
| `Tracker` | Sends live pings to everyone watching a member |

### `internal/repository/` — storage

| Type | Where data lives | What it does |
|------|------------------|--------------|
| `EntityRepo` | Database | Saves groups and members |
| `PingRepo` | Database | Saves and reads pings |
| `PingQueue` | KeyDB | A queue of pings waiting to be saved |
| `PingBus` | KeyDB | Sends live pings to every server copy |
| `MemberCache` | Memory | Remembers which group a member is in |

### `internal/worker/` — background jobs

`PingWriter` takes pings from the queue and saves them to the database, up to 100 at a time.

### `internal/client/` — connections

Opens the database and KeyDB connections and checks that they work.

---

## What happens when a ping arrives

```text
1. Your backend sends   POST /new/ping   with the AppKey.
2. The server checks the request.
3. PingService checks that the member is in that group.
   (It looks in the memory cache first, then the database.)
4. The ping goes into the queue in KeyDB.
   If the queue is full, the server answers 503 "try again later".
5. The ping is also sent out as a live update.
6. The server answers right away. It does not wait for the database.
7. In the background, PingWriter saves queued pings to the database in batches.
```

Why a queue? Saving many small rows one by one is slow. The queue lets the server answer fast, and the worker saves pings in groups.

## What happens with live tracking

```text
1. Your backend asks for a track token:
   POST /group/:group_id/member/:member_id/track/token
2. Your backend gives the token to the browser.
3. The browser opens a WebSocket:
   GET /group/:group_id/member/:member_id/track?token=...
4. Every server copy listens for live pings in KeyDB.
5. When a ping arrives for that member, the server sends it to the browser.
```

Because the live pings go through KeyDB, it does not matter which server copy received the ping or which copy the browser is connected to.

---

## How to add a feature

Work from the inside out:

1. **Types:** add or change types in `internal/domain/` if you need to.
2. **Business rules:** write the logic in `internal/service/`.
3. **Storage:** add the database code in `internal/repository/`.
4. **HTTP:** add the route in `endpoints.go`, the handler in `handlers.go`, and request checks in `request.go`.
5. **Connect it:** create the new parts in `cmd/server.go`.
6. **Test it:** add tests next to the code (`*_test.go`).

---

## Rules we follow

Reviewers check these. The reasons are written down in the [design decisions](adr/README.md).

### 1. Small interfaces, defined where they are used

A service says exactly what it needs, and nothing more. For example, `PingService` only needs to add a ping to a queue:

```go
// internal/service/ping.go
type PingQueue interface {
    Enqueue(ctx context.Context, p domain.Ping) (bool, error)
}
```

The real queue in `repository` has more methods, but the service does not care. In tests, a tiny fake is enough.

### 2. Pass `ctx` first

Every function that talks to the database, cache or network takes `ctx context.Context` as its first parameter. This way, when a request is cancelled or times out, the database call stops too.

### 3. Errors: wrap them, and log them only once

Add context when you return an error:

```go
return fmt.Errorf("save ping: %w", err)
```

If the error should change the HTTP status, wrap a domain error:

```go
return fmt.Errorf("%w: member does not belong to group", domain.ErrValidation)  // → 400
```

Do not log errors deep inside the code. `server/response.go` logs them once, at the end.

### 4. Two kinds of checks

- **Is the request well-formed?** (missing field, bad format) → `server/request.go`
- **Is it allowed by the business rules?** (member in the wrong group) → `service/`

### 5. Tests use fakes, not real servers

- Use **table-driven tests**: a list of cases, run in a loop.
- Replace the database and cache with small fakes.
- Do not call `time.Now()` or create random IDs directly in code you want to test. Pass them in (the code uses fields like `now` and `newID`), so tests always get the same result.

Good examples: [`internal/service/ping_test.go`](../internal/service/ping_test.go) and [`internal/server/handlers_test.go`](../internal/server/handlers_test.go).

---

## Database

Pings are stored in TimescaleDB, which is PostgreSQL with extra features for time-based data. The first migration ([`cmd/migrations/00001_initial_migration.sql`](../cmd/migrations/00001_initial_migration.sql)) sets up three things:

| SQL | What it means |
|-----|---------------|
| `create_hypertable('pings', ...)` | Splits the `pings` table into chunks by time, so time-range queries are fast |
| `add_compression_policy('pings', INTERVAL '2 days')` | Compresses pings older than 2 days to save disk space |
| `add_retention_policy('pings', INTERVAL '30 days')` | Deletes pings older than 30 days |

To change the database, add a new numbered SQL file in `cmd/migrations/`. Never edit an old one. The migrations are built into the program, and `go run . migrate` applies them.

---

## Logging

- The code uses Go's built-in `log/slog` package.
- Set the log level with `log_level` in the config file (`-4` = debug, `0` = info, `4` = warn, `8` = error).
- Every request is logged with its method, path, status and time taken. The query string is left out because it can contain a track token.
- The AppKey is never written to the logs.

---

## Security

- **AppKey:** API requests send it in the `AppKey` header. It gives access to all groups, so keep it on your backend only.
- **Groups:** every member request is checked against the member's group.
- **Track tokens:** browsers get a short-lived token instead of the AppKey.
- **SQL:** queries always use parameters, never string building.
- **Rate limit:** each client IP can make `app.ip_rate_limit` requests per second (100 by default). The `X-Forwarded-For` header is only trusted from proxies listed in `app.trusted_proxies`.

More in [SECURITY.md](../SECURITY.md).

---

## Build and release

| Command | What it does |
|---------|--------------|
| `make check` | vet, lint and tests with the race detector. Run this before you push. |
| `make cover` | Tests with a coverage report |
| `make vuln` | Scans dependencies for known security problems |
| `make VERSION=v1.2.3 build` | Builds the binary into `bin/` |
| `make help` | Lists every command |

- **CI** ([`ci.yml`](../.github/workflows/ci.yml)) runs on every pull request: go mod tidy check, vet, lint, race tests, the docs site build and a Docker build.
- **Security** ([`security.yml`](../.github/workflows/security.yml)) runs on every pull request and every week: secret scan (gitleaks), Go vulnerability scan, Docker image scan (Trivy), code scan (CodeQL) and a review of new dependencies. Local and test values that look like secrets are listed in [`.gitleaks.toml`](../.gitleaks.toml).
- **Release** ([`release.yml`](../.github/workflows/release.yml)): pushing a tag like `v1.2.3` builds the Docker image and publishes it to GitHub's container registry (`ghcr.io`).
- **Deploying:** see [DEPLOY.md](DEPLOY.md).

---

When you change how the code works, please update this guide in the same pull request.
