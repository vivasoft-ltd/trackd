---
title: FAQ and troubleshooting
description: Answers to common questions and fixes for common problems.
sidebar:
  order: 3
---

## Questions

### Can my phone app send pings straight to trackd?

No. That would put the AppKey in the app, and anyone could pull it out and read every group. Send pings to your backend, and let your backend forward them.

### How long is data kept?

Pings are kept for **30 days**, then deleted automatically. After 2 days they are compressed to save space. Groups and members are kept until you delete them.

### Can I send the time of the ping myself?

Not today. `received_at` is the time trackd received the ping.

### Can I watch a whole group live?

Not yet. Open one WebSocket per member for now. Group tracking is on the [roadmap](https://github.com/vivasoft-ltd/trackd/blob/main/ROADMAP.md).

### Can I run more than one server?

Yes. Run as many as you need behind a load balancer, all using the same database and KeyDB. Live tracking works across all of them.

### Is there a health endpoint?

There is the `trackd healthcheck` command. HTTP `/healthz` and `/readyz` endpoints are planned.

## Problems

### The server will not start: "app key must be at least 32 characters"

Set `APP_KEY`. Make one with `openssl rand -hex 32`.

### I get `401` on every request

The `AppKey` header is missing or wrong. Check for extra spaces or a newline at the end of the key. If you changed `app.app_key_header`, use that header name.

### My ping is not in the history

Wait a second. Pings are saved in batches about once a second. Also check that your `start` and `end` cover the ping's `received_at`, which is in the server's time.

### I get `403` "forbidden request"

An ID in the JSON body does not match the ID in the URL. For example, `group_id` in the body is different from `{groupID}` in the path.

### The browser WebSocket fails right away

- The track token may have expired (60 seconds). Get a new one just before connecting.
- The page and the socket must be on the **same host**. See [Same host rule](/trackd/guides/live-tracking/#same-host-rule).

### I get `429` Too Many Requests

You sent more than `app.ip_rate_limit` requests per second from one IP. If all your traffic comes through one proxy, add the proxy to `app.trusted_proxies` so trackd sees the real client IPs.

### I get `503` Service Unavailable

Either the ping queue is full (the database may be down) or a request took too long. Wait for `Retry-After` seconds (or a few seconds) and try again. Check the server logs and the database.
