---
Title: Xvfb i3 Harness Plan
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
    - Path: scripts/i3-xvfb-harness.sh
      Note: Planned support tool implementation target
    - Path: scripts/i3_harness_smoke.go
      Note: Planned smoke validation tool
    - Path: ttmp/2026/02/12/I3-001-INITIAL-SETUP--initial-setup-for-i3-xvfb-support-tool/sources/local/i3.md
      Note: Imported source used to derive harness requirements
ExternalSources:
    - /tmp/i3.md
Summary: |
    Plan for an i3 automation harness that runs i3 in background under Xvfb and exposes verbs for command execution and screenshots.
LastUpdated: 2026-02-12T08:41:20.481423482-05:00
WhatFor: Convert imported i3 IPC guidance into an implementable local harness plan.
WhenToUse: Use when setting up automated i3 integration tests without touching the host desktop session.
---


# Xvfb i3 Harness Plan

## Executive Summary

The imported brief recommends using isolated X servers (Xvfb/Xephyr), predictable i3 socket handling, and simple command/event wrappers for automation.
This plan uses that guidance to build a local support tool that starts i3 in background on Xvfb and provides verbs for running commands, issuing i3 IPC requests via `i3-msg`, and capturing screenshots.

## Problem Statement

We need a repeatable way to test Go programs and scripts that interact with i3 without disturbing the host window manager session.
Manual setup is error-prone (socket discovery, DISPLAY coordination, cleanup), and there was no repo-local harness script to standardize runs.

## Proposed Solution

Implement `scripts/i3-xvfb-harness.sh` with explicit lifecycle and utility verbs:

- `start` / `stop` / `restart` / `status`
- `run -- <command...>` (execute arbitrary command with harness env)
- `i3-msg <args...>` (issue direct IPC queries/commands)
- `screenshot <path>` (capture root window)
- `logs` and `print-env`

Use a minimal static i3 config (`scripts/i3-test.config`) and default deterministic state at `.tmp/i3-harness`:

- PID files for Xvfb and i3
- `i3.sock` IPC socket path
- i3/Xvfb logs
- exported env file

Add `scripts/i3_harness_smoke.go` as an automated proof that the harness works end-to-end (start, query i3 version, run command, screenshot, stop).

## Design Decisions

1. Use Bash for harness orchestration.
Rationale: process control, env propagation, and portability are straightforward in shell; users can call it directly from any language.

2. Keep harness in repo-level `scripts/`.
Rationale: user requested storage in `scripts/`; this also makes it reusable beyond ticket-local docs.

3. Use `I3SOCK` and a known socket path.
Rationale: deterministic client/server coordination avoids brittle runtime socket discovery.

4. Support multiple screenshot backends (`import`, `maim`, `xwd+convert`).
Rationale: environments vary; fallback chain reduces setup friction.

## Alternatives Considered

1. Xephyr-first interactive setup.
Rejected for default flow because headless Xvfb is better for CI and scriptability.

2. Pure-Go harness implementation.
Rejected for this initial setup because shell gives faster iteration and simpler local operations tooling.

3. Relying on host i3 session.
Rejected because it is unsafe for reproducible tests and can disrupt the operator desktop.

## Implementation Plan

1. Create ticket, import source brief, and extract requirements.
2. Implement harness script with lifecycle, execution, IPC, and screenshot verbs.
3. Add minimal i3 config dedicated to isolated runs.
4. Add Go smoke program for end-to-end verification.
5. Execute smoke test and capture artifact outputs.
6. Document architecture and usage; relate files in docmgr.

## Open Questions

- Should we add an optional Xephyr visibility mode in this same harness or as a separate script?
- Should we add a JSON output mode for `status` to simplify machine parsing in other tools?

## References

- Imported brief: `ttmp/2026/02/12/I3-001-INITIAL-SETUP--initial-setup-for-i3-xvfb-support-tool/sources/local/i3.md`
