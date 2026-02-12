---
Title: 'Research: JS API Design Around go-i3'
Ticket: I3-002-JS-API-DESIGN
Status: active
Topics:
    - i3
    - api
    - go
    - javascript
    - research
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: ttmp/2026/02/12/I3-002-JS-API-DESIGN--research-and-design-js-api-around-go-i3/scripts/01-basic-command-and-query.js
      Note: Example for imperative API flow
    - Path: ttmp/2026/02/12/I3-002-JS-API-DESIGN--research-and-design-js-api-around-go-i3/scripts/02-events-and-safe-dispatch.js
      Note: Example for subscription lifecycle
    - Path: ttmp/2026/02/12/I3-002-JS-API-DESIGN--research-and-design-js-api-around-go-i3/scripts/03-criteria-builders-and-batch.js
      Note: Example for builders and batch execution
    - Path: ttmp/2026/02/12/I3-002-JS-API-DESIGN--research-and-design-js-api-around-go-i3/scripts/04-daemon-with-reconnect.js
      Note: Example for daemon/reconnect API
    - Path: ttmp/2026/02/12/I3-002-JS-API-DESIGN--research-and-design-js-api-around-go-i3/scripts/README.txt
      Note: Notes about script purpose and status
ExternalSources:
    - https://i3wm.org/docs/ipc.html
    - https://pkg.go.dev/go.i3wm.org/i3/v4
    - https://github.com/dop251/goja
    - https://github.com/sidorares/node-i3
    - https://github.com/acrisci/i3ipc-gjs
    - https://i3ipc-python.readthedocs.io/en/latest/connection.html
Summary: |
    Exhaustive research and architecture options for a JavaScript API built on go.i3wm.org/i3/v4, including alternatives, trade-offs, and example scripts.
LastUpdated: 2026-02-12T10:55:00-05:00
WhatFor: Design a robust JS API for i3 IPC in a Go+goja runtime.
WhenToUse: Use when implementing or reviewing an i3 module exposed to JavaScript via goja.
---



# Research: JS API Design Around go-i3

## Executive Summary

This research evaluates how to design a JavaScript API around `go.i3wm.org/i3/v4` for embedding in a goja runtime. The goal is to keep full IPC power while providing a safer and more ergonomic JS layer for scripts and long-running automations.

Key constraints from primary sources drive the architecture:

1. i3 IPC has a strict request/reply and event model, and event traffic should use a separate socket connection from synchronous request/reply flows.
2. `go.i3wm.org/i3/v4` maps closely to raw IPC and has caveats around event subscription and receiver concurrency.
3. goja runtimes are not goroutine-safe, so callback dispatch must be serialized on the runtime owner goroutine.

Recommended design: a layered API with explicit `Session` objects, separate command/event channels under the hood, and three JS surfaces:

- `raw` surface for 1:1 IPC operations.
- `safe` surface for typed helpers and criteria builders.
- `daemon` surface for long-running event-driven automation with reconnect and backpressure controls.

## Problem Statement

A thin wrapper around `go.i3wm.org/i3/v4` is quick to build but produces a low-level JS interface that is hard to use safely in automation scripts. The biggest failure modes are:

- Event callback races into goja runtime from non-owner goroutines.
- Ambiguous error behavior when issuing command batches.
- Brittle command string construction for criteria-heavy operations.
- Weak recovery behavior in long-running scripts after i3 restart/socket loss.

The design needs to preserve raw power while making typical script workflows concise, predictable, and testable.

## Research Scope and Methodology

Scope covered:

- i3 IPC protocol constraints and socket behavior.
- go-i3 capabilities and caveats.
- goja runtime concurrency constraints.
- Existing JavaScript and Python i3 client patterns for API ergonomics.
- Alternative API shapes for command, query, and event workflows.

Method:

- Reviewed primary docs and package references.
- Mapped constraints to API invariants.
- Evaluated five API architecture alternatives.
- Drafted concrete script examples to test API ergonomics.

## Source-Derived Constraints

### i3 IPC Constraints

From i3 IPC documentation:

- i3 exposes IPC over a Unix socket (`i3 --get-socketpath`, `I3SOCK`, config/standard locations).
- The protocol supports command requests, tree/state queries, and event subscriptions.
- Event listeners should use a separate connection because a subscribed socket enters event mode.

Design consequence:

- JS API must internally maintain distinct command and event channels.

### go-i3 Constraints and Capabilities

From `go.i3wm.org/i3/v4` docs:

- Core primitives are present: `RunCommand`, state getters (`GetTree`, `GetWorkspaces`, etc.), `Subscribe`.
- Subscription caveat: subscribe once per event type; repeated subscriptions can cause duplicate events.
- `EventReceiver` methods are not safe for concurrent use.

Design consequence:

- Wrap subscriptions with an idempotent registry in JS API.
- Single reader goroutine per event receiver.

### goja Runtime Constraint

From goja docs:

- A `Runtime` instance cannot be used concurrently from multiple goroutines.

Design consequence:

- All JS callback invocation must be marshaled onto the runtime owner goroutine via a dispatcher queue.

### Existing Client Ergonomics

From Node/GJS/Python clients:

- Node style favors `command(...)` + `.on("event", cb)`.
- GJS/Python clients expose command/query helpers and event callbacks with a main loop.

Design consequence:

- API should preserve event callback ergonomics, but with explicit loop/backpressure controls suitable for embedded goja.

## API Design Goals

1. Preserve full IPC coverage without forcing raw string-only workflows.
2. Keep one obvious path for common workflows (query -> decide -> command).
3. Prevent runtime races by design.
4. Make long-running scripts resilient by default.
5. Expose observable internals for testing and debugging.

Non-goals:

- Hiding i3 concepts entirely behind an invented layout model.
- Replacing all raw command strings with a complete DSL in v1.

## Alternatives Considered

## Alternative A: Raw 1:1 API Only

Shape:

- `session.runCommand(cmd)`
- `session.getTree()`
- `session.subscribe(type, cb)`

Pros:

- Minimal implementation effort.
- Closest alignment with i3 docs and go-i3.

Cons:

- High accidental complexity for script authors.
- Encourages ad-hoc string interpolation and inconsistent error handling.
- Leaves reconnect/backpressure policies entirely to each script.

Verdict:

- Good as base layer only, insufficient as the full public API.

## Alternative B: EventEmitter-First Unified Session

Shape:

- `session.on("window", cb)` + `session.command(...)`

Pros:

- Familiar JS ergonomics.
- Easy migration path from Node i3 libraries.

Cons:

- Hidden lifecycle complexity (when sockets open/close, how resubscribe works).
- Tempts mixing high-rate events with synchronous command usage on one logical channel.

Verdict:

- Useful ergonomically, but should be explicit about dual-channel internals.

## Alternative C: Promise/Async API

Shape:

- `await session.getTree()`
- async iterators for events.

Pros:

- Modern JS style.
- Explicit asynchrony.

Cons:

- goja embedding environments may not have full async runtime assumptions.
- Additional scheduler complexity if promises are emulated on top of sync Go calls.

Verdict:

- Offer as optional facade later, not as the base API contract.

## Alternative D: Declarative Policy Engine DSL

Shape:

- `policy.when(window.new).if(...).then(...)`

Pros:

- High expressiveness for automation policies.
- Reusable rule packs.

Cons:

- Large design and debugging surface.
- Harder to map directly to low-level IPC semantics.

Verdict:

- Defer; can be built on top of stable session/event primitives.

## Alternative E: Layered Hybrid API (Recommended)

Shape:

- `i3.connect()` -> session
- `session.raw.*` for direct IPC mappings
- `session.*` convenience methods
- `i3.criteria()` and `i3.batch()` helpers
- `i3.daemon(...)` for resilient event loops

Pros:

- Preserves protocol fidelity.
- Gives ergonomic, testable defaults.
- Supports incremental adoption by users with different complexity needs.

Cons:

- More implementation work than pure raw wrapper.
- Requires strict docs to avoid confusion between raw and convenience surfaces.

Verdict:

- Best balance for durability and usability.

## Proposed Solution

Implement a layered JS API around a Go service core:

1. Go service layer (no goja dependencies):

- Command/query client (`cmdConn`).
- Event client (`evtConn`) with subscription state.
- Reconnect policy and resubscribe support.
- Event queue and backpressure metrics.

2. goja adapter layer:

- `require("i3")` module exports constructors/helpers.
- Option decoding and validation.
- Single-threaded callback dispatcher to runtime goroutine.

3. JS public surface:

- `i3.connect(opts)` -> `Session`
- `i3.daemon(opts)` -> resilient runner
- `i3.criteria()` builder
- `i3.batch()` builder
- `i3.tree` utility namespace for traversal helpers

### Proposed Session API (v1)

Core:

- `session.close()`
- `session.health()`
- `session.getVersion()`
- `session.getTree()`
- `session.getWorkspaces()`
- `session.command(cmd)`
- `session.commands(cmds, opts)`

Events:

- `session.subscribe(eventType, callback)` -> `unsubscribe`
- `session.subscribeMany(eventTypes, callback)` -> `unsubscribe`
- `session.loop()` (for hosts that require an explicit event pump)

Safety helpers:

- `session.runBatch(batch, opts)`
- `session.commandFor(criteria, command)`

### Error Model

- Fatal transport/runtime errors: thrown exceptions.
- i3 command reply failures: structured return values (`success`, `error`, command index).
- Batch execution: returns aggregate with partial failures.

### Data Conversion Strategy

- Prefer JSON-shaped objects mirroring IPC payload field names.
- Wrap only targeted helper objects (`CriteriaBuilder`, `BatchBuilder`, `DaemonContext`).

## Design Decisions

1. Dual connection model (command + event) is mandatory.
2. Callback dispatch is always serialized onto goja owner goroutine.
3. Subscription registry enforces one active subscribe call per event set.
4. Reconnect/resubscribe support is first-class for daemon mode.
5. Keep raw command escape hatch in v1; do not force DSL-only commands.

## Example Scripts (Proposed API)

The following concrete examples are stored in ticket scripts:

- `ttmp/2026/02/12/I3-002-JS-API-DESIGN--research-and-design-js-api-around-go-i3/scripts/01-basic-command-and-query.js`
- `ttmp/2026/02/12/I3-002-JS-API-DESIGN--research-and-design-js-api-around-go-i3/scripts/02-events-and-safe-dispatch.js`
- `ttmp/2026/02/12/I3-002-JS-API-DESIGN--research-and-design-js-api-around-go-i3/scripts/03-criteria-builders-and-batch.js`
- `ttmp/2026/02/12/I3-002-JS-API-DESIGN--research-and-design-js-api-around-go-i3/scripts/04-daemon-with-reconnect.js`

They cover:

- Imperative query/command.
- Event subscription lifecycle.
- Safer command construction via criteria/batch builders.
- Long-running reconnecting daemon pattern.

## Implementation Plan

Phase 0: Contract and docs

1. Freeze `Session`, `Daemon`, `CriteriaBuilder`, `BatchBuilder` JS signatures.
2. Publish API behavior tables (errors, reconnect, callback ordering).

Phase 1: Raw core

1. Wrap go-i3 command/query methods.
2. Implement event receiver goroutine + dispatcher queue.
3. Expose `connect`, `command`, query methods, `subscribe`, `close`.

Phase 2: Safety/convenience

1. Add criteria builder and batch executor.
2. Add `health`, reconnect options, subscription dedupe.
3. Add observability counters (events dropped, reconnect attempts).

Phase 3: Daemon surface and tests

1. Add `daemon` abstraction and hooks.
2. Runtime integration tests with i3 in isolated X server harness.
3. Stress tests for event bursts and reconnect churn.

## Testing Strategy

1. Pure Go service tests for command/query/reconnect state machine.
2. goja integration tests for callback delivery ordering and error mapping.
3. End-to-end tests against isolated i3 session (Xvfb) using harness scripts.
4. Contract snapshot tests for returned JSON shapes.

## Open Questions

1. Should `loop()` be mandatory or implicit based on host runtime mode?
2. Should event callbacks default to dropping, buffering, or back-pressuring under overload?
3. How much criteria DSL should be built-in before it becomes too opinionated?
4. Should daemon reconnection be opt-out (default on) or opt-in (default off)?
5. Do we target i3 only in v1, or provide compatibility abstraction for sway IPC deviations?

## References

1. i3 IPC docs: https://i3wm.org/docs/ipc.html
2. go-i3 package docs: https://pkg.go.dev/go.i3wm.org/i3/v4
3. goja docs/README: https://github.com/dop251/goja
4. node-i3 repo (API style baseline): https://github.com/sidorares/node-i3
5. i3ipc-gjs repo (JS/GObject style baseline): https://github.com/acrisci/i3ipc-gjs
6. i3ipc-python connection docs (event loop and reconnect patterns): https://i3ipc-python.readthedocs.io/en/latest/connection.html
