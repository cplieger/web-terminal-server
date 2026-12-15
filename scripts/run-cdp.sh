#!/usr/bin/env bash
# Runs the CDP live-verify suite against a headless Chromium and, per group,
# a loopback web-terminal-server on that group's session command; non-zero if
# any harness fails.
# Env: CDP_URL (an existing DevTools endpoint; needs WT_URL, and the server is
# then not managed), WT_BIN (default ./web-terminal-server-bin, which
# scripts/dev-build.sh builds), CHROMIUM, CDP_PORT (9222), WT_PORT (7681).
set -u

DIR="$(cd "$(dirname "$0")" && pwd)"
REPO="$(dirname "$DIR")"
CDP_PORT="${CDP_PORT:-9222}"
WT_PORT="${WT_PORT:-7681}"
WT_HOST="127.0.0.1"

CHROME_PID=""
SERVER_PID=""
CHROME_PROFILE=""

cleanup() {
  [ -n "$SERVER_PID" ] && kill "$SERVER_PID" 2>/dev/null
  [ -n "$CHROME_PID" ] && kill "$CHROME_PID" 2>/dev/null
  [ -n "$CHROME_PROFILE" ] && rm -rf "$CHROME_PROFILE" 2>/dev/null
  return 0
}
trap cleanup EXIT INT TERM

find_chromium() {
  if [ -n "${CHROMIUM:-}" ]; then
    printf '%s\n' "$CHROMIUM"
    return 0
  fi
  for b in chromium chromium-browser google-chrome google-chrome-stable chrome; do
    if command -v "$b" >/dev/null 2>&1; then
      command -v "$b"
      return 0
    fi
  done
  # Playwright cache: headless shell first, then full chromium.
  for p in \
    "$HOME"/.cache/ms-playwright/chromium_headless_shell-*/chrome-headless-shell-linux*/chrome-headless-shell \
    "$HOME"/.cache/ms-playwright/chromium-*/chrome-linux*/chrome; do
    for f in $p; do [ -x "$f" ] && {
      printf '%s\n' "$f"
      return 0
    }; done
  done
  return 1
}

wait_for() { # url label
  for _ in $(seq 1 50); do
    curl -fsS "$1" >/dev/null 2>&1 && return 0
    sleep 0.3
  done
  echo "timed out waiting for $2 ($1)" >&2
  return 1
}

# Chromium refuses to run as root without --no-sandbox (crbug.com/638180). Puppeteer
# calls Docker's 64 MB /dev/shm too small, advising 1 GB or --disable-dev-shm-usage:
# https://github.com/puppeteer/puppeteer/blob/v19.0.0/docs/troubleshooting.md#tips
SHM_MIN_KB=$((1024 * 1024))
HOST_FLAGS=()
host_flags() {
  local -a why=()
  local shm_kb
  HOST_FLAGS=()
  if [ "$EUID" -eq 0 ]; then
    HOST_FLAGS+=(--no-sandbox)
    why+=("--no-sandbox: running as root")
  fi
  shm_kb="$(df -Pk /dev/shm 2>/dev/null | awk 'NR == 2 { print $2 }')"
  if [ -z "$shm_kb" ]; then
    HOST_FLAGS+=(--disable-dev-shm-usage)
    why+=("--disable-dev-shm-usage: no /dev/shm")
  elif [ "$shm_kb" -lt "$SHM_MIN_KB" ]; then
    HOST_FLAGS+=(--disable-dev-shm-usage)
    why+=("--disable-dev-shm-usage: /dev/shm is $((shm_kb / 1024)) MiB, under $((SHM_MIN_KB / 1024)) MiB")
  fi
  if [ "${#why[@]}" -gt 0 ]; then
    printf 'adding Chromium flags: %s\n' "$(printf '%s; ' "${why[@]}" | sed 's/; $//')"
  fi
}

start_chromium() {
  local bin base
  local -a flag=()
  bin="$(find_chromium)" || {
    echo "no Chromium found; install one or set CHROMIUM= or CDP_URL=" >&2
    exit 3
  }
  base="$(basename "$bin")"
  # chrome-headless-shell is always headless; full chrome needs --headless=new.
  case "$base" in
    *headless*) flag=() ;;
    *) flag=(--headless=new) ;;
  esac
  CHROME_PROFILE="$(mktemp -d)"
  host_flags
  echo "launching $bin on :$CDP_PORT"
  "$bin" "${flag[@]}" "${HOST_FLAGS[@]}" --disable-gpu --no-first-run --no-default-browser-check \
    --remote-debugging-port="$CDP_PORT" --remote-allow-origins='*' \
    --user-data-dir="$CHROME_PROFILE" about:blank >/dev/null 2>&1 &
  CHROME_PID=$!
  wait_for "http://$WT_HOST:$CDP_PORT/json/version" "Chromium DevTools"
}

start_server() { # wt_cmd [persist_scrollback]
  local bin="${WT_BIN:-$REPO/web-terminal-server-bin}"
  if [ ! -x "$bin" ]; then
    echo "server binary $bin not found; building with dev-build.sh" >&2
    (cd "$REPO" && bash scripts/dev-build.sh) || {
      echo "dev-build.sh failed" >&2
      exit 4
    }
  fi
  LISTEN_ADDR="$WT_HOST:$WT_PORT" SESSION_CMD="$1" SCROLLBACK=5000 \
    PERSIST_SCROLLBACK="${2:-true}" "$bin" >/dev/null 2>&1 &
  SERVER_PID=$!
  wait_for "http://$WT_HOST:$WT_PORT/healthz" "web-terminal-server"
}

stop_server() {
  [ -n "$SERVER_PID" ] && kill "$SERVER_PID" 2>/dev/null
  wait "$SERVER_PID" 2>/dev/null
  SERVER_PID=""
}

FAILED=""
run() { # label script
  echo ""
  echo "########## $1 ##########"
  if node "$DIR/$2"; then
    echo ">>> $1: PASS"
  else
    echo ">>> $1: FAIL"
    FAILED="$FAILED $1"
  fi
}

# Group 1: harnesses run against the continuous-emitter fixture, listed once
# so a new harness can't be silently dropped from either branch.
GROUP1=(render resume input viewport resize split tab-url toast)
run_group1() { for h in "${GROUP1[@]}"; do run "$h" "cdp-$h.cjs"; done; }

# --- provision the DevTools endpoint ---
command -v node >/dev/null 2>&1 || {
  echo "node (v22+) is required to run the CDP harnesses" >&2
  exit 3
}
if [ -n "${CDP_URL:-}" ]; then
  if [ -z "${WT_URL:-}" ]; then
    echo "CDP_URL is set but WT_URL is not: with an external browser this runner cannot" >&2
    echo "manage the server (it must be reachable from that browser). Set WT_URL too, or" >&2
    echo "unset CDP_URL to run fully local." >&2
    exit 2
  fi
  echo "using external DevTools endpoint $CDP_URL and server $WT_URL (not managing either)"
  export CDP_URL WT_URL
  run_group1
  echo "NOTE: skipping the scrollback test (needs the server on emit-ed3.sh; start it and" >&2
  echo "      run: WT_URL=... node scripts/cdp-scrollback.cjs)" >&2
  echo "NOTE: skipping the persist-off test (needs PERSIST_SCROLLBACK=false; start it and" >&2
  echo "      run: WT_URL=... node scripts/cdp-persist-off.cjs)" >&2
  echo "NOTE: skipping the start-failed test (needs a SESSION_CMD that cannot start; start it and" >&2
  echo "      run: WT_URL=... node scripts/cdp-start-failed.cjs)" >&2
  echo "NOTE: skipping the link test (needs the server on emit-links.sh; start it and" >&2
  echo "      run: WT_URL=... node scripts/cdp-link.cjs)" >&2
else
  command -v curl >/dev/null 2>&1 || {
    echo "curl is required" >&2
    exit 3
  }
  start_chromium
  export CDP_URL="http://$WT_HOST:$CDP_PORT"
  export WT_URL="http://$WT_HOST:$WT_PORT/"

  # Group 1: the continuous emitter.
  start_server "sh $DIR/emit-fixture.sh"
  run_group1
  stop_server

  # Group 2: the ED3 fixture.
  start_server "sh $DIR/emit-ed3.sh"
  run "scrollback" cdp-scrollback.cjs
  stop_server

  # Group 3: persistence off.
  start_server "sh $DIR/emit-fixture.sh" false
  run "persist-off" cdp-persist-off.cjs
  stop_server

  # Group 4: a session command that cannot start.
  start_server "/nonexistent/web-terminal-server-cdp"
  run "start-failed" cdp-start-failed.cjs
  stop_server

  # Group 5: OSC 8 links the gate admits and refuses.
  start_server "sh $DIR/emit-links.sh"
  run "link" cdp-link.cjs
  stop_server
fi

echo ""
echo "==================== SUMMARY ===================="
if [ -n "$FAILED" ]; then
  echo "FAILED:$FAILED"
  exit 1
fi
echo "ALL CDP HARNESSES PASSED"
