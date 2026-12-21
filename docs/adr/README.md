# Architecture Decision Records

Each record explains one design choice in trackd: what problem it solved, what was decided, and what it costs. They are short on purpose. Read them when you want to know *why* the code looks the way it does, or before you propose changing one of these choices.

| # | Decision | Where to look in the code |
|---|----------|---------------------------|
| [0001](0001-layered-layout-consumer-interfaces.md) | Layered layout with interfaces declared by the consumer | `internal/*`, `internal/service/*.go` |
| [0002](0002-domain-errors-mapped-once.md) | Domain errors mapped to HTTP status in one place | `internal/domain/errors.go`, `internal/server/response.go` |
| [0003](0003-queued-ingest-with-backpressure.md) | Ingest through a capped KeyDB queue and a batch writer | `internal/repository/pingqueue.go`, `internal/worker/ping_writer.go` |
| [0004](0004-live-tracking-over-pubsub.md) | Live tracking fan-out over KeyDB pub/sub | `internal/repository/pingbus.go`, `internal/service/tracker.go` |
| [0005](0005-app-key-and-track-tokens.md) | One AppKey for backends, short-lived JWTs for browsers | `internal/server/middlewares.go`, `internal/server/track_token.go` |
| [0006](0006-timescaledb-for-history.md) | TimescaleDB for ping history | `cmd/migrations/` |
| [0007](0007-manual-dependency-wiring.md) | Manual dependency wiring, no DI framework | `cmd/server.go` |

## Writing a new ADR

Copy the shape of an existing record: **Status**, **Context**, **Decision**, **Consequences**. Number it with the next free number and add it to the table above in the same pull request as the change it describes. A record that is replaced is not deleted: set its status to `Superseded by 00NN`.
