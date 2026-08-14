#!/bin/bash
# exp02：用 tc netem 给链路注入"100ms 延迟 + 5% 丢包"，观察真实 TCP 的反应
#
#   1. 基线：完美链路的 RTT 和传输速度
#   2. 注入损伤（加在 alice 的出口，只影响出方向，RTT ≈ +100ms）
#   3. 再看 RTT 和传输速度（吞吐暴跌）
#   4. 传输途中用 ss -ti 偷看内核 TCP 的重传计数和拥塞窗口
set -euo pipefail
cd "$(dirname "$0")"
COMPOSE="docker compose"

$COMPOSE build
$COMPOSE down -v 2>/dev/null || true
$COMPOSE up -d
sleep 1

echo "===== 1. 基线：完美链路 ====="
$COMPOSE exec alice ping -c 3 -W 2 172.21.0.11 | grep rtt
echo "-- 传输 20MB 计时 --"
$COMPOSE exec -d bob sh -c "nc -l -k -p 1234 > /dev/null"
sleep 0.5
time $COMPOSE exec alice sh -c "dd if=/dev/zero bs=1M count=20 2>/dev/null | timeout 30 nc -q 1 172.21.0.11 1234"
echo

echo "===== 2. 注入损伤：100ms 延迟 + 5% 丢包 ====="
$COMPOSE exec alice tc qdisc add dev eth0 root netem delay 100ms loss 5%
$COMPOSE exec alice tc qdisc show dev eth0
echo

echo "===== 3. 损伤后的世界 ====="
$COMPOSE exec alice ping -c 3 -W 2 172.21.0.11 | grep rtt
echo "（netem 加在 alice 的出口：每个包出方向多走 100ms，RTT ≈ 100ms）"
echo
echo "-- 传输 2MB（基线里 20MB 秒完，看看现在要多久）--"
$COMPOSE exec -d alice sh -c "dd if=/dev/zero bs=1M count=2 2>/dev/null | timeout 90 nc -q 1 172.21.0.11 1234"
sleep 3
echo "-- 传输途中，alice 上的 TCP 连接状态 --"
echo "   （retrans = 重传次数；cwnd = 拥塞窗口，被丢包打到很小；bytes_retrans = 重传字节数）"
$COMPOSE exec alice ss -ti | grep -E "ESTAB|retrans" || true
echo "-- 等传输结束 --"
wait_start=$(date +%s)
while true; do
  sleep 2
  # 到 bob:1234 的 TCP 连接消失就算传完
  if ! $COMPOSE exec alice ss -t 2>/dev/null | grep -q "172.21.0.11:1234"; then
    break
  fi
  now=$(date +%s)
  if [ $((now - wait_start)) -gt 90 ]; then
    echo "（90 秒还没传完——恶劣链路就是这么夸张）；提前结束演示"
    break
  fi
done
elapsed=$(( $(date +%s) - wait_start + 3 ))
echo "2MB 大约传了 ${elapsed}s（对比基线的 20MB 秒传）"
echo

echo "===== 收尾：清除损伤 ====="
$COMPOSE exec alice tc qdisc del dev eth0 root 2>/dev/null || true
$COMPOSE down -v
echo
echo "✓ 完成：亲眼看到 延迟+丢包 如何让 TCP 吞吐暴跌、重传飙升。"
echo "  Week 4 你将亲手实现让这个链路恢复可靠的重传机制。"
