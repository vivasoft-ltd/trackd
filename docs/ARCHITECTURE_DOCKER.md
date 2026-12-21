# Docker Setup

This page explains how trackd runs with Docker Compose: which containers there are, how they start, and how to fix common problems.

To just start the project, see the [README](../README.md#run-it-with-docker-compose).

---

## The four containers

```text
                       your computer
                            │
                     localhost:8989
                            │
┌───────────────────────────┼───────────────────────────────┐
│ Docker network            ▼                               │
│                     ┌────────────┐                        │
│                     │   server   │  the trackd API       │
│                     └─────┬──────┘                        │
│                ┌──────────┴──────────┐                    │
│                ▼                     ▼                    │
│         ┌────────────┐        ┌────────────┐              │
│         │  database  │        │   cache    │              │
│         │ TimescaleDB│        │   KeyDB    │              │
│         └────────────┘        └────────────┘              │
│                ▲                                          │
│         ┌──────┴─────┐                                    │
│         │  migrate   │  creates the tables, then exits    │
│         └────────────┘                                    │
└───────────────────────────────────────────────────────────┘
```

| Container | Image | Port | What it does |
|-----------|-------|------|--------------|
| `server` | built from `Dockerfile` | 8989 | The trackd API and WebSocket |
| `migrate` | built from `Dockerfile` | none | Creates or updates the database tables, then exits |
| `database` | `timescale/timescaledb:latest-pg17` | 5432 | Stores groups, members and pings |
| `cache` | `eqalpha/keydb:latest` | 6379 | Holds the ping queue and sends live updates |

`server` and `migrate` use the same image. They just run a different command (`serve` or `migrate`).

---

## Start order

The containers start in this order. Each step waits for the one before it.

```text
1. database and cache start
2. both report "healthy"
     database: PostgreSQL answers and the TimescaleDB extension is loaded
     cache:    keydb-cli ping answers
3. migrate runs and creates the tables
4. migrate exits with success
5. server starts
```

So when `server` is running, you know the database is ready and the tables exist.

The first start can take up to two minutes while the database sets itself up.

---

## The files

Everything is in `deploy/docker/`:

| File | What it is |
|------|------------|
| `db.yaml` | The `database` container |
| `cache.yaml` | The `cache` container |
| `app.yaml` | The `server` and `migrate` containers |
| `networks.yaml` | The shared network all containers join |
| `app_config.yaml` | The config file the server reads inside Docker |
| `.env` | Your secret `APP_KEY` (not in git) |
| `.env.example` | A template for `.env` |
| `compose.sh` | An optional helper script (see below) |

The setup is split into small files so you can start only the parts you need. Each `-f` flag adds one file, and Compose joins them together.

---

## Commands

Run these from `deploy/docker/`.

**Start everything**

```sh
docker compose -p trackd -f db.yaml -f cache.yaml -f app.yaml -f networks.yaml up -d --build
```

**Start only the database and cache** (when you run the Go server yourself)

```sh
docker compose -p trackd -f db.yaml -f cache.yaml -f networks.yaml up -d
```

**Look around**

```sh
docker compose -p trackd ps                # what is running
docker compose -p trackd logs -f           # all logs
docker compose -p trackd logs -f server    # logs of one container
```

**Stop**

```sh
docker compose -p trackd down       # stop, keep the data
docker compose -p trackd down -v    # stop and delete all data
```

`-p trackd` gives the project a fixed name. Always use it, so every command works on the same containers and data.

### The helper script (optional)

`compose.sh` adds the `-p` and `-f` flags for you. These lines do the same as the commands above:

```sh
./compose.sh up -d                 # start everything
./compose.sh up -d --db --cache    # only database and cache
./compose.sh logs -f
./compose.sh down
./compose.sh down --prune          # stop and delete all data
```

From the project root, `make dev-up` and `make dev-down` call this script.

---

## Config inside Docker

The server reads `deploy/docker/app_config.yaml`. It is the same as `config/default_config.yaml` with one important difference:

```yaml
db:
  host: database    # not localhost
network_cache:
  host: cache       # not localhost
```

Inside Docker, containers find each other **by container name**, not by `localhost`. `localhost` inside a container means "this container".

The secret `APP_KEY` is not in this file. Docker reads it from `deploy/docker/.env` and passes it to the server. It must be at least 32 characters. The server will not start without it.

---

## Ports and data

**Ports** you can reach from your computer:

| Address | Container |
|---------|-----------|
| `localhost:8989` | trackd API |
| `localhost:5432` | PostgreSQL (user `trackd`, password `trackd_dev`, database `trackd`) |
| `localhost:6379` | KeyDB |

The database password is only for local development. Change it for anything real.

**Data** is kept in Docker volumes, so it survives a restart:

| Volume | Used by | What is in it |
|--------|---------|---------------|
| `postgres_data` | database | All database data |
| `keydb_data` | cache | The KeyDB data file |

`docker compose -p trackd down -v` deletes these volumes.

---

## Fixing common problems

**The server will not start**

```sh
docker compose -p trackd logs server
```

The most common cause is a missing or short `APP_KEY`. Check that `deploy/docker/.env` exists and has a key of 32 or more characters.

**The database is not ready**

```sh
docker compose -p trackd logs database
docker compose -p trackd exec database psql -U trackd -d trackd -c "\dx"
```

The second command lists the database extensions. You should see `timescaledb`.

**The migration failed**

```sh
docker compose -p trackd logs migrate
```

To run it again:

```sh
docker compose -p trackd -f db.yaml -f cache.yaml -f app.yaml -f networks.yaml up -d migrate
```

**The cache does not answer**

```sh
docker compose -p trackd exec cache keydb-cli ping    # should print PONG
docker compose -p trackd logs cache
```

**A port is already in use**

Another program is using 8989, 5432 or 6379. Stop that program, or change the left number in the `ports:` line of the matching `.yaml` file (for example `"15432:5432"`).

**Start again from zero**

```sh
docker compose -p trackd down -v
docker compose -p trackd -f db.yaml -f cache.yaml -f app.yaml -f networks.yaml up -d --build
```

This deletes all data and starts fresh.
