#!/usr/bin/env bash
# zsxq-mcp 状态检查
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
PIDFILE="$ROOT/logs/mcp.pid"
PORT=18061
ENDPOINT="http://localhost:${PORT}/mcp"

echo "=== zsxq-mcp 状态 ==="
if [[ -f "$PIDFILE" ]] && kill -0 "$(cat "$PIDFILE")" 2>/dev/null; then
  echo "进程: 运行中 (PID $(cat "$PIDFILE"))"
else
  echo "进程: 未运行"
fi

if lsof -iTCP:$PORT -sTCP:LISTEN -P -n >/dev/null 2>&1; then
  echo "端口 $PORT: 监听中"
else
  echo "端口 $PORT: 无人监听"
fi

echo "endpoint: $ENDPOINT"
echo "cookies: $([[ -f "$ROOT/data/zsxq_cookies.json" ]] && echo "已保存" || echo "未登录")"

# 探活
if curl -s --max-time 3 -X POST "$ENDPOINT" \
  -H "Content-Type: application/json" \
  -H "Accept: application/json, text/event-stream" \
  --data '{"jsonrpc":"2.0","id":0,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"status","version":"1"}}}' \
  -o /dev/null -w "%{http_code}" | grep -q 200; then
  echo "健康检查: ✅ MCP initialize 200"
else
  echo "健康检查: ❌ MCP 无响应"
fi
