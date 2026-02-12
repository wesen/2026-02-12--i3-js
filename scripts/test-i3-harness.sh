#!/usr/bin/env bash
set -euo pipefail

HARNESS="${1:-scripts/i3-xvfb-harness.sh}"
DISPLAY_ID="${I3_HARNESS_TEST_DISPLAY:-:119}"
STALE_DISPLAY_ID="${I3_HARNESS_TEST_STALE_DISPLAY:-:120}"
STATE_DIR="${I3_HARNESS_TEST_STATE_DIR:-.tmp/i3-harness-itest}"
STALE_STATE_DIR="${I3_HARNESS_TEST_STALE_STATE_DIR:-.tmp/i3-harness-itest-stale}"
ARTIFACT_DIR="${STATE_DIR}/artifacts"

die() {
  echo "error: $*" >&2
  exit 1
}

require_file() {
  [[ -f "$1" ]] || die "missing file: $1"
}

cleanup() {
  "${HARNESS}" stop --display "${DISPLAY_ID}" --state-dir "${STATE_DIR}" >/dev/null 2>&1 || true
  "${HARNESS}" stop --display "${STALE_DISPLAY_ID}" --state-dir "${STALE_STATE_DIR}" >/dev/null 2>&1 || true
}

trap cleanup EXIT

[[ -x "${HARNESS}" ]] || die "harness script is not executable: ${HARNESS}"

mkdir -p "${ARTIFACT_DIR}" "${STALE_STATE_DIR}"

echo "[1/6] start harness"
"${HARNESS}" start --display "${DISPLAY_ID}" --state-dir "${STATE_DIR}" >/tmp/i3-harness-itest-start.out

echo "[2/6] verify status + health JSON"
"${HARNESS}" status --display "${DISPLAY_ID}" --state-dir "${STATE_DIR}" --json >"${ARTIFACT_DIR}/status.json"
"${HARNESS}" health --display "${DISPLAY_ID}" --state-dir "${STATE_DIR}" --json >"${ARTIFACT_DIR}/health.json"
grep -q '"xvfb":"up"' "${ARTIFACT_DIR}/status.json" || die "xvfb not reported as up"
grep -q '"i3":"up"' "${ARTIFACT_DIR}/status.json" || die "i3 not reported as up"
grep -q '"ok":true' "${ARTIFACT_DIR}/health.json" || die "health check did not return ok=true"

echo "[3/6] run command in harness env"
"${HARNESS}" run --display "${DISPLAY_ID}" --state-dir "${STATE_DIR}" -- sh -lc \
  "printf 'integration-ok\n' > '${ARTIFACT_DIR}/run.txt'"
require_file "${ARTIFACT_DIR}/run.txt"
grep -q '^integration-ok$' "${ARTIFACT_DIR}/run.txt" || die "run output mismatch"

echo "[4/6] run i3 IPC query + screenshot"
"${HARNESS}" i3-msg --display "${DISPLAY_ID}" --state-dir "${STATE_DIR}" -t get_version >"${ARTIFACT_DIR}/version.json"
"${HARNESS}" screenshot --display "${DISPLAY_ID}" --state-dir "${STATE_DIR}" "${ARTIFACT_DIR}/root.png" >/tmp/i3-harness-itest-screenshot.out
require_file "${ARTIFACT_DIR}/version.json"
require_file "${ARTIFACT_DIR}/root.png"
[[ -s "${ARTIFACT_DIR}/root.png" ]] || die "screenshot is empty"

echo "[5/6] verify stale PID recovery"
mkdir -p "${STALE_STATE_DIR}"
printf '%s' $$ >"${STALE_STATE_DIR}/xvfb.pid"
"${HARNESS}" status --display "${STALE_DISPLAY_ID}" --state-dir "${STALE_STATE_DIR}" --json >"${ARTIFACT_DIR}/stale-status.json"
grep -q '"xvfb":"stale-pid"' "${ARTIFACT_DIR}/stale-status.json" || die "stale pid state not detected"
"${HARNESS}" start --display "${STALE_DISPLAY_ID}" --state-dir "${STALE_STATE_DIR}" >/tmp/i3-harness-itest-stale-start.out
"${HARNESS}" health --display "${STALE_DISPLAY_ID}" --state-dir "${STALE_STATE_DIR}" --json >"${ARTIFACT_DIR}/stale-health.json"
grep -q '"ok":true' "${ARTIFACT_DIR}/stale-health.json" || die "stale recovery start failed"
"${HARNESS}" stop --display "${STALE_DISPLAY_ID}" --state-dir "${STALE_STATE_DIR}" >/tmp/i3-harness-itest-stale-stop.out

echo "[6/6] stop harness"
"${HARNESS}" stop --display "${DISPLAY_ID}" --state-dir "${STATE_DIR}" >/tmp/i3-harness-itest-stop.out

echo "integration test passed"
