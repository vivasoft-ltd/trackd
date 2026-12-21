# Security Policy

## Supported versions

trackd is pre-1.0. Security fixes are made on `main` and released in the next patch of the **latest minor version** only.

| Version | Supported |
|---------|-----------|
| Latest `0.x` minor | ✅ |
| Older versions | ❌ |

## Reporting a vulnerability

**Please do not report security vulnerabilities through public issues, discussions or pull requests.**

Report them privately through **[GitHub private vulnerability reporting](https://github.com/vivasoft-ltd/trackd/security/advisories/new)**. If you cannot use GitHub, email **[contact@vivasoftltd.com](mailto:contact@vivasoftltd.com)** with `[trackd security]` in the subject.

Please include:

- a description of the issue and its impact;
- the version (`trackd --version`) or commit;
- steps to reproduce, or a proof of concept;
- any suggested fix (optional).

### What to expect

| When | What |
|------|------|
| Within 3 working days | We acknowledge your report |
| Within 10 working days | We confirm the issue (or explain why it is not one) and share a plan |
| When fixed | We release a patch, publish a GitHub Security Advisory, and credit you unless you prefer otherwise |

We ask that you give us reasonable time to release a fix before disclosing publicly. We will not take legal action against good-faith research that follows this policy, avoids privacy violations and service disruption, and only uses accounts and data you own or have permission to use.

## Security model

trackd is designed to sit **behind your own backend**. Read this before deploying it.

- **One AppKey for the whole server.** It is set with the `APP_KEY` environment variable (at least 32 characters) and sent in the `AppKey` header. Anyone holding it can read and change **every group**. Keep it on your backend only; never ship it to phones or browsers.
- **Groups separate data; they are not a security boundary.** Your backend decides which of your users can see which group.
- **Browsers use track tokens.** For live tracking, your backend requests a track token (an HS256 JWT signed with the AppKey, valid for 60 seconds, bound to one group and member) and passes it to the browser. Rotating the AppKey invalidates all tokens.
- **Location data is personal data.** Pings are kept for 30 days by default (see `cmd/migrations/`). Make sure that fits your privacy obligations.

See [ADR 0005](docs/adr/0005-app-key-and-track-tokens.md) for the reasoning.

## Known limitations

These are known and tracked on the [roadmap](ROADMAP.md). Plan your deployment around them:

| Area | Limitation | Mitigation until fixed |
|------|------------|------------------------|
| PostgreSQL | The connection uses `sslmode=disable` | Keep the database on a private network; do not expose it publicly |
| KeyDB | No password or TLS support in the client config | Keep KeyDB on a private network; do not publish its port |
| TLS | The server speaks plain HTTP | Terminate TLS at a load balancer, ingress or reverse proxy |
| Credentials in `deploy/` | The Compose manifests contain a **development-only** database password (`trackd_dev`) | Replace it, and move it to a secret, for any shared or production environment |
| Rate limiting | `app.ip_rate_limit` is per client IP and in-memory per replica | Add rate limiting at your gateway for multi-replica deployments |
| Proxies | `X-Forwarded-For` is ignored unless the peer is listed in `app.trusted_proxies` | Configure your proxy CIDRs to get per-client IPs behind a proxy |

## Hardening checklist for deployers

- [ ] Generate the AppKey with `openssl rand -hex 32` and store it in a secret manager.
- [ ] Put TLS in front of the server.
- [ ] Keep PostgreSQL and KeyDB on a private network.
- [ ] Replace the development database password.
- [ ] Set `app.mode: PROD` (disables SQL query logging).
- [ ] Rotate the AppKey periodically and whenever someone with access leaves.
