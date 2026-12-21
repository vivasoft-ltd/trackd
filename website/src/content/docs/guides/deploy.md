---
title: Run in production
description: Deploy trackd with Docker Compose, a container image, or a single binary.
sidebar:
  order: 4
---

trackd needs two other services:

- **TimescaleDB** (PostgreSQL with the TimescaleDB extension) to store groups, members and history.
- **KeyDB** (or Redis) for the ping queue and live updates.

Then you run the trackd server itself. You can run as many copies as you like behind a load balancer.

## Option 1: Docker Compose

The repo comes with a ready setup in `deploy/docker/`.

1. Edit the server settings in `deploy/docker/app_config.yaml`.
2. Create the AppKey file:

   ```sh
   cp deploy/docker/.env.example deploy/docker/.env
   sed -i "s/^APP_KEY=.*/APP_KEY=$(openssl rand -hex 32)/" deploy/docker/.env
   ```

3. Start it:

   ```sh
   ./deploy/docker/compose.sh up -d
   ```

Run `./deploy/docker/compose.sh -h` to see every option. For example, `--db --cache` starts only the database and the cache.

:::caution
The Compose files use a development database password (`trackd_dev`) and publish the database and cache ports. Change both before you use this anywhere shared. See [Security](/trackd/guides/security/).
:::

## Option 2: Container image

Ready-made images are published for `linux/amd64` and `linux/arm64`:

```sh
docker pull ghcr.io/vivasoft-ltd/trackd:<version>
```

Run the migration once, then the server:

```sh
docker run --rm -e APP_CONFIG=/config.yaml -v $PWD/config.yaml:/config.yaml:ro \
  ghcr.io/vivasoft-ltd/trackd:<version> migrate

docker run -d -p 8989:8989 -e APP_CONFIG=/config.yaml -e APP_KEY=$APP_KEY \
  -v $PWD/config.yaml:/config.yaml:ro \
  ghcr.io/vivasoft-ltd/trackd:<version> serve
```

## Option 3: Build the binary

You need Go (the version is in `go.mod`).

```sh
make VERSION=0.1.0 build      # creates bin/trackd
APP_CONFIG=config.yaml bin/trackd migrate
APP_CONFIG=config.yaml APP_KEY=$APP_KEY bin/trackd serve
```

## Two settings you always need

| Setting | How to set it |
|---|---|
| Config file path | `APP_CONFIG` environment variable. See [Configuration](/trackd/reference/configuration/). |
| AppKey | `APP_KEY` environment variable, at least 32 characters. The server will not start without it. |

## Before you go live

- [ ] Put **HTTPS** in front (load balancer, ingress or reverse proxy). trackd speaks plain HTTP.
- [ ] Set `app.mode: PROD` in the config.
- [ ] Keep the database and KeyDB on a **private network**.
- [ ] Change the **database password**.
- [ ] If you use a proxy, list it in `app.trusted_proxies` so rate limits see real client IPs.
- [ ] Run `migrate` before `serve` on every upgrade.
- [ ] Read the [Security](/trackd/guides/security/) page.

## Health check

```sh
APP_CONFIG=config.yaml trackd healthcheck
```

It exits with `0` if the server accepts connections on its port. Use it as a Docker or Kubernetes health check.
