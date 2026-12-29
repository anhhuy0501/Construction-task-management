#!/usr/bin/env bash
set -euo pipefail
export DATABASE_URL="${TEST_DATABASE_URL:?Use a disposable test database}"
export HTTP_ADDR=127.0.0.1:18081
tmp=$(mktemp -d)
cleanup() {
  if [[ -n ${pid:-} ]]; then kill "$pid" 2>/dev/null || true; wait "$pid" || true; fi
  rm -rf "$tmp"
}
trap cleanup EXIT
build_flags=()
if [[ -n ${GOCOVERDIR:-} ]]; then
  build_flags=(-cover -covermode=set)
fi
go build "${build_flags[@]}" -o "$tmp/api" ./cmd/api
"$tmp/api" migrate
"$tmp/api" &
pid=$!
base=http://$HTTP_ADDR
curl --retry 10 --retry-connrefused --retry-delay 1 -fsS "$base/livez" | grep -Fx '{"status":"alive"}'
curl -fsS "$base/readyz" | grep -Fx '{"status":"ready"}'
test "$(curl -sS -o /dev/null -w '%{http_code}' -X POST "$base/readyz")" = 405
kill -TERM "$pid"
wait "$pid"
unset pid
