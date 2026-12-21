# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html). While the version is below 1.0, a minor release may contain breaking changes; they are always marked **BREAKING** with migration notes.

## [Unreleased]

## [0.1.0] - 2026-12-21

First public release.

### Added

- Multi-tenant groups and members with metadata, and group-scoped access checks on every member request.
- Ping ingest through a capped KeyDB queue with a batch writer to TimescaleDB. A full queue answers `503 Service Unavailable` with `Retry-After`.
- Ping history for a member or a group by time range, with cursor pagination and page-size limits.
- Live tracking over WebSockets, fanned out across replicas through one KeyDB pub/sub subscription per replica.
- Short-lived JWT track tokens so browsers can open live tracking without the AppKey.
- Configurable HTTP server timeouts and per-request deadlines that reach PostgreSQL and KeyDB.
- `trackd --version`, with version and commit set at build time.
- Docker Compose deployment manifests.
- CI (vet, golangci-lint, race tests, docs build, Docker build), security scans (gitleaks, govulncheck, Trivy, CodeQL, dependency review), release workflow publishing images to GHCR, and Dependabot.
- Architecture Decision Records in `docs/adr/`.

### Security

- The AppKey is read only from the `APP_KEY` environment variable, must be at least 32 characters, and is redacted from logs.
- Request logs record the path without the query string, so track tokens are not logged.
- Dependencies updated to fix known vulnerabilities in pgx, Echo, go-redis, `golang.org/x/net` and `golang.org/x/text`.

[Unreleased]: https://github.com/vivasoft-ltd/trackd/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/vivasoft-ltd/trackd/releases/tag/v0.1.0
