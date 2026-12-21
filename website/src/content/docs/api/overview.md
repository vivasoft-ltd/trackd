---
title: API overview
description: Base URL, authentication, formats, errors and limits for the trackd HTTP API.
sidebar:
  order: 1
---

trackd has a small JSON API over HTTP, plus one WebSocket for live tracking.

## Base URL

The server listens on port `8989` by default:

```text
http://localhost:8989
```

There is no `/api` or version prefix. Paths start right after the host, like `/new/ping`.

## Authentication

Send your AppKey in the `AppKey` header on **every** request:

```http
AppKey: 3f1c...your-64-character-key
```

The header name can be changed with [`app.app_key_header`](/trackd/reference/configuration/). The live tracking WebSocket also accepts a [track token](/trackd/api/tracking/) instead.

## Request format

- Send JSON with `Content-Type: application/json`.
- Bodies can be at most **1 MB**.
- Some reads use `POST` because they take a JSON body (filters and pages).

## IDs and times

- **IDs** are UUIDs made by the server, like `01995206-d516-7ae7-9c47-1cdb748c0390`. They sort by creation time.
- **Times** use RFC 3339, like `2025-09-16T09:00:00Z` or `2025-09-16T15:00:00+06:00`.
- **Metadata** is any JSON object you choose. trackd stores it and gives it back.

## Endpoints

| Method | Path | What it does |
|---|---|---|
| `POST` | [`/new/group`](/trackd/api/groups/#create-a-group) | Create a group |
| `POST` | [`/group/{groupID}`](/trackd/api/groups/#get-a-group-and-its-members) | Get a group and its members |
| `PATCH` | [`/group/{groupID}`](/trackd/api/groups/#update-a-group) | Update a group |
| `DELETE` | [`/group/{groupID}`](/trackd/api/groups/#delete-a-group) | Delete a group |
| `POST` | [`/group/{groupID}/member`](/trackd/api/members/#add-a-member) | Add a member |
| `GET` | [`/group/{groupID}/member/{memberID}`](/trackd/api/members/#get-a-member) | Get a member |
| `PATCH` | [`/group/{groupID}/member/{memberID}`](/trackd/api/members/#update-a-member) | Update a member |
| `DELETE` | [`/group/{groupID}/member/{memberID}`](/trackd/api/members/#delete-a-member) | Delete a member |
| `POST` | [`/new/ping`](/trackd/api/pings/#send-a-ping) | Send a ping |
| `POST` | [`/group/{groupID}/member/{memberID}/history`](/trackd/api/pings/#member-history) | History of one member |
| `POST` | [`/group/{groupID}/history`](/trackd/api/pings/#group-history) | History of a whole group |
| `POST` | [`/group/{groupID}/member/{memberID}/track/token`](/trackd/api/tracking/#get-a-track-token) | Get a track token |
| `GET` (WS) | [`/group/{groupID}/member/{memberID}/track`](/trackd/api/tracking/#watch-a-member) | Watch a member live |

## Status codes

| Code | Meaning |
|---|---|
| `200` | OK. |
| `201` | Created (new group or member). |
| `400` | Your request is wrong. The `error` field says why. |
| `401` | Missing or wrong AppKey, or a bad track token. |
| `403` | The ID in the body does not match the ID in the URL. |
| `404` | The group or member does not exist, or the member is not in that group. |
| `413` | Body larger than 1 MB. |
| `429` | Too many requests from your IP. |
| `500` | Something broke on the server. Details are in the server log, not the reply. |
| `503` | Busy or too slow. Wait and try again. A full ping queue also sends `Retry-After`. |

## Error body

Most errors look like this:

```json
{ "msg": "invalid request", "error": "validation error: lat must be between -90 and 90" }
```

`error` is only included for `400`, so other replies never leak server details.

A few errors are returned before your request reaches trackd's own code (a bad AppKey, a path ID that is not a UUID, the rate limit, a body over 1 MB). They use a slightly different shape:

```json
{ "message": "invalid app key" }
```

Check the **status code** first; it is always reliable.

## Limits

| Limit | Default | Setting |
|---|---|---|
| Requests per second, per client IP | 100 | `app.ip_rate_limit` |
| Time for one request | 20 s | `app.timeouts.request` |
| Body size | 1 MB | fixed |
| Items per page | 10 (max 1000) | `pagination.limit` in the request |
| Queued pings | 1,000,000 | `app.ping_queue_limit` |
| History kept | 30 days | fixed (in the database migration) |

## Try it in your editor

The repo has a ready file of requests, [`docs/api.http`](https://github.com/vivasoft-ltd/trackd/blob/main/docs/api.http). Open it with the REST Client extension in VS Code, the IntelliJ HTTP client, or [httpYac](https://httpyac.github.io/) on the command line.
