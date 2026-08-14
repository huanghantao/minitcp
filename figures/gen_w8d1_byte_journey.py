# Week 8 Day 1：一个字节的全程——每一站都是我们写的组件
#
# 从 hostA 的应用 Write，到 hostB 的应用 Read，
# 一个数据字节沿途经过的全部组件（标注了实现它的那一周）。
import sys, pathlib

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1]))
import matplotlib.pyplot as plt
from figures._common import save, clean_ax, box, C_BLUE, C_GREEN, C_ORANGE, C_RED, C_GRAY, C_PURPLE

fig, ax = plt.subplots(figsize=(13, 6.6))
clean_ax(ax, xlim=(0, 28), ylim=(0, 13))


def stage(x, y, w, h, title, week, color, fs=8.5):
    box(ax, x, y, w, h, "", fc="white", ec=color, lw=1.8)
    ax.text(x + w / 2, y + h - 0.5, title, ha="center", fontsize=fs,
            weight="bold", color="#222")
    ax.text(x + w / 2, y + 0.4, week, ha="center", fontsize=8.5, color=color)


def harrow(x1, x2, y, color=C_GRAY):
    ax.annotate("", xy=(x2, y), xytext=(x1, y),
                arrowprops=dict(arrowstyle="-|>", color=color, lw=1.6,
                                shrinkA=0, shrinkB=0, mutation_scale=13))


def varrow(x, y1, y2, color=C_PURPLE):
    ax.annotate("", xy=(x, y2), xytext=(x, y1),
                arrowprops=dict(arrowstyle="-|>", color=color, lw=1.8,
                                shrinkA=0, shrinkB=0, mutation_scale=14))


# ---------- hostA：下行 ----------
ax.text(7.2, 12.4, "hostA（发送方）", ha="center", fontsize=12, weight="bold", color=C_RED)
stages_a = [
    ("应用\nWrite", "", C_GRAY),
    ("ByteStream", "Week 1", C_BLUE),
    ("TCPSender", "Week 4", C_BLUE),
    ("TCP 段", "Week 7 wire", C_RED),
    ("IPv4\n数据报", "Week 6 wire", C_ORANGE),
    ("NetIf\n(ARP 找网关)", "Week 5", C_GREEN),
]
x = 0.5
for i, (title, week, color) in enumerate(stages_a):
    stage(x, 9.7, 2.0, 2.2, title, week, color)
    if i > 0:
        harrow(x - 0.3, x, 10.8)
    x += 2.3

# ---------- 隧道 ----------
box(ax, 0.5, 6.7, 27.0, 1.6, "", fc="#eef3fb", ec=C_PURPLE, lw=1.5)
ax.text(14, 7.5, "UDP 隧道 / sim.Medium：以太网帧的「网线」（课程提供的基础设施，不是协议）",
        ha="center", fontsize=10.5, color=C_PURPLE)
varrow(13.0, 9.7, 8.3)   # hostA 出帧 → 隧道
varrow(5.3, 6.7, 5.3)    # 隧道 → router 进口
varrow(13.0, 5.3, 6.7)   # router 出口 → 隧道
varrow(16.0, 6.7, 5.5)   # 隧道 → hostB 进口

# ---------- router：转发 ----------
ax.text(9.5, 6.1, "router（我们的路由器）", ha="center", fontsize=12, weight="bold", color=C_ORANGE)
stage(4.0, 3.1, 2.6, 2.2, "NetIf 解帧", "Week 5", C_GREEN)
harrow(6.6, 7.3, 4.2)
stage(7.3, 3.1, 3.6, 2.2, "Router 最长前缀匹配\nTTL-1 重算校验和", "Week 6", C_ORANGE, fs=8)
harrow(10.9, 11.6, 4.2)
stage(11.6, 3.1, 2.8, 2.2, "NetIf\n(ARP 找 hostB)", "Week 5", C_GREEN)

# ---------- hostB：上行 ----------
ax.text(21.3, 6.1, "hostB（接收方）", ha="center", fontsize=12, weight="bold", color=C_GREEN)
stages_b = [
    ("NetIf", "Week 5", C_GREEN),
    ("IPv4\n数据报", "Week 6 wire", C_ORANGE),
    ("TCP 段", "Week 7 wire", C_RED),
    ("TCP\nReceiver", "Week 3", C_BLUE),
    ("Reassembler", "Week 2", C_BLUE),
    ("ByteStream\n应用 Read", "Week 1", C_GRAY),
]
x = 15.0
for i, (title, week, color) in enumerate(stages_b):
    stage(x, 3.1, 1.95, 2.2, title, week, color, fs=8)
    if i > 0:
        harrow(x - 0.15, x, 4.2)
    x += 2.1
harrow(14.4, 15.0, 4.2, color=C_GREEN)

ax.text(14, 1.6, "粗框有颜色的每一站，都是你亲手写过（或即将写完）的代码；\n回头路上还有一条对称的 ACK 之旅，方向相反、组件相同。",
        ha="center", fontsize=10.5, color="#333333")

save(fig, "w8d1_byte_journey.png")
