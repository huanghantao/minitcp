"""W5D1 图：以太网帧格式 + 装在载荷里的 ARP 消息。

上排：以太网帧首部（14 字节：目的 MAC 6 + 源 MAC 6 + 类型 2）+ 载荷。
下排：当类型 = 0x0806 时，载荷里装的 28 字节 ARP 消息（以太网+IPv4 组合）。
"""
import sys, pathlib

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1]))
import matplotlib.pyplot as plt

from figures._common import (C_BLUE, C_ORANGE, C_GREEN, C_GRAY,
                             save, clean_ax, header_row)

fig, ax = plt.subplots(figsize=(12.5, 6.6))
clean_ax(ax, xlim=(0, 26), ylim=(0, 13.4))

# --- 上排：以太网帧 ---
ax.text(1.0, 12.1, "以太网帧（frame）", fontsize=13, color="#222222", weight="bold")
frame_fields = [
    ("目的 MAC 地址", 6),
    ("源 MAC 地址", 6),
    ("类型 EtherType", 3.2),
    ("载荷 payload", 6),
]
header_row(ax, 1.0, 9.8, frame_fields, unit_w=1.0, h=1.15, fontsize=10.5,
           second_row=["0 字节", "6", "12", "14"])

# 类型取值注释（帧排下方左侧，避开格子）
ax.text(1.0, 8.75,
        "类型字段的两种取值：0x0800 → 载荷是 IPv4 数据报；0x0806 → 载荷是 ARP 消息",
        fontsize=10, color="#333333", va="top",
        bbox=dict(boxstyle="round,pad=0.35", fc="#fdf3e7", ec=C_ORANGE, lw=1.2))

# 从载荷格子引一条虚线到下面的 ARP 消息
payload_cx = 1.0 + 6 + 6 + 3.2 + 3.0
ax.annotate("", xy=(payload_cx, 6.7), xytext=(payload_cx, 9.8),
            arrowprops=dict(arrowstyle="-|>", color=C_GRAY, lw=1.6,
                            linestyle="--"))
ax.text(payload_cx + 0.35, 8.2, "类型 = 0x0806 时，\n载荷拆开长这样", fontsize=9.5,
        color=C_GRAY, va="center")

# --- 下排：ARP 消息（28 字节）---
ax.text(1.0, 5.6, "ARP 消息（28 字节，以太网 + IPv4 组合）", fontsize=13,
        color="#222222", weight="bold")
arp_fields = [
    ("硬件类型\n=1", 2.6),
    ("协议类型\n=0x0800", 2.6),
    ("MAC\n长度 6", 1.6),
    ("IP\n长度 4", 1.6),
    ("操作码", 2.2),
    ("发送方 MAC", 4.0),
    ("发送方 IP", 3.2),
    ("目标 MAC", 4.0),
    ("目标 IP", 3.2),
]
header_row(ax, 1.0, 3.4, arp_fields, unit_w=0.85, h=1.5, fontsize=9.5,
           second_row=["0", "2", "4", "5", "6", "8", "14", "18", "24"])

ax.text(1.0, 2.35,
        "前 8 字节是固定参数（本课程只支持「以太网 + IPv4」这一种组合，所以全是常量）；后 20 字节是四个地址。",
        fontsize=10, color="#333333")
ax.text(1.0, 1.55,
        "操作码：1 = 请求（who-has，此时「目标 MAC」无意义、置零）   2 = 应答（is-at，四个地址全部填实）",
        fontsize=10, color=C_BLUE)
ax.text(1.0, 0.75,
        "字节偏移标注（0/2/4/…/24）就是 wire/arp.go 里 Parse 切片用的下标——对着图读代码，一一对应。",
        fontsize=10, color=C_GREEN)

save(fig, "w5d1_ethernet_frame.png")
