#!/usr/bin/env bash
# zsxq-mcp 启动脚本 — 幂等，已在跑就直接返回
# 用法: ./scripts/start.sh [--foreground]
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

BIN="$ROOT/bin/zsxq-mcp"
LOG="$ROOT/logs/mcp.log"
PIDFILE="$ROOT/logs/mcp.pid"
PORT=18061
ENDPOINT="http://localhost:${PORT}/mcp"

mkdir -p "$ROOT/logs" "$ROOT/data"

# 已有进程在跑？
if [[ -f "$PIDFILE" ]] && kill -0 "$(cat "$PIDFILE")" 2>/dev/null; then
  echo "[zsxq-mcp] 已在运行 (PID $(cat "$PIDFILE"))，endpoint: $ENDPOINT"
  exit 0
fi

# 端口被占？
if lsof -iTCP:$PORT -sTCP:LISTEN -P -n >/dev/null 2>&1; then
  echo "[zsxq-mcp] 端口 $PORT 被其他进程占用，放弃启动"
  lsof -iTCP:$PORT -sTCP:LISTEN -P -n
  exit 1
fi

# 二进制不在？提示重构建
if [[ ! -x "$BIN" ]]; then
  echo "[zsxq-mcp] 未找到二进制 $BIN，先构建..."
  go build -o "$BIN" .
  go build -o "$ROOT/bin/zsxq-login" ./cmd/login
fi

# cookies 不在？提示先登录
if [[ ! -f "$ROOT/data/zsxq_cookies.json" ]]; then
  echo "[zsxq-mcp] 未找到 cookies，请先跑 ./bin/zsxq-login 扫码登录"
  exit 2
fi

COOKIES_FILE="$ROOT/data/zsxq_cookies.json"

if [[ "${1:-}" == "--foreground" ]]; then
  exec "$BIN" -cookies-from-file "$COOKIES_FILE"
fi

nohup "$BIN" -cookies-from-file "$COOKIES_FILE" > "$LOG" 2>&1 &
echo $! > "$PIDFILE"
sleep 1

if kill -0 "$(cat "$PIDFILE")" 2>/dev/null; then
  echo "[zsxq-mcp] 已启动 (PID $(cat "$PIDFILE"))"
  echo "[zsxq-mcp] endpoint: $ENDPOINT"
  echo "[zsxq-mcp] log: $LOG"
else
  echo "[zsxq-mcp] 启动失败，查看 $LOG:"
  tail -20 "$LOG"
  exit 3
fi
