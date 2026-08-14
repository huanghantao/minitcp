"""W2D1 图：碎片、空洞与「下一个期望字节」。

对应 lab 测试 TestHolesFilledLater 的三幕情景剧（capacity=100）：
  第一幕：b@1、d@3 乱序先到 → 输出流一个字节也写不出，两个碎片暂存，留下两个空洞；
  第二幕：a@0 到达 → "ab" 立刻冲入输出流，next 右移到 2；
  第三幕：c@2 到达 → 与暂存的 d@3 接上，"cd" 冲入，暂存区清空。
"""
import sys, pathlib

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1]))
import matplotlib.pyplot as plt

from figures._common import C_BLUE, C_GREEN, C_RED, C_GRAY, save, clean_ax

fig, ax = plt.subplots(figsize=(11.5, 7.2))
clean_ax(ax, xlim=(0, 13), ylim=(-1.4, 13.6))

CW, CH, X0 = 1.25, 1.15, 1.0  # 格子宽、高、起始 x

KIND_STYLE = {
    "written": dict(fc="#d8f0d3", ec=C_GREEN, hatch=None),   # 已写入输出流
    "stored": dict(fc="#dbe7f6", ec=C_BLUE, hatch=None),     # 暂存在重组器里
    "hole": dict(fc="#f2f2f2", ec=C_GRAY, hatch="///"),      # 空洞：还没收到
    "unknown": dict(fc="white", ec="#bbbbbb", hatch=None),   # 尚未到达
}


def draw_row(y, cells, next_idx, caption):
    """cells: [(文字, kind), ...] 从下标 0 开始依次画。"""
    for i, (label, kind) in enumerate(cells):
        st = KIND_STYLE[kind]
        rect = plt.Rectangle((X0 + i * CW, y), CW, CH, fc=st["fc"], ec=st["ec"],
                             lw=1.4, hatch=st["hatch"], zorder=3)
        ax.add_patch(rect)
        if label:
            ax.text(X0 + i * CW + CW / 2, y + CH / 2, label, ha="center", va="center",
                    fontsize=13, color="#222222", zorder=4)
        # 格子上方的流内下标
        ax.text(X0 + i * CW + CW / 2, y + CH + 0.12, str(i), ha="center", va="bottom",
                fontsize=9.5, color=C_GRAY)
    # 下一个期望字节标记
    nx = X0 + next_idx * CW
    ax.annotate("", xy=(nx, y - 0.12), xytext=(nx, y - 0.85),
                arrowprops=dict(arrowstyle="-|>", color=C_RED, lw=2.2))
    ax.text(nx, y - 1.0, f"next={next_idx}", ha="center", va="top",
            fontsize=10.5, color=C_RED, weight="bold")
    # 右侧解说
    ax.text(X0 + len(cells) * CW + 0.5, y + CH / 2, caption, ha="left", va="center",
            fontsize=11, color="#333333")


# 图例
lx = 1.0
for label, kind in [("已写入输出流", "written"), ("暂存（等空洞补齐）", "stored"),
                    ("空洞（还没收到）", "hole"), ("尚未到达", "unknown")]:
    st = KIND_STYLE[kind]
    ax.add_patch(plt.Rectangle((lx, 12.3), 0.55, 0.55, fc=st["fc"], ec=st["ec"],
                               lw=1.2, hatch=st["hatch"]))
    ax.text(lx + 0.7, 12.58, label, ha="left", va="center", fontsize=10, color="#333333")
    lx += 0.7 + 0.16 * len(label) + 0.5

# 三幕（capacity=100，本图不涉容量问题，只看顺序）
draw_row(9.0,
         [("", "hole"), ("b", "stored"), ("", "hole"), ("d", "stored"), ("", "unknown")],
         0, "第一幕：insert(1,\"b\")、insert(3,\"d\") 先到——\nnext=0 处是空洞，什么都写不出")
draw_row(5.2,
         [("a", "written"), ("b", "written"), ("", "hole"), ("d", "stored"), ("", "unknown")],
         2, "第二幕：insert(0,\"a\") 补上空洞——\n\"ab\" 冲入输出流，next 滑到 2")
draw_row(1.4,
         [("a", "written"), ("b", "written"), ("c", "written"), ("d", "written"), ("", "unknown")],
         4, "第三幕：insert(2,\"c\") 补齐——\n\"cd\" 跟着冲出，暂存区清空")

ax.text(6.5, -1.2, "next = 输出流的 BytesPushed()：下一个期望写入的字节下标",
        ha="center", fontsize=11, color="#333333")

save(fig, "w2d1_holes.png")
