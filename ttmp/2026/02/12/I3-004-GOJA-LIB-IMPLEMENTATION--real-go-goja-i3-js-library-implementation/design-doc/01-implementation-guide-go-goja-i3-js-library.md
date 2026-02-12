---
Title: 'Implementation Guide: go+goja i3 JS Library'
Ticket: I3-004-GOJA-LIB-IMPLEMENTATION
Status: active
Topics:
    - i3
    - api
    - go
    - javascript
    - watermill
    - implementation
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: go/i3-goja-lib/cmd/demo/main.go
      Note: Executable usage reference
    - Path: go/i3-goja-lib/eventcore/dispatcher.go
      Note: Serial callback execution contract
    - Path: go/i3-goja-lib/gojamodule/module.go
      Note: JS API installation surface
    - Path: go/i3-goja-lib/runtime/service.go
      Note: Connector-to-bus-to-queue architecture
ExternalSources:
    - https://pkg.go.dev/go.i3wm.org/i3/v4
    - https://github.com/dop251/goja
    - https://watermill.io/
Summary: |
    Precise implementation guide for building a real go+goja i3 JavaScript library with Watermill-backed event core.
LastUpdated: 2026-02-12T11:47:00-05:00
WhatFor: Convert prior research/prototype work into a production-oriented implementation plan with exact tasks and validation gates.
WhenToUse: Use while implementing and reviewing the real go+goja i3 library.
---


# Implementation Guide: go+goja i3 JS Library

## Executive Summary

This guide defines the real implementation path for an embeddable JavaScript i3 library in Go, powered by goja for runtime bindings and Watermill for structured event dispatch.

Target outcome:

- A reusable Go module exposing an installable goja API.
- Real i3 command/query integration via `go.i3wm.org/i3/v4`.
- Structured event pipeline with strict single-thread JS callback execution safety.
- Unit and integration tests proving correctness and stability.

## Problem Statement

Prior tickets produced research and a Watermill prototype, but not a production-ready go+goja module that scripts can actually load and use. We need to close that gap with concrete package structure, tested API behavior, and repeatable validation commands.

## Scope

In scope:

- New module under `go/i3-goja-lib`.
- Core event bus + dispatcher package.
- i3 connector and service layer.
- goja JS API binding package.
- Tests and sample usage snippets.

Out of scope (this ticket):

- Full wildcard topic routing DSL.
- Remote brokers (Kafka/NATS) beyond in-memory bus.
- CI integration in external pipelines.

## Target Package Layout

```text
go/i3-goja-lib/
  go.mod
  i3js/
    types.go
    errors.go
    options.go
  eventcore/
    bus.go
    watermill_bus.go
    registry.go
    dispatcher.go
    bridge.go
  i3client/
    connector.go
    goi3_connector.go
    fake_connector.go
  runtime/
    service.go
    hooks.go
  gojamodule/
    module.go
    conversions.go
    callbacks.go
  cmd/demo/
    main.go
  README.md
```

## API Contract (v1)

JS surface (installed as `i3` object):

- `i3.command(cmd: string): CommandResult[]`
- `i3.getVersion(): object`
- `i3.getWorkspaces(): object[]`
- `i3.on(topic: string, fn: function): function` (returns unsubscribe)
- `i3.poll(max?: number): number` (drains queued callbacks on runtime goroutine)
- `i3.startEvents(topics: string[]): void`
- `i3.stopEvents(): void`

Safety contract:

- JS callbacks are never executed concurrently.
- JS callbacks execute only when `poll()` is called on runtime owner goroutine.

## Design Decisions

1. Watermill remains internal behind `eventcore.EventBus`.
2. Real i3 connector uses `go.i3wm.org/i3/v4` with command/query and event subscribe paths.
3. Callback dispatch into goja is queue-based and pull-drained (`poll`) to preserve runtime safety.
4. Integration tests rely on existing harness (`scripts/i3-xvfb-harness.sh`) when i3 environment is available.

## Detailed Task Plan

### Task 1: Scaffold real module and hardened event core

Deliverables:

- Module scaffold in `go/i3-goja-lib`.
- Event types and error model.
- Watermill bus + callback registry + serial dispatcher + bridge.
- Unit tests for publish/subscribe, ordering, non-concurrency.

Validation gates:

- `cd go/i3-goja-lib && go test ./eventcore/...`

### Task 2: Implement i3 connector + runtime service layer

Deliverables:

- Connector interface and real go-i3 connector implementation.
- Fake connector for deterministic tests.
- Runtime service wiring connector -> event bus -> callback queue.
- Tests for start/stop events, command/query passthrough, and error propagation.

Validation gates:

- `cd go/i3-goja-lib && go test ./i3client/... ./runtime/...`

### Task 3: Implement goja module binding and callback pump

Deliverables:

- `gojamodule.Install(runtime, service)`.
- JS-callable methods (`command`, `getVersion`, `getWorkspaces`, `on`, `poll`, `startEvents`, `stopEvents`).
- Runtime integration tests executing JS snippets through goja.

Validation gates:

- `cd go/i3-goja-lib && go test ./gojamodule/...`

### Task 4: Demo + docs + full validation

Deliverables:

- `cmd/demo` with script-like usage.
- `README.md` with API examples and lifecycle notes.
- Ticket docs/diary/changelog updates.

Validation gates:

- `cd go/i3-goja-lib && go test ./...`
- `cd go/i3-goja-lib && go run ./cmd/demo`

## Implementation Checklist

For each task:

1. Implement code in scoped package(s).
2. Run task-specific tests.
3. Update ticket task status (`docmgr task check`).
4. Update changelog entry with file links.
5. Append detailed diary step with failures and fixes.
6. Commit scoped changes.

## Risk Register

1. goja callback safety violations
- Mitigation: `poll()`-driven callback execution only.

2. i3 event subscription duplication
- Mitigation: subscription state guard in runtime service.

3. Event queue overflow behavior ambiguity
- Mitigation: explicit queue options + tests for blocking/default behavior.

4. Environment-dependent integration tests
- Mitigation: fake connector tests for deterministic coverage; optional harness-backed integration tests.

## Review Guide

Primary review order:

1. `eventcore/` for safety invariants.
2. `i3client/` and `runtime/` for transport correctness.
3. `gojamodule/` for JS contract and callback pump semantics.
4. `cmd/demo` and `README.md` for usability.

## References

- go-i3 docs: https://pkg.go.dev/go.i3wm.org/i3/v4
- goja project: https://github.com/dop251/goja
- Watermill docs: https://watermill.io/
- Prior research ticket: `ttmp/2026/02/12/I3-002-JS-API-DESIGN--research-and-design-js-api-around-go-i3/`
- Prior prototype ticket: `ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/`
