"""W7D2 图：TCP 校验和 = InternetChecksum(伪首部 || TCP 段)。

伪首部 12 字节：源 IP(4) + 目的 IP(4) + 0(1) + 协议号(1) + TCP 长度(2)。
它不上网线，只是收发双方各自在本地拼出来、掺进校验和里的"暗号"。
对应 wire/ipv4.go 的 pseudoHeaderChecksum。
"""
import sys, pathlib

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1]))
import matplotlib.pyplot as plt

from figures._common import (C_BLUE, C_GRAY, C_GREEN, save, clean_ax, box, header_row)

fig, ax = plt.subplots(figsize=(11.5, 5.6))
clean_ax(ax, xlim=(-0.4, 13.2), ylim=(-1.2, 6.6))

UNIT = 0.30  # 每 bit 宽度；32 bit = 9.6
H = 0.95
X = 1.2

ax.text(X, 5.9, "校验和锅里煮的东西 = 伪首部（12 字节）+ 整个 TCP 段",
        fontsize=13, weight="bold", color="#222222")

# 伪首部三行
y = 4.35
header_row(ax, X, y, [("源 IP 地址", 32)], unit_w=UNIT, h=H, second_row=["0"])
ax.text(X - 0.25, y + H / 2, "伪首部\n（不上线）", ha="right", va="center",
        fontsize=11, color=C_BLUE, weight="bold")
y -= H + 0.3
header_row(ax, X, y, [("目的 IP 地址", 32)], unit_w=UNIT, h=H)
y -= H + 0.3
header_row(ax, X, y, [("全 0", 8), ("协议号 = 6（TCP）", 8), ("TCP 长度（首部+载荷字节数）", 16)],
           unit_w=UNIT, h=H)

# 加号
ax.text(X - 0.55, y - 0.95, "+", fontsize=20, color="#333333",
        ha="center", va="center", weight="bold")

# TCP 段
y -= 1.85
box(ax, X, y, 9.6, H * 0.9, "整个 TCP 段（20 字节首部 + 载荷，校验和字段先按 0 算）",
    fc="#eef3fb", fontsize=11, rounded=False)

# 结论
ax.text(X, y - 0.7,
        "发送方：算出 16 位校验和填进首部 → 上线；接收方：把同样的伪首部+收到的段再算一遍，结果为 0 才收货。",
        fontsize=10.5, color=C_GREEN)
ax.text(X, y - 1.15,
        "为什么掺 IP 地址？让 TCP 能察觉「这个段被 IP 层投错了地址/协议」——地址不对，校验和就对不上。",
        fontsize=10.5, color=C_GRAY)

save(fig, "w7d2_pseudo_header.png")
