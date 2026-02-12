---
Title: i3 Xvfb Harness Architecture and Usage Guide
Ticket: I3-001-INITIAL-SETUP
Status: active
Topics:
    - testing
    - automation
    - go
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: scripts/README.md
      Note: Operator-facing usage and validation commands
    - Path: scripts/i3-test.config
      Note: Minimal i3 config for isolated runs
    - Path: scripts/i3-xvfb-harness.sh
      Note: Primary harness architecture and verbs
    - Path: scripts/test-i3-harness.sh
      Note: Integration test covering harness verbs and stale PID handling
    - Path: scripts/i3_harness_smoke.go
      Note: Go usage and validation example
    - Path: ttmp/2026/02/12/I3-001-INITIAL-SETUP--initial-setup-for-i3-xvfb-support-tool/sources/local/i3.md
      Note: Analysis source document
ExternalSources:
    - /tmp/i3.md
Summary: |
    Analysis, architecture, and practical usage guide for the Xvfb-backed i3 harness and Go smoke test.
LastUpdated: 2026-02-12T08:44:18.204266755-05:00
WhatFor: Explain how the harness works internally and how to use it for local and scripted i3 tests.
WhenToUse: Use when running Go/script automation against an isolated i3 session.
---


# i3 Xvfb Harness Architecture and Usage Guide

## Executive Summary

This document describes the implemented support tool in `scripts/` that starts i3 inside Xvfb, keeps it in background, and exposes verbs for lifecycle management, command execution, and screenshots.
It also covers the companion Go smoke program used to validate harness behavior end-to-end.

## Problem Statement

Testing i3 automation directly on the host desktop is disruptive and not deterministic.
We need a repeatable harness that isolates DISPLAY/socket state, captures logs/screenshots, and is easy to call from shell scripts and Go programs.

## Proposed Solution

The solution has four parts:

1. `scripts/i3-xvfb-harness.sh`
- Starts `Xvfb` and `i3` in background.
- Waits for X readiness (`xset q`) and i3 IPC readiness (`i3-msg -t get_version`).
- Exposes verbs:
  - `start`, `stop`, `restart`, `status`
  - `run -- <command...>`, `exec -- <command...>`
  - `i3-msg <args...>`
  - `screenshot <path>`
  - `logs`, `print-env`

2. `scripts/i3-test.config`
- Minimal stable i3 config for isolated headless runs.
- Avoids dependencies on host-user i3 config.

3. `scripts/i3_harness_smoke.go`
- Runs `start -> status -> i3-msg -> run -> screenshot -> stop`.
- Verifies screenshot artifact is present and non-empty.

4. `scripts/test-i3-harness.sh`
- Runs a shell-level integration test over harness verbs.
- Verifies JSON status/health output and stale PID recovery behavior.

## Design Decisions

1. Fixed default state directory (`.tmp/i3-harness`) with overridable env/flags.
Why: predictable artifact and pid locations while allowing parallel/custom runs.

2. Deterministic IPC socket (`$STATE_DIR/i3.sock` by default).
Why: prevents ambiguity when multiple i3 instances are present.

3. Screenshot backend fallback order (`import` -> `maim` -> `xwd+convert`).
Why: portability across developer machines/CI images.

4. Keep harness command-oriented instead of building an RPC server.
Why: direct CLI verbs are easier to compose in shell/Go and align with the user request for support tooling.

Architecture data flow:

`caller (bash/go)` -> `i3-xvfb-harness.sh` -> starts `Xvfb` + starts `i3` -> subsequent verbs inject `DISPLAY` + `I3SOCK` -> target command or screenshot tool executes.

## Alternatives Considered

1. Use Xephyr for primary flow.
Not chosen as default because Xephyr is better for interactive visualization, while Xvfb is better for automation.

2. Build this entirely in Go first.
Deferred because shell already provides robust process orchestration and keeps setup dependency-free for scripts.

3. Skip waiting loops and rely on sleeps.
Rejected because readiness races are common in X/i3 startup.

## Implementation Plan

Completed implementation steps:

1. Ticket and source import with `docmgr`.
2. Harness script + i3 config in `scripts/`.
3. Go smoke test for end-to-end behavior.
4. Local execution verifying i3 IPC and screenshot output.
5. Added shell integration test and script-level usage docs.

Usage quickstart:

```bash
# Start
scripts/i3-xvfb-harness.sh start

# Query i3 over IPC
scripts/i3-xvfb-harness.sh i3-msg -t get_version

# Run arbitrary command in harness env
scripts/i3-xvfb-harness.sh run -- sh -lc 'echo ok'

# Capture screenshot
scripts/i3-xvfb-harness.sh screenshot .tmp/i3-harness/root.png

# Stop
scripts/i3-xvfb-harness.sh stop
```

Go smoke test:

```bash
go run ./scripts/i3_harness_smoke.go
```

Shell integration test:

```bash
scripts/test-i3-harness.sh
```

Useful overrides:

```bash
I3_HARNESS_DISPLAY=:110 \
I3_HARNESS_STATE_DIR=.tmp/i3-harness-110 \
scripts/i3-xvfb-harness.sh start
```

## Open Questions

- Add optional Xephyr mode for visual interactive debugging in the same script?
- Add a compact machine-readable format for `logs` similar to `status --json`?

## References

- Harness script: `scripts/i3-xvfb-harness.sh`
- i3 config: `scripts/i3-test.config`
- Smoke program: `scripts/i3_harness_smoke.go`
- Integration test: `scripts/test-i3-harness.sh`
- Script usage notes: `scripts/README.md`
- Imported source brief: `ttmp/2026/02/12/I3-001-INITIAL-SETUP--initial-setup-for-i3-xvfb-support-tool/sources/local/i3.md`
