"""W1D2 图：不靠谱的快递员——丢包、乱序、重复、延迟。

发送方按 1→2→3→4 的顺序寄出包裹，经过「网络」这位不靠谱的快递员，
接收方实际看到的却是：3 号先到、2 号丢了、3 号又来了一份、4 号姗姗来迟。
"""
import sys, pathlib

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1]))
import matplotlib.pyplot as plt

from figures._common import (
    C_BLUE, C_ORANGE, C_GREEN, C_RED, C_GRAY, C_BG,
    save, clean_ax, box, msg_arrow,
)

fig, ax = plt.subplots(figsize=(11.5, 6.2))
clean_ax(ax, xlim=(0, 23), ylim=(-1.6, 13.6))

# ---- 发送方：按顺序寄出 4 个包裹 ----
ax.text(3.0, 12.6, "发送方（按顺序寄出）", ha="center", fontsize=13, weight="bold")
pkgs_out = [("1 号包裹", 10.6), ("2 号包裹", 8.6), ("3 号包裹", 6.6), ("4 号包裹", 4.6)]
for label, y in pkgs_out:
    box(ax, 1.4, y, 3.2, 1.3, label, fc="#ffffff", ec=C_BLUE, fontsize=11, lw=1.8)

# ---- 中间：网络 = 不靠谱的快递员 ----
box(ax, 8.6, 4.0, 5.8, 8.2, "", fc=C_BG, ec=C_GRAY, fontsize=12, lw=1.5)
ax.text(11.5, 11.3, "网络", ha="center", fontsize=13, weight="bold")
ax.text(11.5, 10.3, "（不靠谱的快递员）", ha="center", fontsize=10.5, color=C_GRAY)
ax.text(11.5, 8.9, "可能弄丢、可能抄近道\n可能多送一份、可能在路上睡大觉",
        ha="center", va="top", fontsize=10, color=C_GRAY)

# ---- 接收方：实际收到的 ----
ax.text(19.8, 12.6, "接收方（实际收到）", ha="center", fontsize=13, weight="bold")
# 3 号先到了（乱序）
box(ax, 18.2, 10.0, 3.2, 1.3, "3 号包裹", fc="#ffffff", ec=C_ORANGE, fontsize=11, lw=1.8)
# 1 号随后到
box(ax, 18.2, 7.8, 3.2, 1.3, "1 号包裹", fc="#ffffff", ec=C_BLUE, fontsize=11, lw=1.8)
# 3 号又来了一份（重复）
box(ax, 18.2, 5.6, 3.2, 1.3, "3 号包裹（又来一份）", fc="#ffffff", ec=C_RED, fontsize=10, lw=1.8)
# 4 号很久以后才到（延迟）
box(ax, 18.2, 3.4, 3.2, 1.3, "4 号包裹（姗姗来迟）", fc="#ffffff", ec=C_GREEN, fontsize=10, lw=1.8)

# ---- 包裹的旅程（箭头） ----
# 1 号：正常但慢半拍（到达排第二）
msg_arrow(ax, 4.6, 18.2, 11.25, "", color=C_BLUE, y2=8.45)
# 2 号：半路丢了——箭头到网络中央戛然而止，画个红叉
msg_arrow(ax, 4.6, 11.5, 9.25, "", color=C_RED, y2=7.0)
ax.text(11.5, 7.0, "✕", ha="center", va="center", fontsize=22, color=C_RED, weight="bold", zorder=7)
ax.text(11.5, 6.2, "2 号丢了", ha="center", va="top", fontsize=10.5, color=C_RED)
# 3 号：第一个冲到（乱序），还重复送了一份
msg_arrow(ax, 4.6, 18.2, 7.25, "", color=C_ORANGE, y2=10.65)
msg_arrow(ax, 11.5, 18.2, 5.2, "", color=C_RED, dashed=True, y2=6.25)
ax.text(14.6, 4.75, "重复", ha="center", fontsize=10, color=C_RED)
# 4 号：在路上耽搁很久才到（延迟）
msg_arrow(ax, 4.6, 18.2, 5.25, label="延迟", color=C_GREEN, y2=4.05, label_dy=-0.55)

# ---- 两侧标注 ----
ax.text(3.0, 3.6, "顺序：1 → 2 → 3 → 4", ha="center", fontsize=10.5, color=C_GRAY)
ax.text(19.8, 2.3, "顺序：3 → 1 → 3 → 4（2 没了）", ha="center", fontsize=10.5, color=C_GRAY)

# ---- 底部结论 ----
ax.text(11.5, -1.1, "网络天生不靠谱：丢包、乱序、重复、延迟——TCP 的全部工作，就是把它们「藏」起来",
        ha="center", fontsize=11.5, color="#333333")

save(fig, "w1d2_unreliable.png")
