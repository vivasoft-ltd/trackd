# trackd

[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](go.mod)
[![Docker Compose](https://img.shields.io/badge/Docker_Compose-ready-2496ED?logo=docker&logoColor=white)](#run-it-with-docker-compose)
[![TimescaleDB](https://img.shields.io/badge/TimescaleDB-PostgreSQL-FDB515?logo=timescale&logoColor=black)](https://www.timescale.com/)
[![License](https://img.shields.io/badge/License-Apache_2.0-D22128?logo=apache&logoColor=white)](LICENSE)
[![Docs](https://img.shields.io/badge/Docs-online-0B7A70?logo=readthedocs&logoColor=white)](https://vivasoft-ltd.github.io/trackd/)

trackd is a GPS tracking server written in Go.

It does three things:

1. **Saves locations.** Your app sends location updates ("pings").
2. **Shows history.** You can ask where someone was between two times.
3. **Streams live positions.** A browser can watch someone move in real time over a WebSocket.

**Read the docs:** https://vivasoft-ltd.github.io/trackd/ (what trackd is, a quick start, guides and the full API).

It is also a **learning project**. The code is small and clean, so you can use it to see how a real Go backend is organized, tested and shipped.

---

## Contents

- [Run it with Docker Compose](#run-it-with-docker-compose)
- [Try the API](#try-the-api)
- [Run the Go code on your machine](#run-the-go-code-on-your-machine)
- [Project layout](#project-layout)
- [How it works](#how-it-works)
- [Useful commands](#useful-commands)
- [More docs](#more-docs)

---

## Run it with Docker Compose

You only need **Docker** (with Compose v2).

**1. Get the code**

```sh
git clone https://github.com/vivasoft-ltd/trackd.git
cd trackd
```

**2. Create a secret key**

The server needs one secret key, called the **AppKey**. Put it in `deploy/docker/.env`. This file is ignored by git.

```sh
echo "APP_KEY=$(openssl rand -hex 32)" > deploy/docker/.env
```

**3. Start everything**

```sh
cd deploy/docker
docker compose -p trackd -f db.yaml -f cache.yaml -f app.yaml -f networks.yaml up -d --build
```

This starts four containers:

| Container | What it does |
|-----------|--------------|
| `database` | PostgreSQL with TimescaleDB, stores all data |
| `cache` | KeyDB (like Redis), holds the ping queue and live updates |
| `migrate` | Creates the database tables, then exits |
| `server` | The trackd API on **http://localhost:8989** |

The setup is split into small files (`db.yaml`, `cache.yaml`, ...). Each `-f` adds one file, and Compose joins them together.

**4. Check that it is running**

```sh
docker compose -p trackd ps
docker compose -p trackd logs -f server
```

**5. Stop it**

```sh
docker compose -p trackd down       # stop, keep the data
docker compose -p trackd down -v    # stop and delete the data
```

> **Shortcut:** from the project root, `make dev-up` and `make dev-down` run the same commands for you.

---

## Try the API

These steps create a group, add a member, send a location and read it back. You need `curl` and `jq`. Run them from the project root.

```sh
# Load your AppKey
KEY=$(grep APP_KEY deploy/docker/.env | cut -d= -f2)
```

**Create a group**

```sh
GROUP=$(curl -s -X POST localhost:8989/new/group \
  -H "AppKey: $KEY" -H "Content-Type: application/json" \
  -d '{"metadata": {"name": "fleet"}}' | jq -r .id)
```

**Add a member to the group**

```sh
MEMBER=$(curl -s -X POST localhost:8989/group/$GROUP/member \
  -H "AppKey: $KEY" -H "Content-Type: application/json" \
  -d "{\"group_id\": \"$GROUP\"}" | jq -r .id)
```

**Send a location**

```sh
curl -s -X POST localhost:8989/new/ping \
  -H "AppKey: $KEY" -H "Content-Type: application/json" \
  -d "{\"group_id\": \"$GROUP\", \"member_id\": \"$MEMBER\", \"lat\": 23.78, \"lng\": 90.41}"
```

**Read the history**

Pings are saved in batches about once a second, so wait a moment first.

```sh
sleep 2
curl -s -X POST localhost:8989/group/$GROUP/member/$MEMBER/history \
  -H "AppKey: $KEY" -H "Content-Type: application/json" \
  -d "{\"group_id\": \"$GROUP\", \"id\": \"$MEMBER\",
       \"pagination\": {\"start\": \"2020-01-01T00:00:00Z\", \"end\": \"2100-01-01T00:00:00Z\"}}" | jq
```

Every endpoint is explained in [docs/API.md](docs/API.md). If you use a REST client in your editor, [docs/api.http](docs/api.http) has ready-made requests.

---

## Run the Go code on your machine

Use this when you want to change the code. Docker runs the database and cache, and you run the Go server yourself.

You need **Go** (the version is in [`go.mod`](go.mod)).

**1. Start only the database and cache**

```sh
cd deploy/docker
docker compose -p trackd -f db.yaml -f cache.yaml -f networks.yaml up -d
cd ../..
```

**2. Create the tables**

```sh
APP_CONFIG=config/default_config.yaml go run . migrate
```

**3. Start the server**

```sh
export APP_KEY=$(openssl rand -hex 32)
APP_CONFIG=config/default_config.yaml go run . serve
```

The server is now on **http://localhost:8989**. All settings are in [`config/default_config.yaml`](config/default_config.yaml).

---

## Project layout

```text
trackd/
├── main.go              Starts the program
├── cmd/                 Commands: serve, migrate, healthcheck
│   └── migrations/      SQL files that create the tables
├── config/              Reads the YAML config file
├── internal/            The app code (other projects cannot import it)
│   ├── domain/          Basic types (Group, Member, Ping) and errors
│   ├── server/          HTTP routes, handlers, request checks
│   ├── service/         Business rules
│   ├── repository/      Talks to the database and cache
│   ├── worker/          Background job that saves pings in batches
│   └── client/          Opens the database and cache connections
├── deploy/docker/       Docker Compose files
├── docs/                Guides and design decisions
├── Dockerfile           Builds the server image
└── Makefile             Shortcuts for common tasks
```

The code is in layers. Each layer only calls the one below it:

```text
server  →  service  →  repository  →  database / cache
```

**Good places to start reading:**

| If you want to learn... | Look at |
|-------------------------|---------|
| How the app starts and shuts down cleanly | [`cmd/server.go`](cmd/server.go) |
| How routes are defined | [`internal/server/endpoints.go`](internal/server/endpoints.go) |
| How errors become HTTP status codes | [`internal/server/response.go`](internal/server/response.go) |
| How business rules are written | [`internal/service/ping.go`](internal/service/ping.go) |
| How a background worker runs | [`internal/worker/ping_writer.go`](internal/worker/ping_writer.go) |
| How tests are written | [`internal/service/ping_test.go`](internal/service/ping_test.go) |
| Why things are built this way | [docs/adr/](docs/adr/README.md) |

---

## How it works

```text
your backend ──▶ server ──▶ queue (KeyDB) ──▶ worker ──▶ database (TimescaleDB)
                    │
                    └──▶ live updates (KeyDB) ──▶ WebSocket ──▶ browser
```

- **Saving a ping:** the server checks the request, puts the ping in a queue, and returns. A background worker saves queued pings to the database in batches. If the queue is full, the server answers `503` and asks the client to try again later.
- **Live tracking:** the same ping is also sent out as a live update. Any browser watching that member gets it over a WebSocket.
- **History:** reads go straight to the database. Old data is compressed after 2 days and deleted after 30 days.

You can run many copies of the server at the same time. They share the same database and cache.

**Tech used:** [Echo](https://echo.labstack.com/) (HTTP), [TimescaleDB](https://www.timescale.com/) (database), [KeyDB](https://docs.keydb.dev/) (queue and live updates), [Bun](https://bun.uptrace.dev/) (SQL), [goose](https://github.com/pressly/goose) (migrations), [Cobra](https://cobra.dev/) (commands), `log/slog` (logging).

---

## Security in short

- The AppKey gives full access. Keep it **only on your backend**. Never put it in a phone app or a web page.
- For live tracking in a browser, your backend asks trackd for a short-lived **track token** and gives that to the browser instead.

See [SECURITY.md](SECURITY.md) for details and how to report a problem.

---

## Useful commands

Run these from the project root.

| Command | What it does |
|---------|--------------|
| `make test` | Run the tests |
| `make check` | Run vet, lint and tests with the race detector (same as CI) |
| `make fmt` | Format the code |
| `make dev-up` / `make dev-down` | Start / stop the Docker stack |
| `make help` | List all commands |

---

## More docs

| Document | What it covers |
|----------|----------------|
| [Docs site](https://vivasoft-ltd.github.io/trackd/) | User guide: quick start, guides and the API, in plain English |
| [docs/API.md](docs/API.md) | Every endpoint, with examples |
| [docs/DEVELOPER.md](docs/DEVELOPER.md) | Code structure and how to add a feature |
| [docs/DEPLOY.md](docs/DEPLOY.md) | Building and deploying |
| [docs/ARCHITECTURE_DOCKER.md](docs/ARCHITECTURE_DOCKER.md) | The Docker setup in detail |
| [docs/adr/](docs/adr/README.md) | Design decisions and why they were made |
| [CHANGELOG.md](CHANGELOG.md) | What changed in each version |
| [ROADMAP.md](ROADMAP.md) | What is planned next |

## Contributing

Help is welcome: code, docs, bug reports or questions. Read [CONTRIBUTING.md](CONTRIBUTING.md) to get started, and follow the [Code of Conduct](CODE_OF_CONDUCT.md).

## License

[Apache License 2.0](LICENSE). Copyright © Vivasoft Ltd. and contributors.
