---
Title: 'Implementation Plan: Watermill Event Core'
Ticket: I3-003-WATERMILL-EVENT-CORE
Status: active
Topics:
    - i3
    - api
    - go
    - javascript
    - watermill
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/scripts/watermill_i3_core/README.txt
      Note: Operational usage and extension notes
    - Path: ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/scripts/watermill_i3_core/eventcore/bus.go
      Note: EventBus contract and handler signatures
    - Path: ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/scripts/watermill_i3_core/eventcore/dispatch.go
      Note: Serial callback dispatch boundary
    - Path: ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/scripts/watermill_i3_core/eventcore/pipeline.go
      Note: Bridge from bus topics into dispatcher
    - Path: ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/scripts/watermill_i3_core/eventcore/watermill_bus.go
      Note: Watermill gochannel adapter details
ExternalSources: []
Summary: |
    Detailed plan for building a Watermill-based event core for i3 JS API dispatch with goja-safe callback serialization.
LastUpdated: 2026-02-12T11:19:00-05:00
WhatFor: Provide an execution-ready architecture and phased task plan for Watermill integration.
WhenToUse: Use when implementing event transport/dispatch infrastructure for the i3 JS API module.
---


# Implementation Plan: Watermill Event Core

## Executive Summary

This ticket implements a structured internal event core using Watermill so i3 events can be routed, transformed, observed, and dispatched safely into JavaScript callbacks. The design explicitly preserves goja thread-safety by forcing callback invocation through a single serialized dispatch worker.

Implementation is split into task-sized increments with per-task tests and commits:

1. Build core event bus abstractions + Watermill adapter.
2. Add goja-safe callback dispatcher and registry.
3. Wire a runnable pipeline demo and usage docs.

## Problem Statement

The i3 JS API design identified that ad-hoc goroutine dispatch is brittle for long-term growth. We need a structured internal event core with middleware/observability hooks while maintaining strict single-thread callback invocation for goja runtime safety.

Without a formal core, future additions (metrics, filtering, fan-out, retries, replay, external sinks) become piecemeal and risky.

## Proposed Solution

Build a self-contained Go prototype module in this ticket at:

- `ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/scripts/watermill_i3_core`

Core components:

1. Domain events and envelope model
- `I3Event` with `Topic`, `Timestamp`, `Payload`, and metadata.

2. Internal bus interface
- `EventBus` abstraction with publish/subscribe API independent of Watermill implementation details.

3. Watermill adapter
- `GoChannelBus` adapter using Watermill gochannel pub/sub.

4. Callback dispatch bridge
- `CallbackRegistry` + `SerialDispatcher` that guarantees ordered, single-thread callback invocation.

5. Pipeline wiring and demo
- A small `cmd/demo` that publishes synthetic i3 events and shows callback execution order.

## Design Decisions

1. Keep Watermill internal behind `EventBus` interface.
Reason: preserves flexibility if broker implementation changes later.

2. Use a single dispatch worker for JS callbacks.
Reason: goja runtime cannot be accessed concurrently.

3. Use explicit topic naming (`i3.window.focus`, etc.).
Reason: easier routing, filtering, and observability.

4. Prefer deterministic tests over timing-heavy concurrency tests.
Reason: reduce flakiness while still verifying serialization and ordering.

## Alternatives Considered

1. Direct channel fan-out without Watermill.
- Simpler initially, but lacks structured routing and middleware ecosystem.

2. Call JS callbacks directly from event reader goroutines.
- Violates goja thread-safety and creates race risks.

3. Global singleton event bus.
- Harder to test and compose; explicit instance wiring is cleaner.

## Detailed Implementation Plan

Phase A: Bus foundation

1. Initialize standalone Go module for prototype.
2. Add `EventBus` interface and `I3Event` types.
3. Implement Watermill gochannel adapter.
4. Add tests for publish/subscribe and topic isolation.

Phase B: JS-safe dispatch

1. Add callback registry (subscribe/unsubscribe by topic).
2. Add serial dispatcher with bounded queue options.
3. Add tests for deterministic ordering and no concurrent callback execution.

Phase C: Demo + docs

1. Add runnable demo program showing end-to-end pipeline.
2. Add usage guide and architecture notes under ticket scripts/docs.
3. Run full test suite and document verification commands.

## Task Plan

Task 1: Build Watermill event core foundation
- Deliverables:
  - Go module scaffold.
  - `EventBus` interface.
  - Watermill gochannel adapter.
  - Unit tests for publish/subscribe behavior.
- Validation:
  - `go test ./...` in module passes.

Task 2: Implement serialized callback dispatch bridge
- Deliverables:
  - Callback registry.
  - Serial dispatcher worker.
  - Tests proving callback order and single-thread dispatch semantics.
- Validation:
  - `go test ./... -run Dispatch` passes.

Task 3: Add demo pipeline and operational docs
- Deliverables:
  - `cmd/demo/main.go` with synthetic event flow.
  - `README.txt` with usage and extension points.
  - Ticket doc updates and diary continuation.
- Validation:
  - `go run ./cmd/demo` works.
  - `go test ./...` remains green.

## Open Questions

1. Should queue overflow policy default to drop-oldest, drop-newest, or block publisher?
2. Should callback registry support wildcard topics in v1?
3. Should dispatch metrics be exposed directly from prototype package or via separate middleware layer?

## References

- Ticket research doc: `ttmp/2026/02/12/I3-002-JS-API-DESIGN--research-and-design-js-api-around-go-i3/design-doc/01-research-js-api-design-around-go-i3.md`
- Watermill project docs: https://watermill.io/
- go-i3 docs: https://pkg.go.dev/go.i3wm.org/i3/v4
- goja docs: https://github.com/dop251/goja
