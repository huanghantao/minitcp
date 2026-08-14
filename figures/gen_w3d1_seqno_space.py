"""W3D1 图：一条连接里的两套序号——绝对序号 vs 线上序号。

上排：绝对序号轴（SYN 占 0 号，数据字节 i 占 i+1 号，FIN 占最后一号）。
下排：线上序号 = 绝对序号 + ISN（mod 2^32），例子里 ISN=1000。
"""
import sys, pathlib

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1]))
import matplotlib.pyplot as plt

from figures._common import (
    C_BLUE, C_ORANGE, C_GREEN, C_RED, C_GRAY, C_BG,
    save, clean_ax, box,
)

fig, ax = plt.subplots(figsize=(12, 5.2))
clean_ax(ax, xlim=(0, 20), ylim=(0, 10))

# 内容：SYN + 数据 "abcdefg" + FIN，共 9 个序号
cells = [("SYN", C_RED)] + [(ch, C_BLUE) for ch in "abcdefg"] + [("FIN", C_ORANGE)]
ISN = 1000

W, GAP = 1.7, 0.15
X0 = 1.0
Y_ABS, H = 6.2, 1.8   # 绝对序号轴
Y_WIRE = 1.6          # 线上序号轴

ax.text(X0 - 0.4, Y_ABS + H / 2, "绝对序号\n（流内视角）", ha="right", va="center",
        fontsize=11, color="#222222", weight="bold")
ax.text(X0 - 0.4, Y_WIRE + 0.55, "线上序号\n（段里携带）", ha="right", va="center",
        fontsize=11, color="#222222", weight="bold")

for i, (name, color) in enumerate(cells):
    x = X0 + i * (W + GAP)
    # 上排：绝对序号
    box(ax, x, Y_ABS, W, H, name, fc="#ffffff", ec=color, fontsize=13, lw=2)
    ax.text(x + W / 2, Y_ABS + H + 0.28, f"{i}", ha="center", va="bottom",
            fontsize=11, color=C_GRAY)
    # 下排：线上序号（只画格子+数字）
    box(ax, x, Y_WIRE, W, 1.1, f"{ISN + i}", fc=C_BG, ec="#999999", fontsize=10)
    # 中间映射箭头：分成两段，在公式框上下各留空隙，不穿过文字
    cx = x + W / 2
    ax.plot([cx, cx], [Y_ABS - 0.06, 5.12], color="#bbbbbb", lw=1.2, zorder=1)
    ax.annotate("", xy=(cx, Y_WIRE + 1.15), xytext=(cx, 3.98),
                arrowprops=dict(arrowstyle="-|>", color="#bbbbbb", lw=1.2), zorder=1)

# 映射公式
ax.text(X0 + 4 * (W + GAP) + W / 2, (Y_ABS + Y_WIRE + 1.1) / 2 + 0.1,
        "线上序号 = 绝对序号 + ISN（mod 2³²），本例 ISN = 1000",
        ha="center", va="center", fontsize=11, color="#333333",
        bbox=dict(boxstyle="round,pad=0.35", fc="#fff8e6", ec=C_ORANGE, lw=1.2), zorder=5)

# 注解
ax.annotate("SYN 不是数据，但占 0 号\n→ 第 1 个数据字节的绝对序号是 1",
            xy=(X0 + W / 2, Y_ABS + H), xytext=(X0 + 1.2, 9.6),
            ha="left", va="top", fontsize=10, color=C_RED,
            arrowprops=dict(arrowstyle="->", color=C_RED, lw=1.2))
ax.annotate("FIN 也占 1 个序号\n→ 它同样能被对方确认",
            xy=(X0 + 8 * (W + GAP) + W / 2, Y_ABS + H), xytext=(X0 + 8 * (W + GAP) - 2.6, 9.6),
            ha="left", va="top", fontsize=10, color=C_ORANGE,
            arrowprops=dict(arrowstyle="->", color=C_ORANGE, lw=1.2))

# 手算示例：seqno=1004 带 3 字节 → 流内下标 3,4,5
ax.annotate("手算：收到 seqno=1004 带 3 字节\n1004 − 1000 = 绝对序号 4 → 流内下标 4−1 = 3（即 d、e、f）",
            xy=(X0 + 4 * (W + GAP) + W / 2, Y_WIRE), xytext=(X0 + 5.6, 0.55),
            ha="left", va="bottom", fontsize=10, color=C_GREEN,
            arrowprops=dict(arrowstyle="->", color=C_GREEN, lw=1.2))

save(fig, "w3d1_seqno_space.png")
