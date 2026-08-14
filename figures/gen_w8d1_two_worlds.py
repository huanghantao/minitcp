# Week 8 Day 1：exp03 的「两层世界」——overlay 地址 vs 隧道地址
#
# 上层（overlay）：192.168.1.x / 10.0.2.x，是我们自己协议栈看到的 IP 世界；
# 下层（隧道）：172.31.x.x，是 Docker 网络里 UDP 隧道的端点地址，
# 我们的协议栈根本不"认识"它们——UDP 只是搬运工。
import sys, pathlib

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1]))
import matplotlib.pyplot as plt
from figures._common import save, clean_ax, box, C_BLUE, C_ORANGE, C_GREEN, C_GRAY, C_BG

fig, ax = plt.subplots(figsize=(11.5, 6.8))
clean_ax(ax, xlim=(0, 23), ylim=(0, 14))

# ---------- 上层：overlay 世界 ----------
ax.add_patch(plt.Rectangle((0.4, 7.4), 22.2, 6.2, fc="#eef5ee", ec=C_GREEN,
                           lw=1.5, zorder=1, alpha=0.6))
ax.text(1.0, 13.0, "overlay 世界：我们自己的协议栈看到的 IP（192.168.1.x / 10.0.2.x）",
        fontsize=12, color=C_GREEN, weight="bold", va="center")

# hostA
box(ax, 1.5, 8.6, 4.6, 3.4, "", fc="white", ec=C_GREEN, lw=1.5)
ax.text(3.8, 11.4, "hostA", ha="center", fontsize=12, weight="bold")
ax.text(3.8, 10.5, "192.168.1.10\n02:00:00:00:0a:10", ha="center", fontsize=10, color="#222")
ax.text(3.8, 9.2, "网关 192.168.1.1", ha="center", fontsize=9, color=C_GRAY)

# router（两个接口）
box(ax, 9.2, 8.6, 4.6, 3.4, "", fc="white", ec=C_ORANGE, lw=1.5)
ax.text(11.5, 11.4, "router（我们的 Router）", ha="center", fontsize=11, weight="bold")
ax.text(11.5, 10.4, "eth0: 192.168.1.1\neth1: 10.0.2.1", ha="center", fontsize=10, color="#222")
ax.text(11.5, 9.2, "路由表: /24 直连两条", ha="center", fontsize=9, color=C_GRAY)

# hostB
box(ax, 16.9, 8.6, 4.6, 3.4, "", fc="white", ec=C_GREEN, lw=1.5)
ax.text(19.6, 11.4, "hostB", ha="center", fontsize=12, weight="bold")
ax.text(19.6, 10.5, "10.0.2.10\n02:00:00:00:0b:10", ha="center", fontsize=10, color="#222")
ax.text(19.6, 9.2, "网关 10.0.2.1", ha="center", fontsize=9, color=C_GRAY)

# overlay 网段连线
ax.plot([6.1, 9.2], [10.3, 10.3], color=C_GREEN, lw=2, zorder=2)
ax.plot([13.8, 16.9], [10.3, 10.3], color=C_GREEN, lw=2, zorder=2)
ax.text(7.65, 10.7, "网段 192.168.1.0/24", ha="center", fontsize=9.5, color=C_GREEN)
ax.text(15.35, 10.7, "网段 10.0.2.0/24", ha="center", fontsize=9.5, color=C_GREEN)

# ---------- 下层：隧道世界 ----------
ax.add_patch(plt.Rectangle((0.4, 0.4), 22.2, 5.6, fc="#eef3fb", ec=C_BLUE,
                           lw=1.5, zorder=1, alpha=0.6))
ax.text(1.0, 5.4, "隧道世界：Docker 网络的 UDP「网线」（172.31.x.x）——我们的协议栈看不见它",
        fontsize=12, color=C_BLUE, weight="bold", va="center")

box(ax, 1.5, 1.2, 4.6, 2.6, "hostA 容器\n172.31.0.10", fc="white", ec=C_BLUE, fontsize=11)
box(ax, 9.2, 1.2, 4.6, 2.6, "router 容器\n172.31.0.2 / 172.31.1.2", fc="white", ec=C_BLUE, fontsize=10)
box(ax, 16.9, 1.2, 4.6, 2.6, "hostB 容器\n172.31.1.10", fc="white", ec=C_BLUE, fontsize=11)

# UDP 隧道（虚线）
ax.plot([6.1, 9.2], [2.5, 2.5], color=C_BLUE, lw=2, ls="--", zorder=2)
ax.plot([13.8, 16.9], [2.5, 2.5], color=C_BLUE, lw=2, ls="--", zorder=2)
ax.text(7.65, 2.9, "UDP 隧道 :5000 ↔ :5000", ha="center", fontsize=9.5, color=C_BLUE)
ax.text(15.35, 2.9, "UDP 隧道 :5000 ↔ :5001", ha="center", fontsize=9.5, color=C_BLUE)

# ---------- 两层之间的"帧掉进 UDP" ----------
for x in (3.8, 11.5, 19.6):
    ax.annotate("", xy=(x, 3.9), xytext=(x, 8.5),
                arrowprops=dict(arrowstyle="<|-|>", color=C_GRAY, lw=1.4,
                                linestyle="--", shrinkA=0, shrinkB=0))
ax.text(5.0, 6.2, "以太网帧\n装进 UDP 包", ha="left", fontsize=9.5, color=C_GRAY)

save(fig, "w8d1_two_worlds.png")
