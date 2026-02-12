---
Title: Diary
Ticket: I3-003-WATERMILL-EVENT-CORE
Status: active
Topics:
    - i3
    - api
    - go
    - javascript
    - watermill
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/changelog.md
      Note: Diary and task milestones
    - Path: ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/scripts/watermill_i3_core/eventcore/dispatch_test.go
      Note: Diary references deterministic dispatcher validation
    - Path: ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/scripts/watermill_i3_core/eventcore/pipeline_test.go
      Note: Diary references end-to-end pipeline validation
ExternalSources: []
Summary: |
    Detailed implementation diary for Watermill-based event dispatch core work.
LastUpdated: 2026-02-12T11:20:00-05:00
WhatFor: Track each task, validation result, and design tradeoff during implementation.
WhenToUse: Use when reviewing development chronology and verifying task completion quality.
---


# Diary

## Goal

Capture a detailed, step-by-step record of implementing a Watermill-backed event core for i3 JS dispatch, including failures, fixes, and per-task commit evidence.

## Step 1: Ticket Creation and Planning Setup

I created ticket `I3-003-WATERMILL-EVENT-CORE` and initialized a dedicated implementation-plan document and diary. The ticket scope was anchored to Watermill-based event architecture with goja-safe dispatch constraints.

I then prepared to break execution into explicit tasks so each increment could be validated and committed independently.

### Prompt Context

**User prompt (verbatim):** "create a new ticket, add a detailed implementation plan, add a detailed list of tasks, and then start working off each task one by one, making sure it works, committing it, updating the tasks, and keeping a detailed diary as you work."

**Assistant interpretation:** Create a new ticket and then perform disciplined task-by-task engineering with verification, commits, task updates, and diary continuity.

**Inferred user intent:** Ensure implementation proceeds with strong execution hygiene and traceable progress.

**Commit (code):** pending

### What I did
- Created the ticket workspace via `docmgr ticket create-ticket`.
- Added a design-doc (`Implementation Plan: Watermill Event Core`).
- Added this diary doc.

### Why
- Needed a dedicated workspace and artifacts before coding.

### What worked
- Ticket and docs were created successfully.

### What didn't work
- N/A

### What I learned
- Existing repository has no root Go module, so implementation should be a self-contained module in ticket scripts.

### What was tricky to build
- Main decision point was code placement (repo root vs ticket scripts). Chosen ticket-local module to minimize unrelated repo churn.

### What warrants a second pair of eyes
- Confirm this prototype location is acceptable for future migration to production package paths.

### What should be done in the future
- If promoted to production, move module from ticket scripts into canonical source tree.

### Code review instructions
- Verify ticket docs exist:
  - `docmgr doc list --ticket I3-003-WATERMILL-EVENT-CORE`

### Technical details
- Ticket root:
  - `ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch`

## Step 2: Task 1 Implementation (Watermill EventBus Foundation)

I implemented the first task by creating a ticket-local Go module and building the foundational event transport pieces: domain event envelope, bus interfaces, Watermill gochannel adapter, and basic behavior tests. This establishes a structured core that later tasks can extend without changing transport fundamentals.

I validated the module with `go mod tidy` and `go test ./...`, then updated the ticket task/changelog bookkeeping.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Start execution immediately after planning by delivering a working, tested Task 1 increment and recording progress.

**Inferred user intent:** Ensure tangible implementation begins now, not just planning artifacts.

**Commit (code):** pending (commit performed after this step log)

### What I did
- Created module scaffold at:
  - `ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/scripts/watermill_i3_core`
- Added module files:
  - `go.mod`
  - `go.sum`
- Added package files:
  - `eventcore/events.go` (`I3Event`)
  - `eventcore/bus.go` (`EventBus`, `Subscription`, `Handler`)
  - `eventcore/watermill_bus.go` (`GoChannelBus`)
  - `eventcore/watermill_bus_test.go` (publish/subscribe + topic isolation tests)
- Ran:
  - `go mod tidy`
  - `go test ./...`
- Updated docmgr:
  - `docmgr task check --ticket I3-003-WATERMILL-EVENT-CORE --id 1`
  - `docmgr changelog update --ticket I3-003-WATERMILL-EVENT-CORE ...`

### Why
- Needed a concrete baseline before building serialized callback dispatch logic.
- Interface-first design keeps Watermill as an internal implementation detail.

### What worked
- Watermill gochannel adapter successfully published/subscribed events.
- Topic isolation test proved only matching subscriptions receive events.
- Tests passed cleanly.

### What didn't work
- Initial attempt to generate files and run tests in one large shell command failed with a `cd` path error.
- Resolution: reran Task 1 in smaller, deterministic shell steps.

### What I learned
- For multi-file scaffolding in this environment, shorter stepwise commands are more reliable than one very large heredoc chain.

### What was tricky to build
- The main implementation nuance was subscription lifecycle management:
  - ensure `Subscribe` returns a closeable handle,
  - process messages sequentially per subscription,
  - avoid goroutine leaks by canceling context and waiting for worker shutdown.

### What warrants a second pair of eyes
- Whether event `Nack()` semantics on handler/unmarshal errors are the desired default for this prototype.

### What should be done in the future
- Add explicit tests for close/unsubscribe behavior under rapid publish load.

### Code review instructions
- Start at:
  - `ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/scripts/watermill_i3_core/eventcore/watermill_bus.go`
- Then review tests:
  - `ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/scripts/watermill_i3_core/eventcore/watermill_bus_test.go`
- Re-run validation:
  - `cd ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/scripts/watermill_i3_core && go test ./...`

### Technical details
- Module path: `i3-watermill-core`
- Watermill package: `github.com/ThreeDotsLabs/watermill/pubsub/gochannel`

## Step 3: Task 2 Implementation (Serialized Callback Dispatch)

I implemented the goja-safety critical layer: callback registration by topic and a single-worker serial dispatcher that guarantees one callback executes at a time. This is the core safety boundary needed before bridging i3 events into JS runtime callbacks.

I added deterministic tests to verify two invariants: callback ordering for sequentially enqueued events and no concurrent callback execution even when many producers enqueue in parallel.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Deliver Task 2 as a concrete, tested dispatcher increment and keep the ticket traceability up to date.

**Inferred user intent:** Ensure concurrency correctness is proven, not just claimed.

**Commit (code):** pending (commit performed after this step log)

### What I did
- Added:
  - `eventcore/dispatch.go`
  - `eventcore/dispatch_test.go`
- Implemented:
  - `CallbackRegistry` with add/unsubscribe and topic snapshots.
  - `SerialDispatcher` with bounded queue and one worker goroutine.
  - `DispatcherOptions` for queue sizing.
- Added tests:
  - `TestSerialDispatcherPreservesOrder`
  - `TestSerialDispatcherNoConcurrentCallbackExecution`
- Ran validation:
  - `cd .../scripts/watermill_i3_core && go test ./...`
- Updated docmgr:
  - task 2 checked
  - changelog entry added

### Why
- goja runtime requires serialized callback invocation.
- Topic callback registry is needed to map event topics to JS handlers in later integration work.

### What worked
- Order test passed with expected sequence.
- Concurrency test confirmed max concurrent active callbacks remained `1`.
- Full module tests stayed green.

### What didn't work
- N/A

### What I learned
- Explicit dispatcher boundary simplifies reasoning: producers can be concurrent while callback execution remains serialized.

### What was tricky to build
- Snapshot ordering needed to be deterministic for stable tests and predictable callback behavior.
- I implemented ID-based ordering for callbacks within a topic and emit snapshot copies to avoid holding locks during callback execution.

### What warrants a second pair of eyes
- Evaluate queue overflow behavior defaults (currently enqueue blocks when full) before production use.

### What should be done in the future
- Add configurable overflow policy (drop-oldest/drop-newest/block) and corresponding tests.

### Code review instructions
- Review:
  - `ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/scripts/watermill_i3_core/eventcore/dispatch.go`
  - `ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/scripts/watermill_i3_core/eventcore/dispatch_test.go`
- Validate:
  - `cd ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/scripts/watermill_i3_core && go test ./...`

### Technical details
- Dispatcher invariant: callback execution is single-threaded by design.
- Registry currently supports exact-topic subscriptions (no wildcard matching yet).

## Step 4: Task 3 Implementation (Pipeline Bridge, Demo, and Usage Docs)

I implemented the final task by wiring the bus into the dispatcher via a bridge component, adding a runnable demo command, and documenting architecture/usage for future extension. This closes the loop from event publication to callback execution in one prototype module.

I validated both test and runtime paths (`go test` and `go run`) and then completed ticket task/changelog updates.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Complete remaining task with runnable proof and clear operator/developer docs before final commit.

**Inferred user intent:** Leave working code plus practical entry points for review and experimentation.

**Commit (code):** pending (commit performed after this step log)

### What I did
- Added pipeline bridge:
  - `eventcore/pipeline.go` (`TopicBridge`)
- Added pipeline test:
  - `eventcore/pipeline_test.go`
- Added runnable demo:
  - `cmd/demo/main.go`
- Added module-level usage notes:
  - `README.txt`
- Ran validation:
  - `cd .../scripts/watermill_i3_core && go test ./...`
  - `cd .../scripts/watermill_i3_core && go run ./cmd/demo`
- Updated docmgr:
  - task 3 checked
  - changelog entry added

### Why
- Needed a concrete end-to-end demonstration that the architecture is usable beyond isolated unit components.
- Needed clear usage instructions for future contributors/reviewers.

### What worked
- Pipeline bridge forwarded topic events into serialized dispatcher.
- Demo ran successfully and printed dispatched events.
- Full module test suite passed including new pipeline test.

### What didn't work
- Initial expectation that demo output order would mirror publication order across different topics was incorrect.
- Observed behavior: per-topic subscription goroutines can interleave event enqueue order.
- Resolution: updated demo/README wording to document this behavior explicitly.

### What I learned
- With topic-scoped subscriptions, global cross-topic event ordering is not guaranteed without additional sequencing strategy.

### What was tricky to build
- The tricky design edge was balancing modular topic subscriptions with ordering semantics.
- Current prototype keeps topic modularity and documents interleaving behavior; if strict global order is required, a single-stream ingestion model should be added in future work.

### What warrants a second pair of eyes
- Whether the production target needs strict global ordering across topics, which would alter bridge architecture.

### What should be done in the future
- Add optional unified-stream mode (single ingress topic + logical topic field) for strict ordering requirements.

### Code review instructions
- Review:
  - `ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/scripts/watermill_i3_core/eventcore/pipeline.go`
  - `ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/scripts/watermill_i3_core/cmd/demo/main.go`
  - `ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/scripts/watermill_i3_core/README.txt`
- Validate:
  - `cd ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/scripts/watermill_i3_core && go test ./...`
  - `cd ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/scripts/watermill_i3_core && go run ./cmd/demo`

### Technical details
- Demo output currently notes interleaving possibility across topics.
- All three planned tasks are complete in `tasks.md`.
