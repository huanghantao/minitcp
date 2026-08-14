"""W5D2 图：ARP 时序图——广播问、单播答、顺便学习。

三条生命线：alice(172.20.0.10) / 网段上的其他人 / bob(172.20.0.11)。
  1. alice 想发 IP 数据报给 bob，ARP 缓存没有映射 → 数据报排队，广播 ARP 请求；
  2. 请求是广播：网段上所有人都收到，都顺便学习 alice 的映射，
     但只有「问的是我」的 bob 单播应答；
  3. alice 学到 bob 的映射，立刻把排队的数据报发出去；
  4. 右侧标注两个时间常数：30 秒缓存过期、5 秒重问间隔。
"""
import sys, pathlib

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1]))
import matplotlib.pyplot as plt

from figures._common import (C_BLUE, C_ORANGE, C_GREEN, C_RED, C_GRAY,
                             save, clean_ax, lifeline, msg_arrow)

fig, ax = plt.subplots(figsize=(12.5, 7.6))
clean_ax(ax, xlim=(0, 27), ylim=(-1.2, 14.6))

XA, XO, XB = 4.0, 11.0, 18.0   # alice / 其他人 / bob
TOP, BOT = 12.4, 0.8

lifeline(ax, XA, BOT, TOP, "alice\n172.20.0.10")
lifeline(ax, XO, BOT, TOP, "网段上的其他人")
lifeline(ax, XB, BOT, TOP, "bob\n172.20.0.11")

# 时间轴
ax.annotate("", xy=(1.0, BOT), xytext=(1.0, TOP),
            arrowprops=dict(arrowstyle="-|>", color=C_GRAY, lw=1.2))
ax.text(0.55, (TOP + BOT) / 2, "时间", rotation=90, va="center",
        fontsize=10.5, color=C_GRAY)

# --- 第 0 幕：想发数据报，查缓存落空 ---
y = 11.2
ax.text(XA + 0.4, y + 0.35,
        "想给 172.20.0.11 发 IP 数据报\n查 ARP 缓存：没有 → 数据报排队",
        fontsize=10, color="#333333", va="bottom",
        bbox=dict(boxstyle="round,pad=0.3", fc="#eef3fb", ec=C_BLUE, lw=1.0))

# --- 第 1 幕：广播 ARP 请求 ---
y1 = 9.2
msg_arrow(ax, XA, XB, y1, "广播 ARP 请求：who-has 172.20.0.11? tell 172.20.0.10",
          color=C_ORANGE, fontsize=10)
msg_arrow(ax, XA, XO, y1 - 0.8, "", color=C_ORANGE, lw=1.4)
ax.text((XA + XO) / 2, y1 - 1.4, "（广播：所有人都听得到）", ha="center",
        fontsize=9, color=C_ORANGE)
ax.text(XO + 0.3, y1 - 2.0, "顺手记下 alice 的映射，\n但问的不是我 → 不回复",
        fontsize=9.5, color=C_GRAY, va="top")
ax.text(XB + 0.3, y1 + 0.15, "① 也顺手记下 alice 的映射\n② 问的是我 → 准备应答",
        fontsize=9.5, color=C_GREEN, va="bottom")

# --- 第 2 幕：单播应答 ---
y2 = 5.7
msg_arrow(ax, XB, XA, y2, "单播 ARP 应答：172.20.0.11 is-at 2e:1c:3b:6c:db:c5",
          color=C_GREEN, fontsize=10)
ax.text((XA + XB) / 2, y2 - 0.6, "单播：只发给 alice，不打扰别人",
        fontsize=9.5, color=C_GRAY, ha="center", va="top")

# --- 第 3 幕：学习 + 冲刷队列 ---
y3 = 3.2
ax.text(XA + 0.4, y3 + 0.75,
        "学到映射 172.20.0.11 → 2e:1c:…:c5\n立刻把排队的数据报发出去",
        fontsize=10, color="#333333", va="bottom",
        bbox=dict(boxstyle="round,pad=0.3", fc="#eef7ee", ec=C_GREEN, lw=1.0))
msg_arrow(ax, XA, XB, y3, "IP 数据报（ICMP echo request）终于上路",
          color=C_BLUE, fontsize=10)

# --- 右侧：两个时间常数（避开生命线和消息） ---
ax.text(26.6, 8.3, "两个时间常数", fontsize=11, color="#222222",
        weight="bold", ha="right")
ax.text(26.6, 7.7,
        "30 秒：学到的映射缓存这么久，\n省得每个数据报都喊一嗓子；\n到期作废，防地址漂移。",
        fontsize=9.5, color=C_RED, va="top", ha="right",
        bbox=dict(boxstyle="round,pad=0.3", fc="#fdecec", ec=C_RED, lw=1.0))
ax.text(26.6, 4.9,
        "5 秒：等不到应答时，\n对同一目标至少隔 5 秒\n才重新广播问一次。",
        fontsize=9.5, color=C_ORANGE, va="top", ha="right",
        bbox=dict(boxstyle="round,pad=0.3", fc="#fdf3e7", ec=C_ORANGE, lw=1.0))

# 底部结论
ax.text(11.0, 0.2,
        "ARP 三字经：广播问、单播答、顺便学习——问和答里都带着发送方的 IP+MAC，谁收到都能记进自己的地址簿",
        ha="center", fontsize=10.5, color="#333333",
        bbox=dict(boxstyle="round,pad=0.35", fc="#eef3fb", ec=C_BLUE, lw=1.2))

save(fig, "w5d2_arp_sequence.png")
