# 0001. Layered layout with interfaces declared by the consumer

**Status:** Accepted

## Context

The server has an HTTP API, business rules, two stores (PostgreSQL and KeyDB), an in-process cache and background workers. Without clear boundaries the HTTP handlers end up calling the database directly, and nothing can be tested without a running database.

## Decision

- Code lives under `internal/` so no other module can import it, in one package per layer: `server` (HTTP) → `service` (rules) → `repository` / `client` (storage and connections). `worker` holds background jobs. `domain` holds the shared types and errors and imports nothing from the project.
- Dependencies point one way only. A lower layer never imports a higher one.
- **Interfaces are declared by the package that uses them**, with only the methods it calls. For example `service.PingQueue` has `Enqueue` and nothing else, even though `repository.PingQueue` also has `Dequeue` and `Requeue`, which only `worker.PingQueue` asks for.
- Constructors take interfaces and return concrete types (`func NewPingService(...) *PingService`).

## Consequences

- Every layer is unit-tested with small hand-written fakes. No mocking library and no database are needed (`internal/service/*_test.go`, `internal/server/handlers_test.go`).
- The same concrete type can satisfy several narrow interfaces, so a consumer cannot reach methods it should not use.
- There are more small interface declarations than in a "one big interface per repository" style. That is intended.
