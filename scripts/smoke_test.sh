#!/usr/bin/env bash
set -euo pipefail

# 冒烟测试：真实启动服务，请求健康检查，确认 200 成功响应，并用 trap 清理进程与临时数据。

PORT=8080
BASE="http://127.0.0.1:${PORT}"
PID=""
LOG_FILE="$(mktemp -d)/server.log"

cleanup() {
  if [[ -n "$PID" ]] && kill -0 "$PID" 2>/dev/null; then
    kill "$PID" 2>/dev/null || true
    wait "$PID" 2>/dev/null || true
  fi
  rm -rf "$(dirname "$LOG_FILE")"
}
trap cleanup EXIT

: "${DATABASE_URL:?DATABASE_URL must be set to run smoke test}"

go build -o /tmp/lostfound-server ./cmd/server
/tmp/lostfound-server >"$LOG_FILE" 2>&1 &
PID=$!

# 等待服务就绪
for i in $(seq 1 30); do
  if curl -fsS "${BASE}/healthz" >/dev/null 2>&1; then
    break
  fi
  if ! kill -0 "$PID" 2>/dev/null; then
    echo "server exited early; log follows:" >&2
    cat "$LOG_FILE" >&2
    exit 1
  fi
  sleep 1
done

RESP="$(curl -fsS "${BASE}/healthz")"
echo "healthz response: ${RESP}"

if [[ "$RESP" != *'"status":"ok"'* ]]; then
  echo "unexpected healthz response" >&2
  exit 1
fi

echo "smoke test passed"
