---
title: What is trackd?
description: What trackd does, who it is for, and how it helps you.
sidebar:
  order: 1
---

trackd is a **server that stores and shares GPS locations**. You run it next to your own backend.

Your app sends it a location, for example "driver 42 is at 23.78, 90.41". trackd saves it. Later you can:

- ask **where someone was** between two times (history), and
- **watch someone move** in real time (live tracking).

You do not have to build a location database, a queue, or a live-update system yourself. trackd already does that.

## Who is it for?

Anyone who needs to know where people or things are, for example:

- **Delivery and courier apps:** show customers where their rider is.
- **Fleet management:** track trucks, buses or cars.
- **Field staff:** see where sales or service teams are working.
- **Devices:** collect locations from GPS trackers or IoT devices.

## How it helps you

| You need to… | trackd gives you… |
|---|---|
| Accept many locations per second | A queue that takes pings fast and saves them in batches. |
| Not lose data when the database is slow | A clear `503` reply with `Retry-After`, so your app can send the ping again later. |
| Show a route for yesterday | History by time range, with pages. |
| Show a moving dot on a map | A WebSocket that pushes each new ping. |
| Serve many customers | Groups, so each customer's data stays apart. |
| Grow when traffic grows | Run more copies of the server. Live tracking works across all of them. |
| Keep storage small | Old pings are compressed after 2 days and deleted after 30 days. |

## How it works

```text
 Your phone app / device
         │  location
         ▼
   Your backend ──── AppKey ────▶ trackd ───▶ database (history)
         │                          │
         │  track token             │ live pings
         ▼                          ▼
   Browser / dashboard ◀──── WebSocket
```

1. A phone or device sends its location to **your backend**.
2. Your backend sends it to trackd with your secret **AppKey**.
3. trackd saves the ping and also sends it to anyone watching live.
4. To show live positions in a browser, your backend asks trackd for a short-lived **track token** and gives it to the browser.

:::caution[Only your backend talks to trackd]
The AppKey opens **every** group. Never put it in a phone app or a web page. See [Security](/trackd/guides/security/).
:::

## What trackd does not do

So you know what to build yourself:

- **No user accounts or logins.** Your backend decides who may see which group.
- **No map or UI.** It gives you data; you draw the map.
- **No HTTPS by itself.** Put it behind a load balancer or reverse proxy that handles TLS.
- **No geofencing or alerts** (yet). See the [roadmap](https://github.com/vivasoft-ltd/trackd/blob/main/ROADMAP.md).

## Next step

[Run it on your machine →](/trackd/start/quick-start/)
