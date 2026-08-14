"""生图脚本公共设施：中文字体、输出目录、网络教程常用图元。

每个 gen_*.py 脚本开头：

    import sys, pathlib
    sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1]))
    from figures._common import OUT, save, C_BLUE, box, lifeline, msg_arrow, header_row, ...

脚本可以独立运行，也可以被 gen_all.py 统一运行。
所有涉及精确坐标的图一律用脚本生成 PNG（不放会偏移的 ASCII 图），
想改图就改对应的 gen_*.py 再重跑。
"""

import pathlib

import matplotlib

matplotlib.use("Agg")

import matplotlib.pyplot as plt

ROOT = pathlib.Path(__file__).resolve().parents[1]
OUT = ROOT / "figures" / "out"

plt.rcParams["font.sans-serif"] = [
    "Arial Unicode MS",
    "PingFang SC",
    "Hiragino Sans GB",
    "STHeiti",
    "Songti SC",
]
plt.rcParams["axes.unicode_minus"] = False

# 统一的配色
C_BLUE = "#1f77b4"
C_ORANGE = "#ff7f0e"
C_GREEN = "#2ca02c"
C_RED = "#d62728"
C_GRAY = "#7f7f7f"
C_PURPLE = "#9467bd"
C_BG = "#f7f7f7"


def save(fig, name: str, dpi: int = 150):
    """保存图片到 figures/out/，并关闭画布。"""
    OUT.mkdir(parents=True, exist_ok=True)
    path = OUT / name
    fig.savefig(path, dpi=dpi, bbox_inches="tight", facecolor="white")
    plt.close(fig)
    print(f"  saved {path}")


def clean_ax(ax, xlim=(0, 10), ylim=(0, 10)):
    """把坐标轴变成一张干净的白纸（网络示意图不需要坐标轴）。"""
    ax.set_xlim(*xlim)
    ax.set_ylim(*ylim)
    ax.set_xticks([])
    ax.set_yticks([])
    for spine in ax.spines.values():
        spine.set_visible(False)


def box(ax, x, y, w, h, text="", fc=C_BG, ec="#333333", fontsize=11,
        text_color="#222222", lw=1.2, zorder=3, rounded=True):
    """画一个带文字的方框（表示主机、协议层、队列……），返回方框中心。"""
    style = "round,pad=0.02,rounding_size=0.12" if rounded else "square,pad=0.02"
    ax.add_patch(plt.Rectangle((x, y), w, h, fc=fc, ec=ec, lw=lw, zorder=zorder))
    if text:
        ax.text(x + w / 2, y + h / 2, text, ha="center", va="center",
                fontsize=fontsize, color=text_color, zorder=zorder + 1)
    return (x + w / 2, y + h / 2)


def msg_arrow(ax, x1, x2, y, label="", color=C_BLUE, dashed=False, lw=2.0,
              label_dy=0.25, fontsize=10, y2=None):
    """时序图里的消息箭头：从 (x1,y) 指向 (x2,y2 或 y)。

    dashed=True 表示重传/可选/丢失的消息。
    """
    if y2 is None:
        y2 = y
    ax.annotate(
        "",
        xy=(x2, y2),
        xytext=(x1, y),
        arrowprops=dict(
            arrowstyle="-|>",
            color=color,
            lw=lw,
            linestyle="--" if dashed else "-",
            shrinkA=0,
            shrinkB=0,
            mutation_scale=16,
        ),
    )
    if label:
        ax.text((x1 + x2) / 2, (y + y2) / 2 + label_dy, label,
                ha="center", va="bottom", fontsize=fontsize, color=color,
                bbox=dict(boxstyle="round,pad=0.2", fc="white", ec="none", alpha=0.85),
                zorder=6)


def lifeline(ax, x, y0, y1, label="", color="#999999"):
    """时序图里的生命线（竖虚线）+ 顶部标签。"""
    ax.plot([x, x], [y0, y1], color=color, lw=1.2, ls="--", zorder=1)
    if label:
        ax.text(x, y1, label, ha="center", va="bottom", fontsize=12,
                color="#222222",
                bbox=dict(boxstyle="round,pad=0.3", fc=C_BG, ec="#333333", lw=1.0),
                zorder=5)


def header_row(ax, x, y, fields, unit_w=1.0, h=0.9, fontsize=10,
               second_row=None, note=None):
    """画协议首部示意图：一排按宽度比例的字段格子。

    fields: [(字段名, 宽度比例), ...]，如 [("源端口", 1), ("目的端口", 1)]
    second_row: 可选，每个字段下方的位数标注，如 ["0", "16", "31"]
    返回整排的总宽度（便于画下一行）。
    """
    total = sum(w for _, w in fields) * unit_w
    cur = x
    for name, w in fields:
        box(ax, cur, y, w * unit_w, h, name, fc="#eef3fb", fontsize=fontsize, rounded=False)
        cur += w * unit_w
    if second_row:
        cur = x
        for (name, w), tick in zip(fields, second_row):
            ax.text(cur, y - 0.12, tick, ha="left", va="top", fontsize=fontsize - 1,
                    color=C_GRAY)
            cur += w * unit_w
        ax.text(cur, y - 0.12, "", ha="left", va="top")
    if note:
        ax.text(x, y + h + 0.15, note, ha="left", va="bottom", fontsize=fontsize,
                color=C_GRAY)
    return total
