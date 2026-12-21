# 0002. Domain errors mapped to HTTP status in one place

**Status:** Accepted

## Context

Handlers, services and repositories can all fail. If each layer picks an HTTP status or logs the error, status codes drift apart, the same error is logged several times, and internal details (SQL errors, hostnames) leak into responses.

## Decision

- `internal/domain/errors.go` defines a few sentinel errors that carry meaning for the caller: `ErrValidation`, `ErrForbidden`, `ErrUnauthorized`, `ErrNotFound`, `ErrUnavailable`.
- Lower layers wrap them with context: `fmt.Errorf("%w: member does not belong to group", domain.ErrValidation)`. Errors that have no meaning for the caller are just wrapped with `%w`.
- `internal/server/response.go` is the **only** place that turns an error into a status code (`errors.Is`), and the only place that logs request errors. A 400 shows the error text. A 5xx shows a generic message and is logged once, with the request method and route.
- `ErrUnavailable` also sets `Retry-After` (see [0003](0003-queued-ingest-with-backpressure.md)).

## Consequences

- Adding a new failure mode means wrapping an existing sentinel, or adding one sentinel and one `case`.
- Clients never see internal error text for server errors.
- Every layer must wrap with `%w` (enforced by the `errorlint` linter), or the mapping silently falls through to 500.
