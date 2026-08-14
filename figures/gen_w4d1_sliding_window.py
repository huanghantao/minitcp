"""W4D1 图：发送方滑动窗口——「还能发 = ackAbs + window − nextAbs」。

两个面板演示同一个场景（对应测试 TestSendFINOccupiesWindowSpace）：
  (a) 对端确认到 SYN（ackAbs=1），通告窗口 7；发出 7 字节数据后
      nextAbs=8，窗口右沿也是 8 —— FIN 需要再占 1 个序号，发不出去。
  (b) 对方确认全部 7 字节（ackAbs=8）并开出窗口 1，FIN 终于能发。
"""
import sys, pathlib

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1]))
import matplotlib.pyplot as plt

from figures._common import (C_BLUE, C_ORANGE, C_GREEN, C_GRAY, C_RED,
                             save, clean_ax, box)

fig, (ax1, ax2) = plt.subplots(2, 1, figsize=(11.5, 7.2))

CELL_W, CELL_H = 0.92, 1.1
X0 = 2.2

C_ACKED = "#d9f0d9"   # 已确认：浅绿
C_INFLIGHT = "#ffe3c2"  # 已发未确认：浅橙
C_USABLE = "#d6e6f7"   # 还能发：浅蓝
C_OUTSIDE = "#ececec"  # 窗口外：浅灰


def draw_panel(ax, title, ack_abs, next_abs, window, fin_label_at, note_lines,
               ylim=(-1.6, 3.6)):
    clean_ax(ax, xlim=(0, 16.2), ylim=ylim)
    ax.text(0.2, 2.9, title, fontsize=13, weight="bold", color="#222222")

    right_edge = ack_abs + window
    n_cells = 13  # 绝对序号 0..12
    labels = {0: "SYN"}
    for i in range(n_cells):
        abs_seq = i
        x = X0 + i * CELL_W
        if abs_seq < ack_abs:
            fc = C_ACKED
        elif abs_seq < next_abs:
            fc = C_INFLIGHT
        elif abs_seq < right_edge:
            fc = C_USABLE
        else:
            fc = C_OUTSIDE
        text = labels.get(abs_seq, "")
        if fin_label_at is not None and abs_seq == fin_label_at:
            text = "FIN"
        box(ax, x, 1.2, CELL_W, CELL_H, text, fc=fc, fontsize=10, rounded=False)
        ax.text(x + CELL_W / 2, 0.92, str(abs_seq), ha="center", va="top",
                fontsize=9, color=C_GRAY)

    # 窗口括号：从 ackAbs 到 ackAbs+window
    wx = X0 + ack_abs * CELL_W
    ww = window * CELL_W
    ax.annotate("", xy=(wx, 2.62), xytext=(wx + ww, 2.62),
                arrowprops=dict(arrowstyle="<->", color=C_BLUE, lw=1.8))
    ax.text(wx + ww / 2, 2.72, f"接收窗口 window = {window}", ha="center",
            fontsize=10.5, color=C_BLUE)
    # 窗口右沿竖线
    edge_x = X0 + right_edge * CELL_W
    ax.plot([edge_x, edge_x], [0.75, 2.55], color=C_RED, lw=1.6, ls="--")
    ax.text(edge_x, 0.45, "窗口右沿", ha="center", va="top", fontsize=9, color=C_RED)

    # 指针标注
    ax.annotate("ackAbs", xy=(X0 + ack_abs * CELL_W, 1.2),
                xytext=(X0 + ack_abs * CELL_W - 0.9, 0.05),
                fontsize=10, color=C_GREEN,
                arrowprops=dict(arrowstyle="->", color=C_GREEN, lw=1.4))
    ax.annotate("nextAbs", xy=(X0 + next_abs * CELL_W, 1.2),
                xytext=(X0 + next_abs * CELL_W + 0.9, 0.05),
                fontsize=10, color=C_ORANGE,
                arrowprops=dict(arrowstyle="->", color=C_ORANGE, lw=1.4))

    for i, line in enumerate(note_lines):
        ax.text(0.2, -0.75 - i * 0.42, line, fontsize=10.5, color="#333333")


# --- 面板 (a)：发满 7 字节，FIN 被窗口右沿挡住 ---
draw_panel(
    ax1,
    "(a) 发了 SYN + 7 字节数据，窗口已用完",
    ack_abs=1, next_abs=8, window=7, fin_label_at=8,
    note_lines=[
        "还能发 = ackAbs + window − nextAbs = 1 + 7 − 8 = 0",
        "输入流已关闭，FIN 想占序号 8 —— 但窗口右沿就在 8，FIN 一个位置都挤不下，发不出去！",
    ],
)
# FIN 格子画红色描边表示「想发发不出」
ax1.add_patch(plt.Rectangle((X0 + 8 * CELL_W, 1.2), CELL_W, CELL_H,
                            fill=False, ec=C_RED, lw=2.4, zorder=4))

# --- 面板 (b)：数据全被确认，窗口开出 1 格，FIN 上路 ---
draw_panel(
    ax2,
    "(b) 对方确认 7 字节（ackAbs=8）并开出窗口 1",
    ack_abs=8, next_abs=8, window=1, fin_label_at=8,
    note_lines=[
        "还能发 = 8 + 1 − 8 = 1 —— 正好够 FIN 占一个序号",
        "发出 FIN 后：inFlight = 1，定时器启动，等对方确认 ackno = 9",
    ],
)
# FIN 格子描绿边表示「能发了」
ax2.add_patch(plt.Rectangle((X0 + 8 * CELL_W, 1.2), CELL_W, CELL_H,
                            fill=False, ec=C_GREEN, lw=2.4, zorder=4))

fig.tight_layout()
save(fig, "w4d1_sliding_window.png")
