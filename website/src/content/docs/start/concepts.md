---
title: Key ideas
description: Groups, members, pings, the AppKey and track tokens, explained simply.
sidebar:
  order: 3
---

trackd has only a few ideas. Once you know them, the whole API makes sense.

## Group

A **group** is a box of members. Use one group per customer, company, fleet or team.

- Every group has an `id` (a UUID) made by trackd.
- You can store any JSON you like in its `metadata`, for example a name.
- Deleting a group also deletes all its members and their pings.

## Member

A **member** is one thing you track: a person, a vehicle or a device.

- Every member belongs to exactly one group.
- It also has an `id` and free-form `metadata`.
- Every member request has the group ID in it. If the member is not in that group, trackd says it was not found.

## Ping

A **ping** is one location of one member at one moment.

```json
{
  "member_id": "0199520c-a56f-74a7-a749-69e0a77070dd",
  "group_id": "01995206-d516-7ae7-9c47-1cdb748c0390",
  "received_at": "2025-09-16T19:25:09.593087+06:00",
  "lat": 23.78,
  "lng": 90.41
}
```

- `lat` is between -90 and 90. `lng` is between -180 and 180.
- `received_at` is set by the server when the ping arrives. You do not send it.
- Pings are **compressed after 2 days** and **deleted after 30 days**.

## AppKey

The **AppKey** is the one secret password for the whole server. Your backend sends it in the `AppKey` header on every request.

- Anyone who has it can read and change **every** group.
- Keep it on your backend only. Never put it in an app or a web page.

## Track token

A **track token** is a short-lived pass for watching **one member** live from a browser.

- Your backend asks trackd for it (using the AppKey).
- Your backend gives it to the browser.
- It works for 60 seconds, and only for opening the WebSocket. A socket that is already open stays open.

See [Live tracking in a browser](/trackd/guides/live-tracking/) for the full flow.

## How a ping travels

1. Your backend sends the ping.
2. trackd checks that the member is in the group.
3. The ping goes into a **queue** and is also sent to **live watchers** straight away.
4. A background worker saves queued pings to the database in batches, about once a second.

This is why a ping shows up live at once, but shows up in history a moment later.
