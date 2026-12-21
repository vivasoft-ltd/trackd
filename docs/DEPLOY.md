# Deployment Guide

## Clone the repository

```bash
git clone https://github.com/vivasoft-ltd/trackd.git
cd trackd
```

## App

The provided [Makefile](../Makefile) has recipes for building debug and release variants, read to know more.

Example:

```sh
make VERSION=<version> build
bin/trackd --version
```

Released images are published to `ghcr.io/vivasoft-ltd/trackd:<version>` (for example `0.1.0`) for `linux/amd64` and `linux/arm64`, so you do not have to build one yourself.

#### Configuration

The app needs a YAML formatted configuration file. The path of the file has to passed via the `APP_CONFIG` environment variable and must be readable by the app.

Sample Configuration:

```yaml
app:
  mode: DEV
  port: 8989
  ip_rate_limit: 100        # requests per second per client IP; negative disables
  trusted_proxies: []       # CIDRs of reverse proxies whose X-Forwarded-For is trusted
  log_level: -4
  db_writers: 2
  app_key_header: AppKey

db:
  host: localhost
  port: 5432
  user: trackd
  password: trackd_dev
  db_name: trackd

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

The AppKey is not stored in the config file. Set it with the `APP_KEY` environment variable: at least 32 characters, for example `openssl rand -hex 32`. The server refuses to start without it. `app_key_header` is the header clients send it in, and defaults to `AppKey`.

#### Run

Prerequisites:
- TimescaleDB
- KeyDB

You need to make sure that the prerequisites are up and running. Then apply the migration.

```sh
<path-to-binary> migrate
```

To run the app, execute

```sh
<path-to-binary> serve
```


## Container

To build the image for deployment, you need Docker installed.

Image:

```sh
make ARTIFACT_REPO=<repo> VERSION=<version> image
```

You can also build and push in one shot with

```sh
make ARTIFACT_REPO=<repo> VERSION=<version> image-push
```

## Deploy

This project provides a Docker Compose deployment setup.

### Docker Compose

Adjust the configuration for the app in [deploy/docker/app_config.yaml](../deploy/docker/app_config.yaml).

Create `deploy/docker/.env` with the AppKey. This file is ignored by git, and Docker Compose refuses to start without it:

```sh
cp deploy/docker/.env.example deploy/docker/.env
sed -i "s/^APP_KEY=.*/APP_KEY=$(openssl rand -hex 32)/" deploy/docker/.env
```

Each service has its own docker compose service file:

- [app.yaml](../deploy/docker/app.yaml)
- [db.yaml](../deploy/docker/db.yaml)
- [cache.yaml](../deploy/docker/cache.yaml)

Also another compose file for [networks](../deploy/docker/networks.yaml).

After adjusting, run the helper script with:

```sh
./deploy/docker/compose.sh up
```

You can see the available automations with:

```sh
./deploy/docker/compose.sh -h
```
