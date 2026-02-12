---
Title: Diary
Ticket: I3-002-JS-API-DESIGN
Status: active
Topics:
    - i3
    - api
    - go
    - javascript
    - research
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: ttmp/2026/02/12/I3-002-JS-API-DESIGN--research-and-design-js-api-around-go-i3/changelog.md
      Note: Diary references ticket-level publication milestones
    - Path: ttmp/2026/02/12/I3-002-JS-API-DESIGN--research-and-design-js-api-around-go-i3/design-doc/01-research-js-api-design-around-go-i3.md
      Note: Diary tracks evolution of research and design decisions
    - Path: ttmp/2026/02/12/I3-002-JS-API-DESIGN--research-and-design-js-api-around-go-i3/scripts/04-daemon-with-reconnect.js
      Note: Diary references daemon example tradeoffs
    - Path: ttmp/2026/02/12/I3-002-JS-API-DESIGN--research-and-design-js-api-around-go-i3/scripts/README.txt
      Note: Diary tracks validation-driven script note format change
ExternalSources: []
Summary: |
    Detailed implementation diary for the JS API research/design ticket around go-i3 and goja.
LastUpdated: 2026-02-12T10:56:00-05:00
WhatFor: Capture exact research workflow, design trade-offs, failures, and validation steps.
WhenToUse: Use when reviewing how the research document and example scripts were produced.
---



# Diary

## Goal

Capture a step-by-step record of the research and design process for a JavaScript API around `go.i3wm.org/i3/v4`, including source analysis, architecture decisions, example scripts, and publication steps.

## Step 1: Ticket Bootstrap and Documentation Setup

I started by creating a new ticket specifically for JS API research/design and initialized dedicated docs for the research output and diary. This established the workspace for storing all artifacts under one ticket path.

This first step also loaded the go-go-goja module authoring guidance to ensure the design aligned with expected module boundaries (service layer vs goja adapter layer).

### Prompt Context

**User prompt (verbatim):** "Now create a new ticket and do a deep research and analysis and design work to design a JS API around i3 go library. Be exhaustive, explore different alternatives, write some example scripts, and store the result in a research document in the new ticket, then upload to remarkable. Keep a frequent detailed diary as you work."

**Assistant interpretation:** Create a fresh docmgr ticket and produce a comprehensive research/design artifact with alternatives and examples, then upload it to reMarkable and maintain a detailed running diary.

**Inferred user intent:** Generate a high-quality design foundation before implementation, with enough depth for architectural review and future build planning.

**Commit (code):** N/A

### What I did
- Created ticket:
  - `docmgr ticket create-ticket --ticket I3-002-JS-API-DESIGN --title "Research and design JS API around go-i3" --topics i3,api,go,javascript,research`
- Added research doc:
  - `docmgr doc add --ticket I3-002-JS-API-DESIGN --doc-type design-doc --title "Research: JS API Design Around go-i3"`
- Added diary doc:
  - `docmgr doc add --ticket I3-002-JS-API-DESIGN --doc-type reference --title "Diary"`
- Loaded skill guidance:
  - `/home/manuel/.codex/skills/go-go-goja-module-authoring/SKILL.md`

### Why
- Needed a dedicated ticket workspace for isolation and traceability.
- Needed document scaffolding before deep research and drafting.

### What worked
- Ticket and docs were created successfully with expected structure and paths.

### What didn't work
- N/A

### What I learned
- The go-go-goja workflow strongly reinforces a layered contract-first approach, which directly fits this ticket's design goals.

### What was tricky to build
- No technical blockers at this step; this was structural setup.

### What warrants a second pair of eyes
- Whether the selected topic set should include additional taxonomy tags (for example `runtime` or `automation`).

### What should be done in the future
- Ensure vocabulary includes all chosen topics to avoid doctor warnings once docs are finalized.

### Code review instructions
- Verify ticket/docs existence:
  - `docmgr doc list --ticket I3-002-JS-API-DESIGN`

### Technical details
- Ticket root:
  - `ttmp/2026/02/12/I3-002-JS-API-DESIGN--research-and-design-js-api-around-go-i3`

## Step 2: Primary-Source Research and Constraint Extraction

I gathered primary references for i3 IPC semantics, go-i3 API caveats, goja runtime constraints, and existing client API ergonomics (Node/GJS/Python) to derive hard constraints and design invariants.

The key outcome was a concrete set of non-negotiable constraints around dual sockets, event receiver handling, and single-goroutine JS callback execution.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Build the design on high-confidence source material and compare ecosystem API patterns.

**Inferred user intent:** Avoid speculative design by grounding decisions in protocol/runtime realities.

**Commit (code):** N/A

### What I did
- Reviewed sources:
  - `https://i3wm.org/docs/ipc.html`
  - `https://pkg.go.dev/go.i3wm.org/i3/v4`
  - `https://github.com/dop251/goja`
  - `https://github.com/sidorares/node-i3`
  - `https://github.com/acrisci/i3ipc-gjs`
  - `https://i3ipc-python.readthedocs.io/en/latest/connection.html`
- Extracted protocol/runtime constraints and translated them into API requirements.

### Why
- Needed source-backed invariants before evaluating architecture alternatives.

### What worked
- Sources provided enough detail to identify protocol, library, and runtime boundaries.
- Cross-client review surfaced reusable API patterns without forcing direct cloning.

### What didn't work
- GitHub web rendering for some repositories was sparse in browser output; fallback was to use available snippets and docs pages where possible.

### What I learned
- i3 event subscription behavior and go-i3 receiver caveats imply explicit channel/lifecycle design, not just wrapper methods.
- goja runtime concurrency constraint is the dominant implementation risk for event callbacks.

### What was tricky to build
- The challenge was consolidating constraints from multiple abstraction layers:
  - IPC protocol layer (i3)
  - client binding layer (go-i3)
  - runtime execution layer (goja)
- Approach: convert each source fact into a design invariant and reject alternatives violating any invariant.

### What warrants a second pair of eyes
- Verify interpretation of event-channel handling and subscription deduping assumptions against latest go-i3 behavior.

### What should be done in the future
- During implementation, add contract tests that explicitly cover each extracted invariant.

### Code review instructions
- Review source-derived constraints section in:
  - `ttmp/2026/02/12/I3-002-JS-API-DESIGN--research-and-design-js-api-around-go-i3/design-doc/01-research-js-api-design-around-go-i3.md`

### Technical details
- Core invariants captured:
  - Dual connection model (command + events)
  - Single goroutine callback dispatch into goja
  - Subscription dedupe and event receiver serialization

## Step 3: Alternative Exploration and Proposed API Draft

I evaluated five API architecture alternatives (raw-only, event-emitter-first, promise-first, policy DSL, layered hybrid), scored trade-offs, and selected a layered hybrid model as the recommended approach.

I also wrote concrete JS API example scripts to validate ergonomics across imperative, evented, batch, and daemon/reconnect scenarios.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Produce exhaustive architecture alternatives and back them with realistic script examples.

**Inferred user intent:** Get a design that is both theoretically sound and practically scriptable.

**Commit (code):** N/A

### What I did
- Wrote comprehensive research doc:
  - `ttmp/2026/02/12/I3-002-JS-API-DESIGN--research-and-design-js-api-around-go-i3/design-doc/01-research-js-api-design-around-go-i3.md`
- Added design example scripts:
  - `ttmp/2026/02/12/I3-002-JS-API-DESIGN--research-and-design-js-api-around-go-i3/scripts/01-basic-command-and-query.js`
  - `ttmp/2026/02/12/I3-002-JS-API-DESIGN--research-and-design-js-api-around-go-i3/scripts/02-events-and-safe-dispatch.js`
  - `ttmp/2026/02/12/I3-002-JS-API-DESIGN--research-and-design-js-api-around-go-i3/scripts/03-criteria-builders-and-batch.js`
  - `ttmp/2026/02/12/I3-002-JS-API-DESIGN--research-and-design-js-api-around-go-i3/scripts/04-daemon-with-reconnect.js`
  - `ttmp/2026/02/12/I3-002-JS-API-DESIGN--research-and-design-js-api-around-go-i3/scripts/README.txt`

### Why
- Needed an exhaustive design artifact with actionable paths rather than abstract recommendations.
- Example scripts test API shape quality and developer ergonomics.

### What worked
- Layered hybrid design provided best coverage for both raw power and safe ergonomics.
- Example scripts exposed clear module boundaries and expected helper surfaces.

### What didn't work
- N/A

### What I learned
- A raw-only API is easy to build but expensive for every script author; layered APIs push complexity down into one reusable module.

### What was tricky to build
- The hardest trade-off was deciding how much to abstract command strings in v1.
- Full DSL was rejected for v1 because it increases implementation complexity and hides protocol behavior too early.

### What warrants a second pair of eyes
- Review the proposed `daemon` surface to ensure lifecycle semantics are explicit enough for embedders.

### What should be done in the future
- Add a short "contract table" appendix with exact method signatures and return schemas before implementation starts.

### Code review instructions
- Start with alternatives + proposed solution sections in:
  - `ttmp/2026/02/12/I3-002-JS-API-DESIGN--research-and-design-js-api-around-go-i3/design-doc/01-research-js-api-design-around-go-i3.md`
- Then inspect script ergonomics in:
  - `ttmp/2026/02/12/I3-002-JS-API-DESIGN--research-and-design-js-api-around-go-i3/scripts/`

### Technical details
- Recommended architecture style: layered hybrid (`raw` + `safe` + `daemon`).
- Testing strategy includes pure Go tests, goja integration tests, and i3 harness end-to-end tests.

## Step 4: Validation, Metadata Cleanup, and reMarkable Upload

After drafting the research/design content, I validated ticket health, fixed doc taxonomy issues, and uploaded the research document to reMarkable.

I also corrected script documentation file naming to avoid docmgr frontmatter parsing errors inside the ticket `scripts/` directory.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Complete delivery by ensuring the ticket is clean and the research artifact is published to reMarkable.

**Inferred user intent:** Leave a high-quality and externally accessible final artifact, not just local files.

**Commit (code):** N/A

### What I did
- Ran ticket checks:
  - `docmgr doctor --ticket I3-002-JS-API-DESIGN --stale-after 30`
- Resolved vocabulary warnings by adding topics:
  - `api`, `i3`, `javascript`, `research`
- Resolved doc parsing issue by renaming:
  - `scripts/README.md` -> `scripts/README.txt`
- Uploaded research doc:
  - Dry-run: `remarquee upload md --dry-run .../design-doc/01-research-js-api-design-around-go-i3.md --remote-dir /ai/2026/02/12/I3-002-JS-API-DESIGN --non-interactive`
  - Upload: `remarquee upload md ... --remote-dir /ai/2026/02/12/I3-002-JS-API-DESIGN --non-interactive`
- Verified remote listing:
  - `remarquee cloud ls /ai/2026/02/12/I3-002-JS-API-DESIGN --long --non-interactive`

### Why
- Needed a clean docmgr state for long-term maintainability.
- Needed to complete requested publication step to reMarkable.

### What worked
- `docmgr doctor` ended in all checks passed after fixes.
- reMarkable upload succeeded with expected remote filename.

### What didn't work
- Initial list check briefly failed with:
  - `Error: entry 'I3-002-JS-API-DESIGN' doesnt exist`
- Resolution: re-list parent path and retry listing target folder; folder then resolved and showed uploaded file.

### What I learned
- In this environment, `docmgr doctor` scans markdown files in ticket script directories and expects doc-like frontmatter, so plain helper notes are safer as `.txt`.

### What was tricky to build
- The tricky part was balancing ticket-local script documentation convenience with docmgr validation assumptions.
- Converting non-doc notes to `.txt` prevented false-positive validation errors while keeping context accessible.

### What warrants a second pair of eyes
- Confirm whether docmgr should ignore markdown under ticket `scripts/` by default; current behavior may surprise future contributors.

### What should be done in the future
- Add a short local convention note: use `.txt` for non-frontmatter notes under ticket `scripts/`.

### Code review instructions
- Verify doctor:
  - `docmgr doctor --ticket I3-002-JS-API-DESIGN --stale-after 30`
- Verify upload listing:
  - `remarquee cloud ls /ai/2026/02/12/I3-002-JS-API-DESIGN --long --non-interactive`

### Technical details
- Remote uploaded document:
  - `01-research-js-api-design-around-go-i3`
