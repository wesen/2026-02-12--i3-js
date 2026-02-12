---
Title: Diary
Ticket: I3-004-GOJA-LIB-IMPLEMENTATION
Status: active
Topics:
    - i3
    - api
    - go
    - javascript
    - watermill
    - implementation
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: go/i3-goja-lib/README.md
      Note: Task 4 usage documentation
    - Path: go/i3-goja-lib/eventcore/watermill_bus_test.go
      Note: Task 1 validation evidence
    - Path: go/i3-goja-lib/gojamodule/module_test.go
      Note: Task 3 JS integration coverage
    - Path: go/i3-goja-lib/runtime/service_test.go
      Note: Task 2 pipeline correctness
ExternalSources: []
Summary: |
    Detailed diary for real go+goja i3 JS library implementation with per-task validation and commits.
LastUpdated: 2026-02-12T13:43:00-05:00
WhatFor: Track implementation chronology with exact commands, failures, and validation evidence.
WhenToUse: Use when reviewing execution quality and historical decisions.
---


# Diary

## Goal

Record precise task-by-task implementation progress for the real go+goja i3 JS library, including validation output and commit lineage.

## Step 1: Ticket Bootstrap, Guide Authoring, and Task Breakdown

I created the implementation ticket and authored a detailed, execution-ready implementation guide with package layout, API contract, task breakdown, risks, and validation gates. I also prepared task tracking to enforce one-task-at-a-time delivery with commits and diary updates.

This step intentionally front-loaded planning precision to reduce ambiguity before writing production code.

### Prompt Context

**User prompt (verbatim):** "yes, detailed tasks and also a detailed and precise implementation guide document, stored in the ticket, which you then upload to remarkable.

Then work on the tasks one by one, committing to git and checkign them off as you go, continuing to keep a diary."

**Assistant interpretation:** Start a new implementation ticket, produce a precise guide and tasks, upload guide first, then execute tasks sequentially with validation, commits, and diary continuity.

**Inferred user intent:** Move from prototype/research to disciplined production implementation workflow with strong documentation and traceability.

**Commit (code):** N/A (bootstrap docs committed in e11b48b)

### What I did
- Created ticket: `I3-004-GOJA-LIB-IMPLEMENTATION`.
- Added implementation guide doc.
- Added diary doc.
- Prepared to replace placeholder task list with concrete implementation tasks.

### Why
- Needed explicit architecture and sequence controls before coding a non-trivial module.

### What worked
- Ticket and docs created successfully.

### What didn't work
- N/A

### What I learned
- Existing repo structure has no root production Go module; introducing one under `go/i3-goja-lib` is the cleanest path.

### What was tricky to build
- Scope boundary between “real implementation” and “full productization” required explicit non-goals in guide.

### What warrants a second pair of eyes
- Confirm package layout and JS API surface are acceptable before deep implementation begins.

### What should be done in the future
- After this ticket, decide whether to merge module into root workspace or keep as nested module.

### Code review instructions
- Review guide:
  - `ttmp/2026/02/12/I3-004-GOJA-LIB-IMPLEMENTATION--real-go-goja-i3-js-library-implementation/design-doc/01-implementation-guide-go-goja-i3-js-library.md`

### Technical details
- Ticket path:
  - `ttmp/2026/02/12/I3-004-GOJA-LIB-IMPLEMENTATION--real-go-goja-i3-js-library-implementation`

## Step 2: Task 1 Event Core Implementation

I implemented the production event core module under `go/i3-goja-lib/eventcore` with strict transport abstraction, deterministic callback ordering, and a single-worker dispatcher boundary. The goal was to make concurrency behavior explicit before adding connector/runtime layers.

I validated the package with unit tests and committed the code as an isolated first implementation commit.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Complete Task 1 first, validate it, commit it, and reflect the result in ticket tracking.

**Inferred user intent:** Ensure the implementation starts with a hardened, test-backed event foundation rather than jumping directly to JS bindings.

**Commit (code):** c769caf — "i3-goja-lib: implement eventcore foundation"

### What I did
- Added event envelope, bus interface, and Watermill gochannel bus implementation.
- Added callback registry with deterministic registration-order snapshots.
- Added serial dispatcher with queueing and close semantics.
- Added topic bridge to route bus topics into dispatcher queue.
- Added unit tests for bus publish/subscribe, topic isolation, callback ordering, and non-concurrent callback execution.
- Ran: `cd go/i3-goja-lib && go test ./eventcore/...`.

### Why
- Task 1 is the concurrency and transport backbone required for safe runtime/goja integration later.

### What worked
- `go test ./eventcore/...` passed and validated ordering and single-callback-worker behavior.

### What didn't work
- N/A

### What I learned
- A deterministic callback registry snapshot simplifies test assertions and avoids flaky ordering in downstream runtime tests.

### What was tricky to build
- Ensuring dispatcher semantics remained strictly serial under concurrent enqueue calls required dedicated stress-style test coverage.

### What warrants a second pair of eyes
- Dispatcher shutdown behavior under high queue pressure and cancellation timing.

### What should be done in the future
- Consider explicit queue backpressure policy configuration (drop/block) if load requirements increase.

### Code review instructions
- Start here:
  - `go/i3-goja-lib/eventcore/dispatcher.go`
  - `go/i3-goja-lib/eventcore/registry.go`
  - `go/i3-goja-lib/eventcore/watermill_bus.go`
- Validate with:
  - `cd go/i3-goja-lib && go test ./eventcore/...`

### Technical details
- Task check: `docmgr task check --ticket I3-004-GOJA-LIB-IMPLEMENTATION --id 1`
- Changelog updated with commit and related files.

## Step 3: Task 2 Connector and Runtime Service Wiring

I implemented the connector layer (`i3client`) with both a real go-i3-backed connector and a deterministic fake connector for tests, then built the runtime service that wires connector events through the internal bus/dispatcher pipeline into a poll-drained callback queue.

The initial runtime test failed due to topic mismatch between subscribed event-type names and emitted normalized topics; I corrected the wiring to route through one internal bus topic and preserve the actual event topic in metadata.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Deliver Task 2 with robust connector/service behavior, tests, and explicit failure handling.

**Inferred user intent:** Move from eventcore primitives to a real executable runtime path that is testable without depending on a live i3 session.

**Commit (code):** cc5c4c6 — "i3-goja-lib: add i3 connector and runtime service"

### What I did
- Added connector interface and normalized connector event model.
- Implemented real connector using `go.i3wm.org/i3/v4` command/query/subscribe APIs.
- Implemented fake connector with deterministic emit hooks and failure injection fields.
- Implemented runtime service with:
  - passthrough `Command/GetVersion/GetWorkspaces`
  - `StartEvents/StopEvents`
  - callback registration (`On`)
  - poll-driven callback execution (`Poll`)
- Added runtime and connector tests covering start/stop, event flow, and error propagation.
- Ran:
  - `cd go/i3-goja-lib && go test ./i3client/... ./runtime/...`

### Why
- Task 2 bridges core event plumbing with real i3 operations and creates the execution surface required by goja bindings.

### What worked
- Fake connector enabled deterministic runtime tests and reliable failure-path assertions.
- Final connector->bus->queue pipeline tests passed.

### What didn't work
- First test run failed:
  - Command: `cd go/i3-goja-lib && go test ./i3client/... ./runtime/...`
  - Error: `--- FAIL: TestServiceEventFlowAndPoll ... timed out waiting for callback`
- Root cause: bridge subscribed to `workspace` while emitted event topic was `i3.workspace.focus`.
- Fix: introduced internal bus topic `__i3.events` and carried real topic in event metadata for queue remapping.

### What I learned
- Connector event-type subscriptions and normalized topic names must be decoupled to avoid brittle change-specific routing assumptions.

### What was tricky to build
- The trickiest part was preserving both static subscription semantics and dynamic change-rich event topics without wildcard bus subscriptions.

### What warrants a second pair of eyes
- The shutdown sequence in `StopEvents()` under simultaneous connector close + bridge close when integrated with real i3 IPC interruptions.

### What should be done in the future
- Add stress tests for high event throughput and queue saturation behavior.

### Code review instructions
- Start here:
  - `go/i3-goja-lib/i3client/goi3_connector.go`
  - `go/i3-goja-lib/runtime/service.go`
  - `go/i3-goja-lib/runtime/service_test.go`
- Validate with:
  - `cd go/i3-goja-lib && go test ./i3client/... ./runtime/...`

### Technical details
- Task check: `docmgr task check --ticket I3-004-GOJA-LIB-IMPLEMENTATION --id 2`
- Changelog updated with commit `cc5c4c6`.

## Step 4: Task 3 goja Module API and Integration Tests

I implemented the goja-facing module layer and installed a global `i3` object with the required JS verbs for command/query/event lifecycle and queue polling. The module wraps runtime service calls and keeps callback execution bound to `i3.poll()` so JS execution remains on the runtime owner goroutine.

Integration tests validated that scripts can register callbacks, start events, emit through the fake connector path, drain via `i3.poll()`, and stop cleanly.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Complete Task 3 by exposing the service through JavaScript APIs and proving behavior with runtime-level tests.

**Inferred user intent:** Ensure the implementation is usable from JS in the expected scripting style, not only from Go unit tests.

**Commit (code):** 4eb791c — "i3-goja-lib: implement goja i3 module bindings"

### What I did
- Added goja module package with installation entrypoint and API wiring.
- Implemented JS methods:
  - `command`
  - `getVersion`
  - `getWorkspaces`
  - `on`
  - `poll`
  - `startEvents`
  - `stopEvents`
- Added argument conversion helpers for string/int/[]string contracts.
- Added integration tests executing JS snippets in goja against runtime+fake connector.
- Ran:
  - `cd go/i3-goja-lib && go test ./gojamodule/...`

### Why
- Task 3 is the contract boundary users consume; correctness here determines whether the library is practically scriptable.

### What worked
- API installation and query methods worked on first pass.
- Event lifecycle test passed after race fix.

### What didn't work
- First test run failed:
  - Command: `cd go/i3-goja-lib && go test ./gojamodule/...`
  - Error: `Error: expected one drained event`
- Root cause: asynchronous pipeline sometimes required more than one immediate poll attempt.
- Fix: replaced single poll assertion with bounded poll loop (deadline + short sleep).

### What I learned
- Integration tests for async event paths should be deterministic with bounded retries, not one-shot assumptions.

### What was tricky to build
- Coordinating JS callback assertions with asynchronous connector->bus->queue delivery without introducing flakiness.

### What warrants a second pair of eyes
- Callback error semantics: callback exceptions currently panic through goja call path; validate whether this is desired API behavior.

### What should be done in the future
- Add explicit error channel/reporting option for callback failures to avoid panic-based propagation.

### Code review instructions
- Start here:
  - `go/i3-goja-lib/gojamodule/module.go`
  - `go/i3-goja-lib/gojamodule/callbacks.go`
  - `go/i3-goja-lib/gojamodule/module_test.go`
- Validate with:
  - `cd go/i3-goja-lib && go test ./gojamodule/...`

### Technical details
- Task check: `docmgr task check --ticket I3-004-GOJA-LIB-IMPLEMENTATION --id 3`
- Changelog updated with commit `4eb791c`.

## Step 5: Task 4 Demo, README, and Full Validation

I added a runnable demo command and module README so the implementation can be verified and onboarded without reading internals first. The demo uses the fake connector path and exercises install, event subscription, event emission, poll draining, and state output in one executable flow.

I reran the full validation gates after committing demo/docs to confirm the repository state matches the documented acceptance criteria.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Finish Task 4 by providing runnable usage artifacts and proving all packages pass end-to-end validation.

**Inferred user intent:** Make the implementation reviewable and usable immediately, with deterministic validation commands.

**Commit (code):** 5078ccb — "i3-goja-lib: add demo program and usage README"

### What I did
- Added `go/i3-goja-lib/cmd/demo/main.go`:
  - installs module into goja
  - starts events
  - emits fake workspace-focus event
  - polls with bounded loop
  - prints resulting state
- Added `go/i3-goja-lib/README.md` with package map, API contract, usage snippet, and validation commands.
- Ran:
  - `cd go/i3-goja-lib && go test ./...`
  - `cd go/i3-goja-lib && go run ./cmd/demo`

### Why
- Task 4 requires both practical usage guidance and an executable demonstration artifact.

### What worked
- Full validation succeeded across all packages and demo execution.
- Demo reliably showed delivered event (`seen: ["2"]`) after bounded polling loop.

### What didn't work
- Earlier one-shot demo polling was nondeterministic and could print empty `seen`.
- Fix: switched to bounded polling loop with deadline and short sleep.

### What I learned
- Even demo binaries should include bounded async waits when showcasing event pipelines.

### What was tricky to build
- Keeping demo minimal while still showing all lifecycle primitives (install/start/emit/poll/inspect).

### What warrants a second pair of eyes
- Decide whether demo should optionally use real i3 connector mode (`--real`) in addition to deterministic fake mode.

### What should be done in the future
- Add optional integration demo path that runs against harness (`scripts/i3-xvfb-harness.sh`) when available.

### Code review instructions
- Start here:
  - `go/i3-goja-lib/cmd/demo/main.go`
  - `go/i3-goja-lib/README.md`
- Validate with:
  - `cd go/i3-goja-lib && go test ./...`
  - `cd go/i3-goja-lib && go run ./cmd/demo`

### Technical details
- Task check: `docmgr task check --ticket I3-004-GOJA-LIB-IMPLEMENTATION --id 4`
- Changelog updated with commit `5078ccb`.
