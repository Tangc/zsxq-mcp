#!/usr/bin/env bash
# zsxq-mcp 停止脚本
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
PIDFILE="$ROOT/logs/mcp.pid"

if [[ -f "$PIDFILE" ]]; then
  PID=$(cat "$PIDFILE")
  if kill -0 "$PID" 2>/dev/null; then
    kill "$PID"
    sleep 1
    if kill -0 "$PID" 2>/dev/null; then
      echo "[zsxq-mcp] 优雅停止失败，强制杀"
      kill -9 "$PID"
    fi
    echo "[zsxq-mcp] 已停止 (PID $PID)"
  else
    echo "[zsxq-mcp] PID $PID 不在运行"
  fi
  rm -f "$PIDFILE"
else
  # 兜底：按名字找
  PIDS=$(pgrep -f "zsxq-mcp/bin/zsxq-mcp" 2>/dev/null || true)
  if [[ -n "$PIDS" ]]; then
    echo "[zsxq-mcp] 未找到 pidfile，按名字杀: $PIDS"
    echo "$PIDS" | xargs kill
  else
    echo "[zsxq-mcp] 没有在运行的进程"
  fi
fi
