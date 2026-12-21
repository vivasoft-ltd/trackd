# 0007. Manual dependency wiring, no DI framework

**Status:** Accepted

## Context

The server has about a dozen components to build and connect: config, logger, two clients, a cache, four repositories, three services, a worker and the HTTP server.

## Decision

- `cmd/server.go` builds everything by hand, in order, with plain constructors, and closes resources with `defer` in reverse order.
- The long-running parts (HTTP server, ping writer, tracker) run under one `errgroup` that shares a context from `signal.NotifyContext`. SIGINT or SIGTERM, or any part failing, cancels the context and every part shuts down. The HTTP server drains open requests within `app.timeouts.shutdown`.
- `ctx` is the first parameter of every function that does I/O, from the handler down to the driver, so request deadlines (`app.timeouts.request`) and shutdown reach PostgreSQL and KeyDB.

## Consequences

- The whole dependency graph is readable in one function, with no reflection, code generation or framework to learn.
- Adding a component means editing `runServe`. At this size that is a feature, not a cost; a DI library becomes worth it only when the graph is much larger.
