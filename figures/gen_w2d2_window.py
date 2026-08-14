"""W2D2 图：容量窗口 [pushed, pushed+available) 与裁剪。

对应 lab 测试 TestCapBeyondCapacityDifferentData（capacity=2）：
  上：初始窗口 [0,2)。b@1 落在窗内 → 暂存；"bX"@[2,4) 完全超窗 → 整个丢弃；
  下：a@0 补齐后 "ab" 写入并被读走，窗口滑到 [2,4)。此时 "bc"@[1,3) 到达：
      左半截在窗口左边（下标 1 已被读走）裁掉，只有 "c"@2 被收下。
"""
import sys, pathlib

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1]))
import matplotlib.pyplot as plt

from figures._common import C_BLUE, C_GREEN, C_RED, C_GRAY, save, clean_ax

fig, ax = plt.subplots(figsize=(11.5, 7.0))
clean_ax(ax, xlim=(0, 13), ylim=(-2.2, 13.8))

CW, CH, X0 = 1.25, 1.15, 1.6


def cells(y, labels, kinds):
    for i, (label, kind) in enumerate(zip(labels, kinds)):
        style = {
            "written": dict(fc="#d8f0d3", ec=C_GREEN),
            "stored": dict(fc="#dbe7f6", ec=C_BLUE),
            "gone": dict(fc="#efefef", ec="#bbbbbb"),   # 已被读走
            "hole": dict(fc="#f8f8f8", ec=C_GRAY),
        }[kind]
        ax.add_patch(plt.Rectangle((X0 + i * CW, y), CW, CH, lw=1.4, zorder=3, **style))
        if label:
            ax.text(X0 + i * CW + CW / 2, y + CH / 2, label, ha="center", va="center",
                    fontsize=13, color="#222222", zorder=4)
        ax.text(X0 + i * CW + CW / 2, y + CH + 0.12, str(i), ha="center", va="bottom",
                fontsize=9.5, color=C_GRAY)


def window_band(y, lo, hi, n):
    """在 [lo,hi) 画绿色窗口带，窗外右侧画红色带，左侧画灰色带。"""
    ax.add_patch(plt.Rectangle((X0 + lo * CW, y - 0.32), (hi - lo) * CW, CH + 0.64,
                               fc=C_GREEN, alpha=0.12, ec="none", zorder=1))
    if hi < n:
        ax.add_patch(plt.Rectangle((X0 + hi * CW, y - 0.32), (n - hi) * CW, CH + 0.64,
                                   fc=C_RED, alpha=0.10, ec="none", zorder=1))
    if lo > 0:
        ax.add_patch(plt.Rectangle((X0, y - 0.32), lo * CW, CH + 0.64,
                                   fc=C_GRAY, alpha=0.10, ec="none", zorder=1))
    # 窗口方括号标注
    ax.text(X0 + lo * CW, y - 0.55, "[", ha="center", va="top", fontsize=18,
            color=C_GREEN, weight="bold")
    ax.text(X0 + hi * CW, y - 0.55, ")", ha="center", va="top", fontsize=18,
            color=C_GREEN, weight="bold")
    ax.text(X0 + (lo + hi) * CW / 2, y - 0.62, f"接收窗口 [{lo}, {hi})",
            ha="center", va="top", fontsize=11, color=C_GREEN, weight="bold")


def fragment(y_cell, start, text, color, note, note_color=None, note_dy=0.62):
    """在格子上方画一个到达的碎片 + 说明。"""
    w = len(text) * CW
    x = X0 + start * CW
    ax.add_patch(plt.Rectangle((x, y_cell + CH + 0.85), w, 0.8, fc="white", ec=color,
                               lw=1.8, zorder=4))
    ax.text(x + w / 2, y_cell + CH + 1.25, text, ha="center", va="center",
            fontsize=12, color=color, weight="bold", zorder=5)
    ax.annotate("", xy=(x + w / 2, y_cell + CH + 0.1), xytext=(x + w / 2, y_cell + CH + 0.8),
                arrowprops=dict(arrowstyle="-|>", color=color, lw=1.8))
    ax.text(x + w / 2, y_cell + CH + 1.75 + note_dy, note, ha="center", va="bottom",
            fontsize=10.5, color=note_color or color)


N = 4  # 画下标 0..3

# ---- 上排：初始，capacity=2，窗口 [0,2) ----
y1 = 7.6
window_band(y1, 0, 2, N)
cells(y1, ["", "b", "", ""], ["hole", "stored", "hole", "hole"])
fragment(y1, 1, "b", C_BLUE, "insert(1,\"b\") 落在窗内\n→ 暂存，等空洞补齐", note_dy=0.15)
fragment(y1, 2, "bX", C_RED, "insert(2,\"bX\")：完全超窗，\n整个丢弃（等对方以后重传）", note_dy=1.35)
ax.text(X0 - 0.4, y1 + CH / 2, "初始：pushed=0\n窗口 [0, 2)", ha="right", va="center",
        fontsize=11, color="#333333")

# ---- 下排："ab" 被读走后，窗口滑到 [2,4) ----
y2 = 1.6
window_band(y2, 2, 4, N)
cells(y2, ["", "", "c", ""], ["gone", "gone", "stored", "hole"])
# 到达的碎片 "bc"@[1,3)：左半截被裁
x = X0 + 1 * CW
ax.add_patch(plt.Rectangle((x, y2 + CH + 0.85), CW, 0.8, fc="#f4f4f4", ec=C_GRAY,
                           lw=1.8, zorder=4))
ax.text(x + CW / 2, y2 + CH + 1.25, "b", ha="center", va="center", fontsize=12,
        color=C_GRAY, zorder=5)
ax.plot([x + 0.12, x + CW - 0.12], [y2 + CH + 0.97, y2 + CH + 1.53], color=C_RED,
        lw=2.2, zorder=6)
ax.add_patch(plt.Rectangle((x + CW, y2 + CH + 0.85), CW, 0.8, fc="white", ec=C_BLUE,
                           lw=1.8, zorder=4))
ax.text(x + 1.5 * CW, y2 + CH + 1.25, "c", ha="center", va="center", fontsize=12,
        color=C_BLUE, weight="bold", zorder=5)
ax.annotate("", xy=(x + 1.5 * CW, y2 + CH + 0.1), xytext=(x + 1.5 * CW, y2 + CH + 0.8),
            arrowprops=dict(arrowstyle="-|>", color=C_BLUE, lw=1.8))
ax.text(x + CW, y2 + CH + 2.5, "insert(1,\"bc\")：下标 1 已被读走，\"b\" 裁掉；\n只有 \"c\"@2 落在窗内，收下",
        ha="center", va="bottom", fontsize=10.5, color="#333333")
ax.text(X0 - 0.4, y2 + CH / 2, "\"ab\" 写入并被读走：\npushed=2，窗口滑到 [2, 4)",
        ha="right", va="center", fontsize=11, color="#333333")

ax.text(6.5, -1.9, "窗口公式：next = out.BytesPushed()，limit = next + out.AvailableCapacity()——只收 [next, limit) 内的字节",
        ha="center", fontsize=11.5, color="#333333")

save(fig, "w2d2_window.png")
