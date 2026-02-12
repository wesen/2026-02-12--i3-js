# Watermill i3 Event Core Prototype

This module demonstrates a structured event-dispatch core for an i3 JavaScript API runtime.

## Architecture

- `eventcore/GoChannelBus`: Watermill-backed in-memory event bus implementing `EventBus`.
- `eventcore/CallbackRegistry`: Topic-to-callback registry.
- `eventcore/SerialDispatcher`: Single-worker callback executor (goja-safe boundary).
- `eventcore/TopicBridge`: Bus topic subscription bridge into serial dispatcher.
- `cmd/demo`: End-to-end demo that publishes synthetic i3 events and prints dispatch order.

## Why this shape

- Keeps Watermill as internal implementation detail behind `EventBus`.
- Allows concurrent event producers while guaranteeing serialized callback execution.
- Makes extension points explicit for metrics, filtering, retry policy, and alternate brokers.

## Run

```bash
cd ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/scripts/watermill_i3_core

go test ./...
go run ./cmd/demo
```

Expected demo output includes dispatched event lines followed by `demo complete`.
Note: events from different topics may interleave because each topic has its own bus subscription.
