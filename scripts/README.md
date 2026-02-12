# i3 Harness Scripts

## Purpose

This folder contains support tooling for running i3 in an isolated Xvfb session and testing automation against it.

## Files

- `i3-xvfb-harness.sh`: lifecycle and utility verbs for Xvfb+i3 (`start`, `stop`, `status`, `health`, `run`, `i3-msg`, `screenshot`).
- `i3-test.config`: minimal i3 config used by the harness.
- `i3_harness_smoke.go`: Go smoke runner that verifies start/status/i3 IPC/screenshot/stop.
- `test-i3-harness.sh`: shell integration test that validates harness verbs and stale PID recovery.

## Quick Usage

```bash
scripts/i3-xvfb-harness.sh start
scripts/i3-xvfb-harness.sh health --json
scripts/i3-xvfb-harness.sh i3-msg -t get_version
scripts/i3-xvfb-harness.sh screenshot .tmp/i3-harness/root.png
scripts/i3-xvfb-harness.sh stop
```

## Validation Commands

```bash
# Go smoke test
go run ./scripts/i3_harness_smoke.go

# Shell integration test
scripts/test-i3-harness.sh
```
