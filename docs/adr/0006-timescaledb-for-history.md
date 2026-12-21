# 0006. TimescaleDB for ping history

**Status:** Accepted

## Context

Pings are append-only, arrive in time order, and are read back by time range for a member or a group. Old data is rarely read and eventually deleted.

## Decision

- Store groups, members and pings in PostgreSQL with the TimescaleDB extension. `pings` is a hypertable on `received_at` with 6-hour chunks (`cmd/migrations/00001_initial_migration.sql`).
- The primary key is `(group_id, member_id, received_at)`, and there is one extra index `(group_id, received_at, member_id)` for group history. Default hypertable indexes are turned off, so each write maintains only these two.
- Chunks are compressed after 2 days (segmented by member and group) and dropped after 30 days.
- History is paginated with a time cursor (`next_cursor`), not offsets.
- Schema changes are goose migrations embedded in the binary and run with `trackd migrate`.

## Consequences

- It's plain SQL and plain PostgreSQL tooling, with time-series storage and retention handled by the database.
- Retention is fixed in the migration. Changing it means a new migration.
- The deployment needs the TimescaleDB image, not stock PostgreSQL.
