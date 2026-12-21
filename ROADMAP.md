# Roadmap

This is where trackd is heading. It is a direction, not a promise of dates. If you want to work on something here, comment on its issue (or open one) first so we can agree on the design; see [CONTRIBUTING.md](CONTRIBUTING.md#discuss-your-design-before-implementation).

Items are grouped by what they serve. Within a group, earlier items are more likely to come first.

## Toward v1.0: production hardening

- [ ] **Health and readiness endpoints** (`/healthz`, `/readyz`) that skip AppKey auth, wired into Compose healthchecks.
- [ ] **TLS to PostgreSQL.** Make `sslmode` (and CA/cert paths) configurable instead of the hardcoded `sslmode=disable`.
- [ ] **KeyDB authentication and TLS.** Add password/ACL user and TLS options to `network_cache`.
- [ ] **Metrics endpoint.** Prometheus metrics for requests, queue depth, writer batches and tracker subscribers.
- [ ] **Config from the environment** for every secret (DB password), not only `APP_KEY`.
- [ ] **API freeze.** Review the endpoint shapes once (for example `POST` used for reads with a body), document the result, and commit to compatibility from v1.0.

## Developer experience and reference quality

- [ ] **Integration tests** against real TimescaleDB and KeyDB using `testcontainers-go`, run in CI.
- [ ] **OpenAPI spec** for the HTTP API, checked in CI against the handlers, with `docs/API.md` generated from it or checked against it.
- [ ] **Published load-test harness** with reproducible numbers, so performance claims can be checked.
- [ ] **Tracing** with OpenTelemetry from HTTP through PostgreSQL and KeyDB.
- [ ] **Example client** (a small web page that shows live tracking with a track token).

## Features under consideration

These need discussion before anyone starts on them:

- Scoped or per-group API keys, so a leaked key does not expose every group (see [ADR 0005](docs/adr/0005-app-key-and-track-tokens.md)).
- Configurable retention and compression per deployment, instead of fixed values in the migration.
- Group-level live tracking (one WebSocket for every member of a group).
- Geofencing events.

## Done

Shipped items move to the [CHANGELOG](CHANGELOG.md).
