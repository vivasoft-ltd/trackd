---
title: Live tracking
description: Get a track token and watch a member's pings over a WebSocket.
sidebar:
  order: 5
---

For the full browser setup, see the [Live tracking guide](/trackd/guides/live-tracking/).

## Get a track token

<span class="method post">POST</span> `/group/{groupID}/member/{memberID}/track/token`

Creates a short-lived token that lets a **browser** open the WebSocket below without the AppKey. Call it from your backend only.

No body is needed.

```sh
curl -X POST http://localhost:8989/group/$GROUP/member/$MEMBER/track/token -H "AppKey: $KEY"
```

**Reply** `200 OK`

```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJnaWQiOi...",
  "expires_at": "2026-12-14T05:34:51Z"
}
```

About the token:

- It works for **this one member** in **this one group** only.
- It expires after **60 seconds**.
- It is checked only when the socket opens. An open socket keeps running after it expires.
- It is a JWT signed (HS256) with the AppKey. Changing the AppKey cancels all tokens.

**Errors:** `404` if the member is not in that group.

## Watch a member

<span class="method ws">WS</span> `/group/{groupID}/member/{memberID}/track`

A WebSocket that sends every new ping of this member as it arrives.

**Sign in with one of these:**

| Client | How |
|---|---|
| Server, script, mobile backend | `AppKey` header |
| Browser | `?token=<track token>` in the URL |

```sh
# with the AppKey (here using websocat)
websocat -H "AppKey: $KEY" ws://localhost:8989/group/$GROUP/member/$MEMBER/track
```

```js
// in a browser, with a token from your backend
const ws = new WebSocket(`wss://app.example.com/trackd/group/${groupId}/member/${memberId}/track?token=${token}`);
ws.onmessage = (e) => console.log(JSON.parse(e.data));
```

**Messages** (server to you), one ping each:

```json
{
  "member_id": "0199520c-a56f-74a7-a749-69e0a77070dd",
  "group_id": "01995206-d516-7ae7-9c47-1cdb748c0390",
  "received_at": "2025-09-16T19:25:09.593087+06:00",
  "lat": 23.78,
  "lng": 90.41
}
```

**Rules**

- You do not need to send anything. Messages from you are ignored (and must be under 1 KB).
- Only pings that arrive **after** you connect are sent. Use [member history](/trackd/api/pings/#member-history) for older ones.
- Browsers must connect on the **same host** as the page. The `Origin` header must match `Host`. Clients that send no `Origin` (servers, scripts) are fine.
- Watching a whole group in one socket is not available yet.

**Errors** (before the socket opens): `401` for a missing key or a bad or expired token. `404` if the member is not in that group. `403` if the `Origin` does not match.
