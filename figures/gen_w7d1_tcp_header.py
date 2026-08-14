"""W7D1 图：真实的 TCP 首部——20 个字节（无选项）。

按 RFC 9293 的经典布局，一行 32 位（4 字节），共 5 行：
  行0: 源端口(16) | 目的端口(16)
  行1: 序号 sequence number(32)
  行2: 确认号 acknowledgment number(32)
  行3: 数据偏移(4) | 保留(4) | 标志位(8) | 窗口(16)
  行4: 校验和(16) | 紧急指针(16)
对应 wire/tcpseg.go 的 ParseTCPSegment / Serialize。
"""
import sys, pathlib

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1]))
import matplotlib.pyplot as plt

from figures._common import (C_BLUE, C_GREEN, C_ORANGE, C_GRAY, C_RED,
                             save, clean_ax, box, header_row)

fig, ax = plt.subplots(figsize=(11.5, 6.6))
clean_ax(ax, xlim=(-0.4, 12.6), ylim=(-2.6, 7.6))

UNIT = 0.30   # 每个 bit 的宽度；32 bit 一行 = 9.6
H = 0.95
X = 1.0
y = 5.6

ax.text(X, y + H + 0.75, "TCP 首部 = 5 行 × 32 位 = 20 字节（无选项）",
        fontsize=13, color="#222222", weight="bold")

# 行0：端口
header_row(ax, X, y, [("源端口 source port", 16), ("目的端口 dest port", 16)],
           unit_w=UNIT, h=H, second_row=["0", "16"])
ax.text(X + 32 * UNIT + 0.25, y + H / 2, "字节 0~3：哪两个进程在对话",
        va="center", fontsize=10.5, color=C_GRAY)

# 行1：序号
y -= H + 0.55
header_row(ax, X, y, [("序号 sequence number（本段第一个字节的线上序号）", 32)],
           unit_w=UNIT, h=H, second_row=["0"])
ax.text(X + 32 * UNIT + 0.25, y + H / 2, "字节 4~7：SenderMessage.Seqno",
        va="center", fontsize=10.5, color=C_GRAY)

# 行2：确认号
y -= H + 0.55
header_row(ax, X, y, [("确认号 acknowledgment number（我下一个想收的序号）", 32)],
           unit_w=UNIT, h=H, second_row=["0"])
ax.text(X + 32 * UNIT + 0.25, y + H / 2, "字节 8~11：仅 ACK 置位时有效",
        va="center", fontsize=10.5, color=C_GRAY)

# 行3：偏移 + 标志 + 窗口
y -= H + 0.55
header_row(ax, X, y, [("首部长度\n(×4 字节)", 4), ("保留", 4),
                      ("标志位 8 位", 8), ("窗口 window size", 16)],
           unit_w=UNIT, h=H, second_row=["0", "4", "8", "16"])
ax.text(X + 32 * UNIT + 0.25, y + H / 2, "字节 12~15：无选项时首部长度 = 5",
        va="center", fontsize=10.5, color=C_GRAY)

# 标志位放大镜：字节 13 的 8 个位
fx, fy = X + 1.2, y - 1.75
flags = [("–", C_GRAY), ("–", C_GRAY), ("U", C_GRAY), ("A", C_GREEN),
         ("P", C_GRAY), ("R", C_RED), ("S", C_BLUE), ("F", C_ORANGE)]
fw = 0.62
ax.annotate("", xy=(X + 8 * UNIT + 4 * UNIT, y), xytext=(fx + 3 * fw, fy + H),
            arrowprops=dict(arrowstyle="-|>", color=C_GRAY, lw=1.2,
                            linestyle="--", shrinkA=0, shrinkB=2))
for i, (name, color) in enumerate(flags):
    box(ax, fx + i * fw, fy, fw, H * 0.8, name, fc="#eef3fb",
        fontsize=11, text_color=color, rounded=False)
ax.text(fx - 0.15, fy + H * 0.4, "标志位（字节 13）：", ha="right", va="center",
        fontsize=10.5, color="#333333")
ax.text(fx, fy - 0.45,
        "本课程只用 4 位：SYN=0x02  FIN=0x01  RST=0x04  ACK=0x10（URG/PSH 忽略）",
        fontsize=10, color=C_GRAY)

# 行4：校验和 + 紧急指针
y4 = fy - 1.9
header_row(ax, X, y4, [("校验和 checksum", 16), ("紧急指针 urgent pointer", 16)],
           unit_w=UNIT, h=H, second_row=["0", "16"])
ax.text(X + 32 * UNIT + 0.25, y4 + H / 2,
        "字节 16~19：校验和（Day 2 主角）；紧急指针恒 0",
        va="center", fontsize=10.5, color=C_GRAY)

ax.text(X, y4 - 0.75,
        "再往下就是载荷 payload——TCP 首部到此为止，正好 20 字节。",
        fontsize=11, color="#333333")

save(fig, "w7d1_tcp_header.png")
