---
title: Command line
description: The commands of the trackd binary.
sidebar:
  order: 2
---

The `trackd` binary has three commands. All of them read the config file from `APP_CONFIG`.

| Command | What it does |
|---|---|
| `trackd serve` | Starts the server. Needs `APP_KEY`. |
| `trackd migrate` | Creates or updates the database tables. Run it before `serve`, and after every upgrade. |
| `trackd healthcheck` | Exits `0` if the server accepts connections on its port, `1` if not. |
| `trackd --version` | Prints the version and commit. |

```sh
export APP_CONFIG=/etc/trackd/config.yaml
export APP_KEY=...   # from your secret manager

trackd migrate
trackd serve
```

In the container image, `trackd` is the entrypoint, so pass the command as the argument:

```sh
docker run ... ghcr.io/vivasoft-ltd/trackd:<version> serve
```

## Stopping

On `Ctrl+C` or `SIGTERM`, the server stops taking new requests, finishes open ones (up to `app.timeouts.shutdown`), and finishes saving the batches it is working on. Pings still waiting in the queue stay in KeyDB, and the next server to start saves them.
