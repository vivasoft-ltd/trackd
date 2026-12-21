---
title: Pings and history
description: Send a location ping, and read the history of a member or a group.
sidebar:
  order: 4
---

A ping is one location of one member. See [Key ideas](/trackd/start/concepts/#ping).

## Send a ping

<span class="method post">POST</span> `/new/ping`

**Body**

| Field | Type | Notes |
|---|---|---|
| `group_id` | string | **Required.** The member's group. |
| `member_id` | string | **Required.** |
| `lat` | number | **Required.** Latitude, -90 to 90. |
| `lng` | number | **Required.** Longitude, -180 to 180. |

```sh
curl -X POST http://localhost:8989/new/ping \
  -H "AppKey: $KEY" -H 'Content-Type: application/json' \
  -d '{"group_id":"'$GROUP'","member_id":"'$MEMBER'","lat":23.78,"lng":90.41}'
```

**Reply** `200 OK`

```json
{
  "member_id": "0199520c-a56f-74a7-a749-69e0a77070dd",
  "group_id": "01995206-d516-7ae7-9c47-1cdb748c0390",
  "received_at": "2025-09-16T19:25:09.593087+06:00",
  "lat": 23.78,
  "lng": 90.41
}
```

`received_at` is set by the server. The ping reaches live watchers at once and history within about a second.

**Errors**

| Code | When |
|---|---|
| `400` | A field is missing or out of range, or the member is not in `group_id`. |
| `404` | The member does not exist. |
| `503` + `Retry-After` | The queue is full. The ping was **not** kept. Send it again after `Retry-After` seconds. See [Send locations](/trackd/guides/send-pings/#when-the-server-is-busy). |

## Member history

<span class="method post">POST</span> `/group/{groupID}/member/{memberID}/history`

Returns one member's pings between two times, **oldest first**.

**Body**

| Field | Type | Notes |
|---|---|---|
| `group_id` | string | **Required.** Same as in the URL. |
| `id` | string | **Required.** The member ID, same as in the URL. |
| `pagination.start` | time | **Required.** From this time (included). |
| `pagination.end` | time | **Required.** Up to this time (included). Must not be before `start`. |
| `pagination.limit` | number | Pings per page, 1 to 1000. Default 10. |
| `pagination.cursor` | time | `next_cursor` from the last page. Leave it out for the first page. |

```sh
curl -X POST http://localhost:8989/group/$GROUP/member/$MEMBER/history \
  -H "AppKey: $KEY" -H 'Content-Type: application/json' \
  -d '{
    "group_id": "'$GROUP'",
    "id": "'$MEMBER'",
    "pagination": { "start": "2025-09-15T00:00:00Z", "end": "2025-09-17T00:00:00Z", "limit": 2 }
  }'
```

**Reply** `200 OK`

```json
{
  "id": "0199520c-a56f-74a7-a749-69e0a77070dd",
  "group_id": "01995206-d516-7ae7-9c47-1cdb748c0390",
  "pings": [
    {
      "member_id": "0199520c-a56f-74a7-a749-69e0a77070dd",
      "group_id": "01995206-d516-7ae7-9c47-1cdb748c0390",
      "received_at": "2025-09-16T17:14:22.209221+06:00",
      "lat": 23.78,
      "lng": 90.41
    },
    {
      "member_id": "0199520c-a56f-74a7-a749-69e0a77070dd",
      "group_id": "01995206-d516-7ae7-9c47-1cdb748c0390",
      "received_at": "2025-09-16T19:25:09.593087+06:00",
      "lat": 23.79,
      "lng": 90.42
    }
  ],
  "pagination": {
    "limit": 2,
    "start": "2025-09-15T00:00:00Z",
    "end": "2025-09-17T00:00:00Z",
    "cursor": "0001-01-01T00:00:00Z",
    "next_cursor": "2025-09-16T19:25:09.593087+06:00"
  }
}
```

**Next page:** send `next_cursor` back as `cursor`. When a page has fewer pings than `limit`, you have them all.

## Group history

<span class="method post">POST</span> `/group/{groupID}/history`

Returns the pings of **every member** in a group between two times, sorted by time and then by member ID.

**Body**

| Field | Type | Notes |
|---|---|---|
| `id` | string | The group ID, same as in the URL. |
| `pagination.start` | time | **Required.** |
| `pagination.end` | time | **Required.** |
| `pagination.limit` | number | Pings per page, 1 to 1000. Default 10. |
| `pagination.cursor` | time | `next_cursor` from the last page. |
| `pagination.cursor_member_id` | string | `next_cursor_member_id` from the last page. |

```sh
curl -X POST http://localhost:8989/group/$GROUP/history \
  -H "AppKey: $KEY" -H 'Content-Type: application/json' \
  -d '{
    "id": "'$GROUP'",
    "pagination": { "start": "2025-09-15T00:00:00Z", "end": "2025-09-17T00:00:00Z", "limit": 100 }
  }'
```

**Reply** `200 OK`

```json
{
  "id": "01995206-d516-7ae7-9c47-1cdb748c0390",
  "pings": [
    {
      "member_id": "0199520c-a56f-74a7-a749-69e0a77070dd",
      "group_id": "01995206-d516-7ae7-9c47-1cdb748c0390",
      "received_at": "2025-09-16T17:14:22.209221+06:00",
      "lat": 23.78,
      "lng": 90.41
    }
  ],
  "pagination": {
    "limit": 100,
    "start": "2025-09-15T00:00:00Z",
    "end": "2025-09-17T00:00:00Z",
    "cursor": "0001-01-01T00:00:00Z",
    "next_cursor": "2025-09-16T17:14:22.209221+06:00",
    "next_cursor_member_id": "0199520c-a56f-74a7-a749-69e0a77070dd"
  }
}
```

:::caution[Send both cursors]
For the next page, send **both** `next_cursor` (as `cursor`) and `next_cursor_member_id` (as `cursor_member_id`). Two members can ping at the same moment, so the time alone can skip pings.
:::

**Errors (both history calls):** `400` if `start` or `end` is missing, `start` is after `end`, or `limit` is out of range. `403` if an ID in the body does not match the URL.
