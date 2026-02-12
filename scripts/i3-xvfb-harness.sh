#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd -- "${SCRIPT_DIR}/.." && pwd)"

STATE_DIR="${I3_HARNESS_STATE_DIR:-${ROOT_DIR}/.tmp/i3-harness}"
DISPLAY_ID="${I3_HARNESS_DISPLAY:-:99}"
SCREEN_GEOMETRY="${I3_HARNESS_SCREEN:-1280x800x24}"
I3_CONFIG="${I3_HARNESS_CONFIG:-${SCRIPT_DIR}/i3-test.config}"
I3_SOCKET="${I3_HARNESS_SOCKET:-${STATE_DIR}/i3.sock}"
SOCKET_EXPLICIT=0
if [[ -n "${I3_HARNESS_SOCKET+x}" ]]; then
  SOCKET_EXPLICIT=1
fi

XVFB_PID_FILE=""
I3_PID_FILE=""
XVFB_LOG_FILE=""
I3_LOG_FILE=""
ENV_FILE=""
OUTPUT_JSON=0

usage() {
  cat <<'USAGE'
Usage:
  scripts/i3-xvfb-harness.sh <verb> [options] [-- command...]

Verbs:
  start               Start Xvfb and i3 in background.
  stop                Stop i3 and Xvfb.
  restart             Restart the harness.
  status              Show process and environment status.
  run -- <command>    Run an arbitrary command inside the harness environment.
  exec -- <command>   Alias for run.
  i3-msg <args...>    Run i3-msg against the harness socket.
  screenshot <path>   Capture a screenshot of the root window.
  logs                Print log file paths and recent log tails.
  print-env           Print export lines for DISPLAY/I3SOCK.
  health              Check that Xvfb and i3 are running and i3 IPC responds.

Options:
  --state-dir <path>  Override state directory.
  --display <display> Override display (default :99).
  --screen <geom>     Override screen geometry (default 1280x800x24).
  --config <path>     Override i3 config path.
  --socket <path>     Override i3 IPC socket path.
  --json              Emit JSON for machine-readable verbs (status, health).
USAGE
}

die() {
  echo "error: $*" >&2
  exit 1
}

require_cmd() {
  local cmd="$1"
  command -v "${cmd}" >/dev/null 2>&1 || die "required command not found: ${cmd}"
}

init_paths() {
  XVFB_PID_FILE="${STATE_DIR}/xvfb.pid"
  I3_PID_FILE="${STATE_DIR}/i3.pid"
  XVFB_LOG_FILE="${STATE_DIR}/xvfb.log"
  I3_LOG_FILE="${STATE_DIR}/i3.log"
  ENV_FILE="${STATE_DIR}/env.sh"
}

parse_common_flags() {
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --state-dir)
        [[ $# -ge 2 ]] || die "--state-dir requires a value"
        STATE_DIR="$2"
        if [[ "${SOCKET_EXPLICIT}" -eq 0 ]]; then
          I3_SOCKET="${STATE_DIR}/i3.sock"
        fi
        shift 2
        ;;
      --display)
        [[ $# -ge 2 ]] || die "--display requires a value"
        DISPLAY_ID="$2"
        shift 2
        ;;
      --screen)
        [[ $# -ge 2 ]] || die "--screen requires a value"
        SCREEN_GEOMETRY="$2"
        shift 2
        ;;
      --config)
        [[ $# -ge 2 ]] || die "--config requires a value"
        I3_CONFIG="$2"
        shift 2
        ;;
      --socket)
        [[ $# -ge 2 ]] || die "--socket requires a value"
        I3_SOCKET="$2"
        SOCKET_EXPLICIT=1
        shift 2
        ;;
      --json)
        OUTPUT_JSON=1
        shift
        ;;
      --help|-h)
        usage
        exit 0
        ;;
      *)
        break
        ;;
    esac
  done

  init_paths
}

json_escape() {
  local s="$1"
  s="${s//\\/\\\\}"
  s="${s//\"/\\\"}"
  s="${s//$'\n'/\\n}"
  s="${s//$'\r'/\\r}"
  s="${s//$'\t'/\\t}"
  printf '%s' "${s}"
}

pid_from_file() {
  local pid_file="$1"
  [[ -f "${pid_file}" ]] || return 1
  tr -d '[:space:]' <"${pid_file}"
}

pid_running() {
  local pid_file="$1"
  local pid
  pid="$(pid_from_file "${pid_file}")" || return 1
  [[ -n "${pid}" ]] || return 1
  kill -0 "${pid}" 2>/dev/null
}

process_name_for_pid() {
  local pid="$1"
  if [[ -r "/proc/${pid}/comm" ]]; then
    tr -d '\n' <"/proc/${pid}/comm"
    return 0
  fi
  ps -p "${pid}" -o comm= 2>/dev/null | tr -d '[:space:]'
}

pid_running_expected() {
  local pid_file="$1"
  local expected="$2"
  local pid
  local comm

  pid="$(pid_from_file "${pid_file}")" || return 1
  [[ -n "${pid}" ]] || return 1
  kill -0 "${pid}" 2>/dev/null || return 1
  comm="$(process_name_for_pid "${pid}")" || return 1
  [[ "${comm}" == "${expected}" ]]
}

cleanup_stale_pid_file() {
  local pid_file="$1"
  local expected="$2"

  [[ -f "${pid_file}" ]] || return 0

  if ! pid_running "${pid_file}"; then
    rm -f "${pid_file}"
    return 0
  fi

  if ! pid_running_expected "${pid_file}" "${expected}"; then
    local pid
    local comm
    pid="$(pid_from_file "${pid_file}" || true)"
    comm="$(process_name_for_pid "${pid}" || true)"
    echo "warning: stale pid file ${pid_file} points to ${comm:-unknown} (${pid:-?}); removing pid file only" >&2
    rm -f "${pid_file}"
  fi
}

wait_for_x() {
  local attempts=100
  local i
  for ((i = 0; i < attempts; i++)); do
    if DISPLAY="${DISPLAY_ID}" xset q >/dev/null 2>&1; then
      return 0
    fi
    sleep 0.1
  done
  return 1
}

wait_for_i3_ready() {
  local attempts=120
  local i
  for ((i = 0; i < attempts; i++)); do
    if [[ -S "${I3_SOCKET}" ]] && DISPLAY="${DISPLAY_ID}" i3-msg -s "${I3_SOCKET}" -t get_version >/dev/null 2>&1; then
      return 0
    fi
    sleep 0.1
  done
  return 1
}

write_env_file() {
  cat >"${ENV_FILE}" <<EOF
export DISPLAY='${DISPLAY_ID}'
export I3SOCK='${I3_SOCKET}'
export I3_HARNESS_STATE_DIR='${STATE_DIR}'
export I3_HARNESS_DISPLAY='${DISPLAY_ID}'
export I3_HARNESS_SCREEN='${SCREEN_GEOMETRY}'
export I3_HARNESS_CONFIG='${I3_CONFIG}'
export I3_HARNESS_SOCKET='${I3_SOCKET}'
EOF
}

kill_pid_file() {
  local pid_file="$1"
  local label="$2"
  local expected="$3"

  if ! pid_running "${pid_file}"; then
    rm -f "${pid_file}"
    return 0
  fi

  if ! pid_running_expected "${pid_file}" "${expected}"; then
    local pid
    local comm
    pid="$(pid_from_file "${pid_file}" || true)"
    comm="$(process_name_for_pid "${pid}" || true)"
    echo "warning: refusing to kill ${label}; pid file points to ${comm:-unknown} (${pid:-?})" >&2
    rm -f "${pid_file}"
    return 0
  fi

  local pid
  pid="$(pid_from_file "${pid_file}")"
  kill "${pid}" 2>/dev/null || true
  local i
  for ((i = 0; i < 30; i++)); do
    if ! kill -0 "${pid}" 2>/dev/null; then
      rm -f "${pid_file}"
      return 0
    fi
    sleep 0.1
  done

  echo "forcing ${label} (${pid}) to exit" >&2
  kill -9 "${pid}" 2>/dev/null || true
  rm -f "${pid_file}"
}

assert_running() {
  pid_running_expected "${XVFB_PID_FILE}" "Xvfb" || die "Xvfb is not running. Start with: $0 start"
  pid_running_expected "${I3_PID_FILE}" "i3" || die "i3 is not running. Start with: $0 start"
}

action_start() {
  local start_failed=1
  cleanup_on_start_failure() {
    if [[ "${start_failed}" -eq 1 ]]; then
      action_stop >/dev/null 2>&1 || true
    fi
  }

  trap cleanup_on_start_failure ERR

  require_cmd Xvfb
  require_cmd i3
  require_cmd i3-msg
  require_cmd xset

  [[ -f "${I3_CONFIG}" ]] || die "i3 config not found: ${I3_CONFIG}"

  mkdir -p "${STATE_DIR}"

  cleanup_stale_pid_file "${XVFB_PID_FILE}" "Xvfb"
  cleanup_stale_pid_file "${I3_PID_FILE}" "i3"

  if pid_running_expected "${XVFB_PID_FILE}" "Xvfb" && pid_running_expected "${I3_PID_FILE}" "i3"; then
    echo "harness already running (state: ${STATE_DIR})"
    action_status
    trap - ERR
    start_failed=0
    return 0
  fi

  if pid_running_expected "${XVFB_PID_FILE}" "Xvfb" || pid_running_expected "${I3_PID_FILE}" "i3"; then
    echo "partial harness state detected; performing cleanup before start" >&2
    action_stop
  fi

  if [[ -S "${I3_SOCKET}" ]]; then
    echo "stale socket found; removing ${I3_SOCKET}" >&2
    rm -f "${I3_SOCKET}"
  fi

  rm -f "${ENV_FILE}"

  Xvfb "${DISPLAY_ID}" -screen 0 "${SCREEN_GEOMETRY}" -nolisten tcp >"${XVFB_LOG_FILE}" 2>&1 &
  echo "$!" >"${XVFB_PID_FILE}"

  if ! wait_for_x; then
    tail -n 40 "${XVFB_LOG_FILE}" >&2 || true
    action_stop
    die "Xvfb failed to become ready on ${DISPLAY_ID}"
  fi

  DISPLAY="${DISPLAY_ID}" I3SOCK="${I3_SOCKET}" i3 -c "${I3_CONFIG}" -V -d all >"${I3_LOG_FILE}" 2>&1 &
  echo "$!" >"${I3_PID_FILE}"

  if ! wait_for_i3_ready; then
    tail -n 40 "${I3_LOG_FILE}" >&2 || true
    action_stop
    die "i3 failed to become ready (socket: ${I3_SOCKET})"
  fi

  write_env_file

  echo "started"
  action_status

  start_failed=0
  trap - ERR
}

action_stop() {
  kill_pid_file "${I3_PID_FILE}" "i3" "i3"
  kill_pid_file "${XVFB_PID_FILE}" "Xvfb" "Xvfb"
  rm -f "${I3_SOCKET}" "${ENV_FILE}"
  echo "stopped"
}

action_restart() {
  action_stop || true
  action_start
}

action_status() {
  local xvfb_state="down"
  local i3_state="down"
  local xvfb_pid=""
  local i3_pid=""
  if pid_running_expected "${XVFB_PID_FILE}" "Xvfb"; then
    xvfb_state="up"
  elif pid_running "${XVFB_PID_FILE}"; then
    xvfb_state="stale-pid"
  fi
  if pid_running_expected "${I3_PID_FILE}" "i3"; then
    i3_state="up"
  elif pid_running "${I3_PID_FILE}"; then
    i3_state="stale-pid"
  fi
  xvfb_pid="$(pid_from_file "${XVFB_PID_FILE}" || true)"
  i3_pid="$(pid_from_file "${I3_PID_FILE}" || true)"

  if [[ "${OUTPUT_JSON}" -eq 1 ]]; then
    printf '{'
    printf '"state_dir":"%s",' "$(json_escape "${STATE_DIR}")"
    printf '"display":"%s",' "$(json_escape "${DISPLAY_ID}")"
    printf '"i3_socket":"%s",' "$(json_escape "${I3_SOCKET}")"
    printf '"xvfb":"%s",' "$(json_escape "${xvfb_state}")"
    printf '"i3":"%s",' "$(json_escape "${i3_state}")"
    printf '"xvfb_pid":"%s",' "$(json_escape "${xvfb_pid}")"
    printf '"i3_pid":"%s",' "$(json_escape "${i3_pid}")"
    printf '"xvfb_log":"%s",' "$(json_escape "${XVFB_LOG_FILE}")"
    printf '"i3_log":"%s"' "$(json_escape "${I3_LOG_FILE}")"
    printf '}\n'
    return 0
  fi

  echo "state_dir=${STATE_DIR}"
  echo "display=${DISPLAY_ID}"
  echo "i3_socket=${I3_SOCKET}"
  echo "xvfb=${xvfb_state}"
  echo "i3=${i3_state}"
  echo "xvfb_pid=${xvfb_pid}"
  echo "i3_pid=${i3_pid}"
  echo "xvfb_log=${XVFB_LOG_FILE}"
  echo "i3_log=${I3_LOG_FILE}"
}

action_health() {
  local ok=true
  local reason="ok"

  if ! pid_running_expected "${XVFB_PID_FILE}" "Xvfb"; then
    ok=false
    reason="xvfb-not-running"
  elif ! pid_running_expected "${I3_PID_FILE}" "i3"; then
    ok=false
    reason="i3-not-running"
  elif ! DISPLAY="${DISPLAY_ID}" i3-msg -s "${I3_SOCKET}" -t get_version >/dev/null 2>&1; then
    ok=false
    reason="i3-ipc-not-ready"
  fi

  if [[ "${OUTPUT_JSON}" -eq 1 ]]; then
    printf '{"ok":%s,"reason":"%s","display":"%s","socket":"%s"}\n' \
      "${ok}" \
      "$(json_escape "${reason}")" \
      "$(json_escape "${DISPLAY_ID}")" \
      "$(json_escape "${I3_SOCKET}")"
  else
    echo "ok=${ok}"
    echo "reason=${reason}"
    echo "display=${DISPLAY_ID}"
    echo "socket=${I3_SOCKET}"
  fi

  [[ "${ok}" == "true" ]]
}

action_run_like() {
  assert_running
  [[ $# -gt 0 ]] || die "run/exec requires a command. Use: run -- <command...>"
  if [[ "$1" == "--" ]]; then
    shift
  fi
  [[ $# -gt 0 ]] || die "run/exec requires a command after --"

  DISPLAY="${DISPLAY_ID}" I3SOCK="${I3_SOCKET}" "$@"
}

action_i3_msg() {
  assert_running
  [[ $# -gt 0 ]] || die "i3-msg requires arguments (example: i3-msg -t get_tree)"
  DISPLAY="${DISPLAY_ID}" i3-msg -s "${I3_SOCKET}" "$@"
}

action_screenshot() {
  assert_running
  [[ $# -ge 1 ]] || die "screenshot requires an output file path"

  local output_file="$1"
  mkdir -p "$(dirname -- "${output_file}")"

  if command -v import >/dev/null 2>&1; then
    DISPLAY="${DISPLAY_ID}" import -window root "${output_file}"
    echo "screenshot_saved=${output_file}"
    return 0
  fi

  if command -v maim >/dev/null 2>&1; then
    DISPLAY="${DISPLAY_ID}" maim "${output_file}"
    echo "screenshot_saved=${output_file}"
    return 0
  fi

  if command -v xwd >/dev/null 2>&1 && command -v convert >/dev/null 2>&1; then
    DISPLAY="${DISPLAY_ID}" xwd -root -silent | convert xwd:- "${output_file}"
    echo "screenshot_saved=${output_file}"
    return 0
  fi

  die "no screenshot tool available (need one of: import, maim, xwd+convert)"
}

action_logs() {
  echo "xvfb_log=${XVFB_LOG_FILE}"
  echo "i3_log=${I3_LOG_FILE}"
  echo "--- xvfb tail ---"
  tail -n 20 "${XVFB_LOG_FILE}" 2>/dev/null || true
  echo "--- i3 tail ---"
  tail -n 20 "${I3_LOG_FILE}" 2>/dev/null || true
}

action_print_env() {
  cat <<EOF
export DISPLAY='${DISPLAY_ID}'
export I3SOCK='${I3_SOCKET}'
EOF
}

main() {
  local verb="${1:-help}"
  if [[ $# -gt 0 ]]; then
    shift
  fi

  parse_common_flags "$@"
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --state-dir|--display|--screen|--config|--socket)
        shift 2
        ;;
      --json)
        shift
        ;;
      --help|-h)
        usage
        exit 0
        ;;
      *)
        break
        ;;
    esac
  done

  case "${verb}" in
    start) action_start "$@" ;;
    stop) action_stop "$@" ;;
    restart) action_restart "$@" ;;
    status) action_status "$@" ;;
    run) action_run_like "$@" ;;
    exec) action_run_like "$@" ;;
    i3-msg) action_i3_msg "$@" ;;
    screenshot) action_screenshot "$@" ;;
    logs) action_logs "$@" ;;
    print-env) action_print_env "$@" ;;
    health) action_health "$@" ;;
    help|--help|-h) usage ;;
    *) die "unknown verb: ${verb}. Use --help for usage." ;;
  esac
}

main "$@"
