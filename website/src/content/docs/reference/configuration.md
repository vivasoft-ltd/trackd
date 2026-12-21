---
title: Configuration
description: Every setting in the trackd config file, and the environment variables.
sidebar:
  order: 1
---

trackd reads one YAML file. Tell it where the file is with the `APP_CONFIG` environment variable.

## Environment variables

| Variable | Required | What it is |
|---|---|---|
| `APP_CONFIG` | Yes | Path to the YAML config file. |
| `APP_KEY` | Yes, for `serve` | The secret AppKey, at least 32 characters. Never put it in the config file. |

## Example file

```yaml
app:
  mode: PROD
  port: 8989
  ip_rate_limit: 100
  trusted_proxies: []
  log_level: 0
  db_writers: 2
  app_key_header: AppKey
  ping_queue_limit: 1000000
  timeouts:
    read_header: 5s
    read: 15s
    write: 30s
    idle: 2m
    request: 20s
    shutdown: 15s

db:
  host: localhost
  port: 5432
  user: trackd
  password: change-me
  db_name: trackd
  max_open_conns: 10
  max_idle_conns: 2

network_cache:
  host: localhost
  port: 6379
  db: 0

in_mem_cache:
  verbose: false
  shards: 256
  life_window: 10m
  clean_window: 1m
  max_entries_in_window: 1024
  hard_max_cache_size: 8192
```

## `app`: the server

| Key | Default | What it does |
|---|---|---|
| `mode` | — | `DEV` or `PROD`. `PROD` turns off SQL query logs and source lines in logs. Use `PROD` in production. |
| `port` | — | Port to listen on, for example `8989`. |
| `ip_rate_limit` | `100` | Requests per second allowed from one client IP. Use a negative number to turn it off. |
| `trusted_proxies` | `[]` | CIDRs of your reverse proxies, like `["10.0.0.0/8"]`. Only these may set the client IP with `X-Forwarded-For`. |
| `log_level` | `0` | `-4` debug, `0` info, `4` warning, `8` error. |
| `log_file` | — | Also write logs to this file. Logs always go to stdout as JSON. |
| `db_writers` | `3` | How many workers save pings to the database at the same time. |
| `app_key_header` | `AppKey` | Name of the header that carries the AppKey. |
| `ping_queue_limit` | `1000000` | Most pings that can wait in the queue. When full, new pings get `503`. |

### `app.timeouts`

| Key | Default | What it does |
|---|---|---|
| `read_header` | `5s` | Time to read request headers. |
| `read` | `15s` | Time to read the whole request. |
| `write` | `30s` | Time to write the reply. Must be longer than `request`. |
| `idle` | `2m` | How long an idle keep-alive connection stays open. |
| `request` | `20s` | Deadline for one request, including database calls. Past this, the reply is `503`. |
| `shutdown` | `15s` | Time to finish open requests when stopping. |

## `db`: TimescaleDB

| Key | Default | What it does |
|---|---|---|
| `host`, `port` | — | Where the database is. |
| `user`, `password` | — | Login. |
| `db_name` | — | Database name. |
| `max_open_conns` | `10` | Most open connections. Must be more than `app.db_writers`. |
| `max_idle_conns` | `2` | Connections kept open while idle. |

## `network_cache`: KeyDB or Redis

| Key | What it does |
|---|---|
| `host`, `port` | Where KeyDB is. |
| `db` | Database number, usually `0`. |

## `in_mem_cache`: local cache

A small cache inside each server that remembers which group a member is in. The defaults are fine for most setups.

| Key | What it does |
|---|---|
| `shards` | Number of cache parts. Must be a power of 2. |
| `life_window` | How long an entry is kept, like `10m`. |
| `clean_window` | How often old entries are removed. |
| `max_entries_in_window` | Expected number of entries, used to size the cache at start. |
| `hard_max_cache_size` | Hard size limit in MB. |
| `verbose` | Log cache details. |

## Checks at start

The server refuses to start if:

- `APP_KEY` is missing or shorter than 32 characters,
- `timeouts.request` is not shorter than `timeouts.write`,
- `db.max_open_conns` is not more than `app.db_writers`, or
- a `trusted_proxies` entry is not a valid CIDR.
