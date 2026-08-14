"""W6D1 图：IPv4 首部格式——20 个字节，5 行 32 位。

对应 wire/ipv4.go 里 IPv4Header 的线上字节布局（大端）。
用 header_row 逐行画，标出每一行的比特位置。
"""
import sys, pathlib

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1]))
import matplotlib.pyplot as plt

from figures._common import (
    C_BLUE, C_ORANGE, C_GREEN, C_RED, C_GRAY,
    save, clean_ax, box, header_row,
)

fig, ax = plt.subplots(figsize=(11, 6.2))
clean_ax(ax, xlim=(0, 22), ylim=(-1.6, 13.6))

# 每格 = 4 比特，一行 32 比特 = 8 格
UNIT = 2.2
X0 = 2.0
H = 1.15
y = 11.2

# 第 1 行：version(4) | IHL(4) | TOS(8) | total length(16)
header_row(ax, X0, y, [("version", 1), ("IHL", 1), ("TOS", 2), ("total length 总长度", 4)],
           unit_w=UNIT, h=H, fontsize=10)
ax.text(X0 + 8 * UNIT + 0.3, y + H / 2, "版本恒为 4；IHL 恒为 5（=20 字节）",
        ha="left", va="center", fontsize=9.5, color=C_GRAY)

# 第 2 行：ID(16) | flags(3) | fragment offset(13)
y -= H + 0.55
header_row(ax, X0, y, [("ID 标识", 4), ("DF MF", 1), ("fragment offset 分片偏移", 3)],
           unit_w=UNIT, h=H, fontsize=10)
ax.text(X0 + 8 * UNIT + 0.3, y + H / 2, "分片相关：本实验不产生分片",
        ha="left", va="center", fontsize=9.5, color=C_GRAY)

# 第 3 行：TTL(8) | protocol(8) | header checksum(16) —— 本周主角，上色强调
y -= H + 0.55
fields = [("TTL", 2), ("protocol", 2), ("header checksum 首部校验和", 4)]
cur = X0
colors = [C_RED, C_ORANGE, C_BLUE]
for (name, w), c in zip(fields, colors):
    box(ax, cur, y, w * UNIT, H, name, fc="#ffffff", ec=c, lw=2.2, fontsize=10.5, rounded=False)
    cur += w * UNIT
ax.text(X0 + 8 * UNIT + 0.3, y + H / 2,
        "TTL 每过一个路由器减 1；protocol=6 表示载荷是 TCP\n校验和只保护首部，转发改 TTL 后必须重算",
        ha="left", va="center", fontsize=9.5, color="#333333")

# 第 4 行：source address(32)
y -= H + 0.55
header_row(ax, X0, y, [("source address 源 IP 地址（32 位）", 8)], unit_w=UNIT, h=H, fontsize=10.5)

# 第 5 行：destination address(32)
y -= H + 0.55
header_row(ax, X0, y, [("destination address 目的 IP 地址（32 位）", 8)], unit_w=UNIT, h=H, fontsize=10.5)

# 顶部比特刻度
for bit in (0, 8, 16, 24, 31):
    x = X0 + bit / 4 * UNIT
    ax.text(x, 11.2 + H + 0.55, str(bit), ha="center", va="bottom", fontsize=9, color=C_GRAY)
ax.text(X0 - 0.35, 11.2 + H + 0.55, "比特", ha="right", va="bottom", fontsize=9, color=C_GRAY)

# 左侧行标注：每行 4 字节
offsets = ["字节 0~3", "字节 4~7", "字节 8~11", "字节 12~15", "字节 16~19"]
yy = 11.2
for label in offsets:
    ax.text(X0 - 0.35, yy + H / 2, label, ha="right", va="center", fontsize=9.5, color=C_GRAY)
    yy -= H + 0.55

# 底部结论
ax.text(11, -1.2, "IPv4 首部固定 20 字节：地址占 8 字节，剩下的字段里本周只跟 TTL / protocol / 校验和打交道",
        ha="center", fontsize=11, color="#333333")

save(fig, "w6d1_ipv4_header.png")
