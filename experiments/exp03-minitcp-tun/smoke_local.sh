#!/bin/bash
# minitcp 本地冒烟测试：hostA -- router -- hostB，全部走本机 UDP 隧道（不用 Docker）
# 自动构建二进制到仓库的 bin/ 目录后运行。
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
BIN="$ROOT/bin"
mkdir -p "$BIN"
(cd "$ROOT" && go build -o "$BIN/minitcp-router" ./cmd/minitcp-router \
  && go build -o "$BIN/minitcp-host" ./cmd/minitcp-host)

pkill -f "bin/minitcp-router" 2>/dev/null || true
pkill -f "bin/minitcp-host" 2>/dev/null || true
sleep 0.3

R="$BIN/minitcp-router"
H="$BIN/minitcp-host"
LOGD="${TMPDIR:-/tmp}"

"$R" -listen1 127.0.0.1:15000 -peer1 127.0.0.1:15001 -ip1 192.168.1.1 -mac1 02:00:00:00:10:01 \
     -listen2 127.0.0.1:15002 -peer2 127.0.0.1:15003 -ip2 10.0.2.1 -mac2 02:00:00:00:20:01 \
     > "$LOGD/minitcp-router.log" 2>&1 &
RPID=$!
"$H" -mode echo -listen 127.0.0.1:15003 -peer 127.0.0.1:15002 \
     -ip 10.0.2.10 -gateway 10.0.2.1 -mac 02:00:00:00:0b:10 -local-port 80 \
     > "$LOGD/minitcp-hostb.log" 2>&1 &
BPID=$!
sleep 0.5
"$H" -mode send -listen 127.0.0.1:15001 -peer 127.0.0.1:15000 \
     -ip 192.168.1.10 -gateway 192.168.1.1 -mac 02:00:00:00:0a:10 \
     -local-port 12345 -remote-ip 10.0.2.10 -remote-port 80 \
     -payload "hello minitcp across the router" > "$LOGD/minitcp-hosta.log" 2>&1 &
APID=$!

# hostA 成功会自己 exit 0；最多等 30 秒
STATUS=1
for _ in $(seq 1 60); do
  if ! kill -0 $APID 2>/dev/null; then
    wait $APID && STATUS=0 || STATUS=$?
    break
  fi
  sleep 0.5
done
kill $RPID $BPID 2>/dev/null || true

echo "=== hostA ==="; cat "$LOGD/minitcp-hosta.log"
echo "=== hostB ==="; cat "$LOGD/minitcp-hostb.log"
if [ "$STATUS" = "0" ]; then
  echo "✓ 冒烟测试通过：数据经过我们自己的协议栈和路由器完好往返"
else
  echo "✗ 冒烟测试失败（hostA 日志见上；router 日志：$LOGD/minitcp-router.log）"
fi
exit $STATUS
