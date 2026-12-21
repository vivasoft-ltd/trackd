# 0003. Ingest through a capped KeyDB queue and a batch writer

**Status:** Accepted

## Context

Devices send many small pings. Writing each one to PostgreSQL inside the request makes latency depend on the database and turns a slow or restarting database into failed requests from every device.

## Decision

- `POST /new/ping` validates the ping, checks that the member belongs to the group, and pushes it onto a KeyDB list (`repository.PingQueue`). The push is a Lua script that only adds while the list is shorter than `app.ping_queue_limit`.
- If the queue is full the server answers **503 with `Retry-After`** and does not keep the ping. The client is expected to keep it and retry. That is back-pressure instead of unbounded memory growth.
- `worker.PingWriter` drains the queue every second in batches of 100 with `app.db_writers` goroutines. A batch that fails is pushed back (requeue ignores the cap so nothing is lost). If the database rejects a batch because of bad data, the pings are inserted one by one and only the rejected ones are dropped, so one bad ping cannot block the queue.
- On shutdown the writer finishes and requeues in-flight batches using `context.WithoutCancel`.
- `received_at` is set by the server and made unique per member to the microsecond, because it is part of the primary key.

## Consequences

- Request latency does not depend on the database, and short database outages are absorbed by the queue.
- A ping that got a 2xx is durable only as far as KeyDB is (AOF is on in `deploy/docker/cache.yaml`).
- History reads can lag writes by about one writer interval.
- The queue is shared by all replicas, so any replica can write any ping.
