# 0004. Live tracking fan-out over KeyDB pub/sub

**Status:** Accepted

## Context

A viewer watching a member over a WebSocket may be connected to a different replica from the one that received the member's ping.

## Decision

- After queueing a ping, `PingService` publishes it on the KeyDB channel `ping-received:<member_id>` (`repository.PingBus`). A publish failure is logged and does not fail the request, since the ping is already queued.
- Every replica runs one `service.Tracker`, which holds **one** pattern subscription (`ping-received:*`) and fans pings out in-process to the WebSocket subscribers of that member.
- Subscribers get buffered channels. A slow WebSocket client misses pings instead of blocking the tracker.

## Consequences

- Replicas scale horizontally with no sticky sessions.
- There is one KeyDB subscription per replica, not one per viewer.
- Pub/sub is fire-and-forget: a viewer that is disconnected misses pings and must read history to catch up.
- Every replica receives every ping, even for members nobody watches on that replica. This is fine at the current scale; sharding channels is the next step if it is not.
