#!/bin/bash
# exp01：第一次接触——ping 之前，先发生了 ARP
#
# 这个脚本演示：
#   1. ping 之前 alice 的 ARP 表是空的
#   2. ping 的瞬间，链路上先出现 ARP 请求/应答，然后才是 ICMP
#   3. ping 之后 ARP 表学会了 bob 的 MAC
set -euo pipefail
cd "$(dirname "$0")"
COMPOSE="docker compose"

$COMPOSE build
$COMPOSE down -v 2>/dev/null || true
$COMPOSE up -d
sleep 1

echo "===== 1. ping 之前，alice 的 ARP 表（邻居表）====="
$COMPOSE exec alice ip neigh show || true
echo "（空空如也——alice 还不知道任何 MAC 地址）"
echo

echo "===== 2. 在 alice 上抓包，同时 ping bob ====="
$COMPOSE exec -d alice sh -c "tcpdump -nn -c 10 -i eth0 'arp or icmp' > /tmp/capture.txt 2>&1" || true
sleep 1
$COMPOSE exec alice ping -c 2 -W 2 172.20.0.11
sleep 2
echo
echo "----- 抓到的包（注意先后顺序：先 ARP，后 ICMP）-----"
$COMPOSE exec alice cat /tmp/capture.txt || true
echo

echo "===== 3. ping 之后，alice 的 ARP 表 ====="
$COMPOSE exec alice ip neigh show
echo "（学会了：172.20.0.11 的 MAC 是多少）"
echo

echo "===== 4. 看看两台机器的网卡地址 ====="
echo "-- alice --"
$COMPOSE exec alice ip addr show eth0 | grep -E "ether|inet "
echo "-- bob --"
$COMPOSE exec bob ip addr show eth0 | grep -E "ether|inet "

$COMPOSE down -v
echo
echo "✓ 完成：你亲眼看到了 ARP（问 MAC）→ ICMP（ping）的完整过程"
