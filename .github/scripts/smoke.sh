#!/usr/bin/env bash
# Post-deploy smoke test: waits until /healthz reports the expected version, then checks that the
# SPA, the daily API and the widget endpoint answer.
#   usage: smoke.sh <base-url> <expected-version>
set -euo pipefail
base="$1"
want="$2"

for i in $(seq 1 30); do
  body="$(curl -fsS --max-time 5 "$base/healthz" || true)"
  if [[ "$body" == *"\"status\":\"ok\""* && "$body" == *"\"version\":\"$want\""* ]]; then
    echo "healthz ok: $body"
    break
  fi
  if [[ "$i" == 30 ]]; then
    echo "::error::$base/healthz never reported version $want (last: ${body:-no response})"
    exit 1
  fi
  sleep 5
done

check() { # path, expected status (space-separated alternatives)
  code="$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 "$base$1")"
  if [[ " $2 " != *" $code "* ]]; then
    echo "::error::GET $1 returned $code, want one of: $2"
    exit 1
  fi
  echo "GET $1 → $code"
}
check /            200
check /practice    200         # SPA fallback
check /api/daily   "200 404"   # 404 = not launched yet
check /api/today   "200 404"
check /api/nope    404
