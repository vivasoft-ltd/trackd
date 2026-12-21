# 0005. One AppKey for backends, short-lived JWTs for browsers

**Status:** Accepted

## Context

trackd is a building block behind someone else's product. That product already has users, logins and permissions, and trackd should not duplicate them. Browsers still need to open a WebSocket for live tracking, and browser WebSockets cannot set custom headers.

## Decision

- The server has one secret, the **AppKey**, read only from the `APP_KEY` environment variable (at least 32 characters) and never from the config file. Every request must send it in the `AppKey` header (configurable with `app.app_key_header`).
- The AppKey is for the integrating **backend only**. It can reach every group, so groups separate data but are not a security boundary on their own. The backend decides which of its users may see which group.
- For live tracking, the backend calls `POST /group/:group_id/member/:member_id/track/token` and passes the returned token to the browser. The token is an HS256 JWT signed with the AppKey, valid for 60 seconds, and bound to one group and member. The track route accepts it in the `token` query parameter.
- Request logs record the path without the query string, so tokens do not end up in logs.

## Consequences

- No user store, sessions or OAuth inside trackd.
- Rotating the AppKey invalidates every outstanding track token at once.
- A leaked AppKey exposes every group. Per-group or scoped keys are on the [roadmap](../../ROADMAP.md).
