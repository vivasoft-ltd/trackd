---
title: Send locations
description: How to send pings from your backend and what to do when the server is busy.
sidebar:
  order: 1
---

Your phones or devices send their location to **your backend**. Your backend forwards each one to trackd.

## Send one ping

```sh
curl -X POST http://localhost:8989/new/ping \
  -H "AppKey: $KEY" \
  -H 'Content-Type: application/json' \
  -d '{"group_id":"<group id>","member_id":"<member id>","lat":23.78,"lng":90.41}'
```

A `200` reply means the ping is accepted. It is sent to live watchers at once and saved to history within about a second.

The same thing from a Node.js backend:

```js
async function sendPing({ groupId, memberId, lat, lng }) {
  const res = await fetch(`${TRACKD_URL}/new/ping`, {
    method: 'POST',
    headers: { AppKey: process.env.TRACKD_APP_KEY, 'Content-Type': 'application/json' },
    body: JSON.stringify({ group_id: groupId, member_id: memberId, lat, lng }),
  });
  if (!res.ok) throw new Error(`ping failed: ${res.status}`);
  return res.json();
}
```

## When the server is busy

Pings wait in a queue before they go into the database. If the database is down for a long time, the queue can fill up. Then trackd answers:

```http
HTTP/1.1 503 Service Unavailable
Retry-After: 10

{"msg":"service unavailable"}
```

The ping was **not** kept. Do this:

1. Keep the ping on your side (in memory, a local queue, or on the device).
2. Wait the number of seconds in `Retry-After`.
3. Send it again.

The same `503` (with the message `request timed out`) can happen if a request takes too long. Retry it the same way.

:::note
The queue holds up to 1,000,000 pings by default. You can change this with [`app.ping_queue_limit`](/trackd/reference/configuration/).
:::

## Common mistakes

| Reply | Why | Fix |
|---|---|---|
| `400` `lat must be between -90 and 90` | Latitude and longitude are swapped, or out of range. | Send `lat` first (-90 to 90), `lng` second (-180 to 180). |
| `400` `member does not belong to group` | The `group_id` is not the member's group. | Use the member's real group ID. |
| `404` | The member does not exist (or was deleted). | Create the member first. |
| `429` | More than 100 requests per second from one IP. | Slow down, or raise [`app.ip_rate_limit`](/trackd/reference/configuration/). |

## Tips

- **The server sets the time.** `received_at` is when trackd got the ping. If a device was offline and sends old points later, they will be stamped with the time they arrived.
- **Send from one place.** All pings should go through your backend, so the AppKey never leaves it.
- **Spread the load.** You can run several trackd servers behind a load balancer. Any server can take any ping.
