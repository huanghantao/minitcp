#!/bin/bash
# Week 8 实验一键脚本：hostA --(我们的路由器)-- hostB 回声测试
#
#   ./run.sh           完美链路：直接跑通
#   ./run.sh --lossy   恶劣链路：先在路由器上注入 10% 丢包 + 100ms 延迟，再跑
#
set -euo pipefail
cd "$(dirname "$0")"

COMPOSE="docker compose"
MODE="${1:-}"

echo "==> 构建镜像"
$COMPOSE build

echo "==> 清理旧容器"
$COMPOSE down -v 2>/dev/null || true

echo "==> 启动 router + hostB"
$COMPOSE up -d router hostb

if [ "$MODE" = "--lossy" ]; then
  echo "==> 在路由器上注入网络损伤：10% 丢包 + 100ms 延迟（双向网卡都注）"
  $COMPOSE exec router tc qdisc add dev eth0 root netem loss 10% delay 100ms
  $COMPOSE exec router tc qdisc add dev eth1 root netem loss 10% delay 100ms
fi

echo "==> 启动 hostA 发送数据"
$COMPOSE up -d hosta

echo "==> 等待 hostA 完成（最多 150 秒）"
for i in $(seq 1 150); do
  state=$($COMPOSE ps hosta --format '{{.State}}' 2>/dev/null || echo unknown)
  if [ "$state" = "exited" ]; then
    break
  fi
  sleep 1
done

echo
echo "===== hostA 日志 ====="
$COMPOSE logs hosta
echo "===== hostB 日志 ====="
$COMPOSE logs hostb

if $COMPOSE logs hosta | grep -q "SUCCESS"; then
  echo
  echo "✓ 实验成功：数据通过我们自己的 TCP/IP 协议栈、经过我们自己的路由器，完好地打了个来回"
  if [ "$MODE" = "--lossy" ]; then
    echo "  （而且是在 10% 丢包 + 100ms 延迟的恶劣链路上——重传机制立功了）"
    echo "  回头看 hostA 日志里重复的 seq，那就是超时重传。"
  fi
  $COMPOSE down -v
  exit 0
else
  echo
  echo "✗ 实验失败：hostA 没有报告 SUCCESS"
  $COMPOSE logs router
  $COMPOSE down -v
  exit 1
fi
