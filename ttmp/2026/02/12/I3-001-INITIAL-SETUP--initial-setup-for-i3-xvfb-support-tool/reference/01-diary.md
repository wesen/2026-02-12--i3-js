---
Title: Diary
Ticket: I3-001-INITIAL-SETUP
Status: active
Topics:
    - testing
    - automation
    - go
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: scripts/README.md
      Note: Diary records operator usage documentation updates
    - Path: scripts/i3-test.config
      Note: Context for i3 startup behavior in diary
    - Path: scripts/i3-xvfb-harness.sh
      Note: Chronological implementation notes for harness script
    - Path: scripts/i3_harness_smoke.go
      Note: Chronological implementation notes for smoke program
    - Path: scripts/test-i3-harness.sh
      Note: Diary records integration test development and failures
    - Path: ttmp/2026/02/12/I3-001-INITIAL-SETUP--initial-setup-for-i3-xvfb-support-tool/changelog.md
      Note: Diary step references and ticket change log
    - Path: ttmp/2026/02/12/I3-001-INITIAL-SETUP--initial-setup-for-i3-xvfb-support-tool/tasks.md
      Note: Diary records task-by-task execution and completion
ExternalSources: []
Summary: |
    Step-by-step implementation diary for the i3 Xvfb harness, smoke test, and documentation workflow.
LastUpdated: 2026-02-12T08:41:20.189819914-05:00
WhatFor: Capture exact implementation actions, errors, verification commands, and follow-up notes for this ticket.
WhenToUse: Use when reviewing how the harness and docs were produced and validated.
---



# Diary

## Goal

Record a precise chronological log of how `I3-001-INITIAL-SETUP` was implemented, including failed attempts, why decisions were made, and how to verify outcomes.

## Step 1: Ticket Creation, Import, and Requirement Extraction

I started by creating the ticket workspace and importing the provided `/tmp/i3.md` brief. The imported source became the baseline for technical constraints: isolate i3 in Xvfb, use deterministic socket handling, and provide command + screenshot ergonomics.

The first step also surfaced CLI shape differences in this `docmgr` version, which I captured immediately because they affected command flow.

### Prompt Context

**User prompt (verbatim):** "Create a new docmgr ticket I3-001-INITIAL-SETUP and use docmgr import --file /tmp/i3.md --ticket I3-001-INITIAL-SETUP to import it. Then read it, and use it to create a plan to write a script to test a go program/scripts against Xvfb in the background and provide verbs to run things and take screenshots and all, as a support tool. Store in scripts/ folder.

Then write a small go program to test that it actually works. 

Keep a detailed diary as you work, and then write an analysis/architecture/usage-guide document on how the script works and upload to remarkable and commit everything."

**Assistant interpretation:** Build a complete i3/Xvfb harness workflow in this repo, validate it with a Go smoke program, document the architecture/usage, upload the guide to reMarkable, and commit all resulting work.

**Inferred user intent:** Establish a practical support tool for isolated i3 automation and leave strong operational documentation for reuse.

**Commit (code):** pending (commit performed in final step)

### What I did
- Ran `docmgr ticket create-ticket --ticket I3-001-INITIAL-SETUP --title "Initial setup for i3 Xvfb support tool" --topics testing,automation,go`.
- Attempted the exact import command requested: `docmgr import --file /tmp/i3.md --ticket I3-001-INITIAL-SETUP`.
- Corrected import command for this CLI version: `docmgr import file --file /tmp/i3.md --ticket I3-001-INITIAL-SETUP`.
- Read imported source from `ttmp/.../sources/local/i3.md`.
- Added initial docs: `01-xvfb-i3-harness-plan.md` and `01-diary.md`.

### Why
- Needed to satisfy ticket/bootstrap requirements before implementation.
- Needed explicit requirements from the imported brief to shape script verbs and runtime behavior.

### What worked
- Ticket creation succeeded and produced the expected workspace structure.
- Import succeeded via `docmgr import file`.
- Imported source contained relevant guidance for Xvfb-based automation.

### What didn't work
- Command failed: `docmgr import --file /tmp/i3.md --ticket I3-001-INITIAL-SETUP`
  - Error: `unknown flag: --file`
- Command failed: `docmgr list --ticket I3-001-INITIAL-SETUP --long-help`
  - Error: `unknown flag: --ticket`
  - Correct usage discovered via `docmgr doc list --ticket ...`

### What I learned
- This `docmgr` build requires the `file` subcommand under `import`.
- `docmgr list` and `docmgr doc list` have different flag support; document listing for a ticket is through `docmgr doc list --ticket ...`.

### What was tricky to build
- The main complexity in this step was command-shape mismatch versus user-stated syntax.
- Symptom: immediate flag errors despite correct semantic intent.
- Resolution: inspect command help for `docmgr import` and `docmgr ticket/doc` subcommands, then rerun with version-correct syntax.

### What warrants a second pair of eyes
- Whether the ticket topic set (`testing,automation,go`) is the most useful taxonomy for later discovery.

### What should be done in the future
- Add a local note or helper alias documenting the `docmgr import file` requirement for this environment.

### Code review instructions
- Start at imported source: `ttmp/2026/02/12/I3-001-INITIAL-SETUP--initial-setup-for-i3-xvfb-support-tool/sources/local/i3.md`.
- Validate ticket and doc creation:
  - `docmgr doc list --ticket I3-001-INITIAL-SETUP`

### Technical details
- Ticket path:
  - `ttmp/2026/02/12/I3-001-INITIAL-SETUP--initial-setup-for-i3-xvfb-support-tool`
- Imported source:
  - `ttmp/2026/02/12/I3-001-INITIAL-SETUP--initial-setup-for-i3-xvfb-support-tool/sources/local/i3.md`

## Step 2: Harness and Smoke Program Implementation

I implemented the support tool in `scripts/` as requested, with lifecycle verbs and utility verbs for running commands and capturing screenshots. The script also handles readiness checks and deterministic socket behavior for stable automation.

I added a minimal i3 config and a Go smoke program that exercises the harness end-to-end.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Implement the actual support tool and a Go-based test runner proving it works.

**Inferred user intent:** Receive immediately reusable tooling plus a canonical example for future automated tests.

**Commit (code):** pending (commit performed in final step)

### What I did
- Created `scripts/i3-xvfb-harness.sh`.
- Created `scripts/i3-test.config`.
- Created `scripts/i3_harness_smoke.go`.
- Made harness executable with `chmod +x scripts/i3-xvfb-harness.sh`.
- Ran syntax/format checks:
  - `bash -n scripts/i3-xvfb-harness.sh`
  - `gofmt -w scripts/i3_harness_smoke.go`

### Why
- Script is the right abstraction for process orchestration around Xvfb + i3.
- Dedicated config avoids inheriting host-user i3 behavior.
- Go smoke program verifies script behavior from a consumer language perspective.

### What worked
- Harness implemented all required operational verbs.
- Smoke program compiled and ran successfully.
- Script syntax and Go formatting checks passed.

### What didn't work
- A transient command-order race during parallel shell checks:
  - `ls -la scripts` initially failed because it ran before `mkdir -p scripts` completed.
  - Error: `ls: cannot access 'scripts': No such file or directory`
  - Rerun after directory creation succeeded.

### What I learned
- Keeping deterministic IPC socket and state paths dramatically simplifies downstream automation.
- Verb-oriented CLI shape keeps both shell and Go invocation straightforward.

### What was tricky to build
- The sharp edge was balancing a flexible CLI (flags/env overrides) with simple verb invocation.
- Symptom: argument parsing can accidentally consume command payload for `run -- ...`.
- Approach: parse common flags first, then preserve `--` payload semantics for run/exec verbs.

### What warrants a second pair of eyes
- The argument parser in `scripts/i3-xvfb-harness.sh` should be scrutinized for unusual flag ordering edge cases.
- Process cleanup behavior under abrupt termination (e.g., parent killed mid-run) may warrant additional hardening.

### What should be done in the future
- Add optional JSON output mode for `status` to ease integration with other tooling.
- Add integration test cases for parser edge cases and restart behavior.

### Code review instructions
- Start in `scripts/i3-xvfb-harness.sh`:
  - focus on `action_start`, `action_run_like`, `action_screenshot`, `kill_pid_file`.
- Review config assumptions in `scripts/i3-test.config`.
- Review orchestration usage in `scripts/i3_harness_smoke.go`.

### Technical details
- Harness default paths:
  - state: `.tmp/i3-harness`
  - socket: `.tmp/i3-harness/i3.sock`
- Smoke default paths:
  - state: `.tmp/i3-harness-smoke`
  - screenshot: `.tmp/i3-harness-smoke/artifacts/smoke-root.png`

## Step 3: Runtime Validation and Artifact Verification

After implementation, I ran the harness and smoke program to verify that startup, IPC command execution, and screenshot capture all work on this machine.

The smoke run produced a valid PNG artifact and cleanly shut down Xvfb/i3 after the test sequence.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Prove that the new support tool actually works in practice.

**Inferred user intent:** Avoid “theoretical” implementation and ensure runtime behavior is real and reproducible.

**Commit (code):** pending (commit performed in final step)

### What I did
- Ran harness help:
  - `./scripts/i3-xvfb-harness.sh --help`
- Ran smoke test:
  - `go run ./scripts/i3_harness_smoke.go`
- Verified artifact details:
  - `file .tmp/i3-harness-smoke/artifacts/smoke-root.png`
  - `stat -c '%s bytes' .tmp/i3-harness-smoke/artifacts/smoke-root.png`

### Why
- Needed concrete runtime evidence before documenting and committing.
- Screenshot file existence and non-zero size are direct observable proof that Xvfb display capture worked.

### What worked
- Harness startup and status reporting worked.
- `i3-msg -t get_version` returned i3 version payload.
- Screenshot command produced `smoke-root.png` (263 bytes, valid PNG).
- Cleanup (`stop`) completed.

### What didn't work
- Parallel check ran before smoke command completed:
  - `ls -la .tmp/i3-harness-smoke/artifacts` initially failed with `No such file or directory`.
  - Rerun after smoke completion succeeded.

### What I learned
- The environment contains all required runtime dependencies (`Xvfb`, `i3`, `i3-msg`, `import`, `go`), enabling full local validation.

### What was tricky to build
- The tricky point was readiness synchronization for X and i3.
- Symptom avoided: flaky startup if commands execute before IPC socket is ready.
- Resolution: explicit wait loops using `xset q` and `i3-msg -t get_version`.

### What warrants a second pair of eyes
- Whether the screenshot artifact size being very small (mostly empty root window) is acceptable for all use cases.

### What should be done in the future
- Optionally add a command that launches a visible client window before screenshot to generate richer visual artifacts.

### Code review instructions
- Validate with:
  - `go run ./scripts/i3_harness_smoke.go`
- Check generated outputs:
  - `.tmp/i3-harness-smoke/artifacts/smoke-root.png`

### Technical details
- Observed i3 version response:
  - `4.23 (2023-10-29)`
- Loaded config file reported by i3:
  - `scripts/i3-test.config`

## Step 4: Documentation, Relation Mapping, and reMarkable Upload

With implementation validated, I authored the plan and architecture/usage documents, linked relevant files using `docmgr doc relate`, and uploaded the architecture/usage guide to reMarkable.

This step completed the requested documentation and sharing workflow before final commit.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Produce durable documentation, connect docs to code, and publish the guide to reMarkable.

**Inferred user intent:** Ensure the work is reviewable and accessible outside the terminal session.

**Commit (code):** pending (commit performed in final step)

### What I did
- Updated plan doc:
  - `design-doc/01-xvfb-i3-harness-plan.md`
- Wrote architecture/usage guide:
  - `design-doc/02-i3-xvfb-harness-architecture-and-usage-guide.md`
- Related code/source files to plan, guide, and diary docs using `docmgr doc relate`.
- Verified `remarquee` health:
  - `remarquee status`
- Dry-run upload:
  - `remarquee upload md --dry-run ... --remote-dir /ai/2026/02/12/I3-001-INITIAL-SETUP --non-interactive`
- Uploaded guide:
  - `remarquee upload md ... --remote-dir /ai/2026/02/12/I3-001-INITIAL-SETUP --non-interactive`
- Verified remote folder contents:
  - `remarquee cloud ls /ai/2026/02/12/I3-001-INITIAL-SETUP/ --long --non-interactive`

### Why
- Needed a clear plan record, a usage-focused architecture guide, and traceable code-doc links.
- Uploading to reMarkable was explicitly requested.

### What worked
- `remarquee` upload succeeded:
  - `OK: uploaded 02-i3-xvfb-harness-architecture-and-usage-guide.pdf -> /ai/2026/02/12/I3-001-INITIAL-SETUP`
- Folder verification succeeded with trailing slash path and showed uploaded file.
- `docmgr doc relate` updated related files successfully.

### What didn't work
- Initial remote list call failed:
  - `remarquee cloud ls /ai/2026/02/12/I3-001-INITIAL-SETUP --long --non-interactive`
  - Error: `Error: no matches for 'I3-001-INITIAL-SETUP'`
- Resolution: retry with trailing slash path:
  - `/ai/2026/02/12/I3-001-INITIAL-SETUP/`

### What I learned
- `remarquee cloud ls` path handling can be strict; trailing slash mattered for successful listing in this case.

### What was tricky to build
- The tricky part was validating remote upload location reliably after success output.
- Symptom: successful upload message but failed directory listing query.
- Resolution: inspect parent path, then list target path with trailing slash.

### What warrants a second pair of eyes
- Confirm whether path normalization behavior in `remarquee cloud ls` is expected or a CLI quirk worth upstream issue reporting.

### What should be done in the future
- Add a tiny helper command/script for standardized `remarquee` post-upload verification.

### Code review instructions
- Review docs:
  - `ttmp/2026/02/12/I3-001-INITIAL-SETUP--initial-setup-for-i3-xvfb-support-tool/design-doc/01-xvfb-i3-harness-plan.md`
  - `ttmp/2026/02/12/I3-001-INITIAL-SETUP--initial-setup-for-i3-xvfb-support-tool/design-doc/02-i3-xvfb-harness-architecture-and-usage-guide.md`
  - `ttmp/2026/02/12/I3-001-INITIAL-SETUP--initial-setup-for-i3-xvfb-support-tool/reference/01-diary.md`
- Confirm reMarkable listing:
  - `remarquee cloud ls /ai/2026/02/12/I3-001-INITIAL-SETUP/ --long --non-interactive`

### Technical details
- Remote upload target:
  - `/ai/2026/02/12/I3-001-INITIAL-SETUP/`
- Uploaded artifact title:
  - `02-i3-xvfb-harness-architecture-and-usage-guide`

## Step 5: Task Breakdown for Iterative Harness Work

I resumed the ticket by converting the follow-up request into explicit tracked tasks so execution and commits could happen in small, reviewable units. This set a clear boundary for what to build next and in what order.

I also removed the placeholder task entry and replaced it with concrete implementation items tied to harness behavior and validation workflow.

### Prompt Context

**User prompt (verbatim):** "build the harness, add tasks to the ticket, then work on them one by one, committing as you, continue the diary"

**Assistant interpretation:** Define actionable ticket tasks, execute each task sequentially with separate commits, and continue diary documentation.

**Inferred user intent:** Get structured, incremental delivery with traceable progress and commit history instead of one large change set.

**Commit (code):** N/A (task planning and bookkeeping only)

### What I did
- Removed placeholder task:
  - `docmgr task remove --ticket I3-001-INITIAL-SETUP --id 1`
- Added three concrete tasks:
  - `Add JSON output mode and health-check verb to i3 harness`
  - `Add hardened cleanup with trap support and stale PID recovery`
  - `Add automated harness integration test script and docs, then validate`

### Why
- Task granularity was necessary to match the requested one-by-one commit workflow.
- Each task maps cleanly to one behavior area and one commit.

### What worked
- Task list update succeeded and became the execution checklist for subsequent steps.

### What didn't work
- N/A

### What I learned
- Explicit task scoping reduced ambiguity around what “build the harness” meant after the initial implementation already existed.

### What was tricky to build
- The subtle point was distinguishing feature expansion from already completed baseline work.
- Approach: convert ambiguity into concrete tasks and then execute strictly against the list.

### What warrants a second pair of eyes
- Whether task boundaries (three tasks) match how maintainers prefer splitting harness changes.

### What should be done in the future
- Reuse this “task-first” pattern for follow-up enhancements to avoid mixed-scope commits.

### Code review instructions
- Validate task list:
  - `docmgr task list --ticket I3-001-INITIAL-SETUP`

### Technical details
- Ticket tasks file:
  - `ttmp/2026/02/12/I3-001-INITIAL-SETUP--initial-setup-for-i3-xvfb-support-tool/tasks.md`

## Step 6: Task 1 Implementation (JSON Status + Health Verb)

I implemented machine-readable output and a dedicated health check verb in the harness so automation can reliably probe state without parsing human text output. This expanded the command surface for scripted consumers.

While validating, I found a flag coupling bug around `--state-dir` and default socket derivation, and fixed it within the same task before committing.

### Prompt Context

**User prompt (verbatim):** (same as Step 5)

**Assistant interpretation:** Improve harness operability for script-driven workflows and commit the result as one focused change.

**Inferred user intent:** Make the harness practical for programmatic tooling, not just manual command use.

**Commit (code):** `b60f92c` — "I3-001 task 1: add JSON status and health verb"

### What I did
- Added `--json` option support for machine-readable output.
- Added `health` verb to validate Xvfb + i3 + IPC readiness.
- Extended `status` output to include `xvfb_pid` and `i3_pid`.
- Fixed state/socket coupling bug:
  - when `--state-dir` changes and no explicit socket is set, `I3_SOCKET` now tracks the state directory.
- Marked Task 1 complete in ticket tasks.

### Why
- JSON output and `health` are core requirements for automation pipelines.
- Correct socket derivation is required for non-default state directories.

### What worked
- `status --json` and `health --json` worked in runtime checks.
- State dir override now yields matching socket path.

### What didn't work
- Initial validation showed wrong socket path under custom state dir because socket default was initialized before flag parsing.
- Resolution: added explicit socket-tracking logic (`SOCKET_EXPLICIT`) and recalculation when state dir changes.

### What I learned
- In shell CLIs, default values derived from mutable options need recomputation logic or explicit “user-set vs default” tracking.

### What was tricky to build
- The edge case was preserving override precedence:
  - `--socket` should always win.
  - `--state-dir` should only change socket when socket is still default-derived.
- Solved by tracking whether socket was explicitly provided.

### What warrants a second pair of eyes
- Argument parsing behavior when mixed with unusual option ordering across all verbs.

### What should be done in the future
- Add focused parser tests for combinations of `--state-dir` and `--socket`.

### Code review instructions
- Review:
  - `scripts/i3-xvfb-harness.sh`
- Validate:
  - `scripts/i3-xvfb-harness.sh start --display :111 --state-dir .tmp/i3-harness-t1`
  - `scripts/i3-xvfb-harness.sh status --display :111 --state-dir .tmp/i3-harness-t1 --json`
  - `scripts/i3-xvfb-harness.sh health --display :111 --state-dir .tmp/i3-harness-t1 --json`
  - `scripts/i3-xvfb-harness.sh stop --display :111 --state-dir .tmp/i3-harness-t1`

### Technical details
- Key additions:
  - `OUTPUT_JSON` mode
  - `action_health`
  - JSON serialization helpers
  - socket recalculation when state-dir changes

## Step 7: Task 2 Implementation (Cleanup Hardening + Stale PID Recovery)

I hardened process lifecycle behavior to reduce accidental kills and improve recovery from stale PID files. This task focused on process identity validation and safer startup/cleanup paths.

The harness now distinguishes expected managed processes from arbitrary live PIDs that may have reused old PID values.

### Prompt Context

**User prompt (verbatim):** (same as Step 5)

**Assistant interpretation:** Improve reliability and safety of process management in the harness and commit separately.

**Inferred user intent:** Prevent brittle or unsafe cleanup behavior during repeated test runs.

**Commit (code):** `75d6ee2` — "I3-001 task 2: harden harness cleanup and pid recovery"

### What I did
- Added process-name validation:
  - `process_name_for_pid`
  - `pid_running_expected`
- Added stale pid-file cleanup:
  - `cleanup_stale_pid_file`
- Hardened `kill_pid_file` so it refuses to kill unexpected processes and only removes stale pid files.
- Updated `status` to show `stale-pid` state when a pid file points to a wrong running process.
- Added startup cleanup for stale socket and partial harness state.
- Added startup-failure cleanup paths before `die`.
- Marked Task 2 complete in ticket tasks.

### Why
- PID reuse can cause dangerous behavior if code kills based only on `kill -0`.
- Startup failures should not leave stray Xvfb/i3 processes.

### What worked
- Stale pid-file detection worked and logged warning-only cleanup.
- Failure path validation (bad socket location) returned non-zero and left harness down afterward.
- Smoke test still passed after hardening.

### What didn't work
- First startup-failure hardening attempt left Xvfb running after i3 failure.
- Resolution: restored explicit `action_stop` calls on readiness failures (`wait_for_x`/`wait_for_i3_ready`) to guarantee cleanup.

### What I learned
- `ERR` trap behavior is not sufficient alone when explicit error exits (`die`) are involved; explicit failure cleanup remains necessary.

### What was tricky to build
- The hard part was balancing safety (never kill foreign processes) with convenience (auto-recover from stale pid files).
- Approach: separate “remove stale pid file” from “kill process” and require expected process identity for kill operations.

### What warrants a second pair of eyes
- Cross-platform assumptions around `/proc/<pid>/comm` fallback behavior.

### What should be done in the future
- Add CI coverage for intentional startup failures to prevent regressions in cleanup logic.

### Code review instructions
- Review:
  - `scripts/i3-xvfb-harness.sh`
- Validate:
  - `go run ./scripts/i3_harness_smoke.go`
  - simulate stale pid file and run `status --json` to confirm `stale-pid`.

### Technical details
- Process identity now uses command-name checks (`Xvfb` and `i3`) before kill actions.
- Status JSON now distinguishes `up`, `down`, and `stale-pid`.

## Step 8: Task 3 Implementation (Integration Test + Script Docs)

I added a shell integration test to validate harness verbs and stale PID recovery in one command, then updated script-level and architecture docs to include this workflow.

An initial test design flaw surfaced (second i3 instance on same display), and I fixed it by assigning a dedicated stale-test display before final validation and commit.

### Prompt Context

**User prompt (verbatim):** (same as Step 5)

**Assistant interpretation:** Add practical automated validation and usage documentation, then commit task completion.

**Inferred user intent:** Have an executable, repeatable verification entrypoint and clear operator docs.

**Commit (code):** `7335c8b` — "I3-001 task 3: add harness integration test and usage docs"

### What I did
- Added integration test script:
  - `scripts/test-i3-harness.sh`
- Added script usage doc:
  - `scripts/README.md`
- Updated architecture/usage guide with integration-test workflow:
  - `design-doc/02-i3-xvfb-harness-architecture-and-usage-guide.md`
- Marked Task 3 complete in ticket tasks.
- Ran validations:
  - `scripts/test-i3-harness.sh`
  - `go run ./scripts/i3_harness_smoke.go`

### Why
- A shell integration test gives a fast regression signal independent of Go code.
- Script-level README lowers onboarding cost for operators.

### What worked
- Final integration test run passed.
- Smoke test remained green.
- All ticket tasks are now checked complete.

### What didn't work
- First integration test attempt failed during stale PID recovery flow:
  - i3 error: `Another window manager is already running (WM_Sn is owned)`
- Cause: stale-state validation reused the same display as the primary harness instance.
- Resolution: introduced `STALE_DISPLAY_ID` (default `:120`) and used it for stale-state startup/health/stop checks.

### What I learned
- Display isolation is as important as state-directory isolation when starting multiple i3 instances in one test run.

### What was tricky to build
- The tricky part was writing one test that validates both normal operation and stale recovery without cross-interference.
- Splitting displays per phase made the scenario deterministic.

### What warrants a second pair of eyes
- Whether the integration test should additionally assert exact JSON schema shape (keys/types) to lock compatibility.

### What should be done in the future
- Optionally add the integration test script to CI once CI plumbing is introduced in this repo.

### Code review instructions
- Review:
  - `scripts/test-i3-harness.sh`
  - `scripts/README.md`
  - `ttmp/2026/02/12/I3-001-INITIAL-SETUP--initial-setup-for-i3-xvfb-support-tool/design-doc/02-i3-xvfb-harness-architecture-and-usage-guide.md`
- Validate:
  - `scripts/test-i3-harness.sh`
  - `go run ./scripts/i3_harness_smoke.go`

### Technical details
- New test env knobs:
  - `I3_HARNESS_TEST_DISPLAY`
  - `I3_HARNESS_TEST_STALE_DISPLAY`
  - `I3_HARNESS_TEST_STATE_DIR`
  - `I3_HARNESS_TEST_STALE_STATE_DIR`
