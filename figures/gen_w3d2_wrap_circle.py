"""W3D2 图：序号其实是个圆 + unwrap 的三候选规则。

左：32 位序号空间首尾相接成环，2^32-1 的下一个回到 0。
右：把环在某处剪开拉直——同一个线上序号对应无穷多个绝对序号
（彼此相差 2^32），unwrap 挑离 checkpoint 最近的那个（前后各看一个周期）。
"""
import sys, pathlib

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1]))
import math

import matplotlib.pyplot as plt

from figures._common import (
    C_BLUE, C_ORANGE, C_GREEN, C_RED, C_GRAY, C_BG,
    save, clean_ax, box,
)

fig, ax = plt.subplots(figsize=(12.5, 5.6))
clean_ax(ax, xlim=(0, 25), ylim=(0, 11))

# ---------- 左：序号圆环 ----------
cx, cy, r = 5.6, 5.2, 3.4
circle = plt.Circle((cx, cy), r, fill=False, ec=C_BLUE, lw=2.5)
ax.add_patch(circle)

# 方向箭头（顺时针：序号增大）
for ang_deg in (70, 200, 320):
    a = math.radians(ang_deg)
    x, y = cx + r * math.cos(a), cy + r * math.sin(a)
    # 顺时针方向的切向量
    dx, dy = math.sin(a), -math.cos(a)
    ax.annotate("", xy=(x + 0.55 * dx, y + 0.55 * dy), xytext=(x, y),
                arrowprops=dict(arrowstyle="-|>", color=C_BLUE, lw=2))

# 关键刻度
def tick(angle_deg, label, color, sub=None):
    a = math.radians(angle_deg)
    x, y = cx + r * math.cos(a), cy + r * math.sin(a)
    ax.plot([x], [y], marker="o", ms=9, color=color, zorder=5)
    lx, ly = cx + (r + 0.9) * math.cos(a), cy + (r + 1.15) * math.sin(a)
    txt = label if sub is None else f"{label}\n{sub}"
    ax.text(lx, ly, txt, ha="center", va="center", fontsize=10.5, color=color,
            weight="bold")

tick(90, "0", C_GREEN, "= 2³²（回绕点）")
tick(-90, "2³¹", C_GRAY)
tick(90 - 120, "2³² − 1", C_RED, "再加 1 就回到 0")

# ISN：每条连接从环上随机一点开始
a = math.radians(90 - 250)
x, y = cx + r * math.cos(a), cy + r * math.sin(a)
ax.plot([x], [y], marker="*", ms=20, color=C_ORANGE, zorder=6)
ax.text(x - 0.3, y - 1.0, "ISN（随机起点）", ha="center", fontsize=10.5,
        color=C_ORANGE, weight="bold")

ax.text(cx, cy, "序号空间\n2³² 个点\n首尾相接", ha="center", va="center",
        fontsize=12, color="#333333")

# ---------- 右：剪开拉直，unwrap 三候选 ----------
ox, oy = 12.2, 5.2   # 数轴原点
uw = 10.8            # 数轴长度（代表 2 个多周期）

# 数轴主线
ax.plot([ox, ox + uw], [oy, oy], color="#333333", lw=2, zorder=2)
for xx, lab in [(ox + 0.7, "checkpoint − 2³²"), (ox + 3.9, "checkpoint"),
                (ox + 7.1, "checkpoint + 2³²")]:
    ax.plot([xx, xx], [oy - 0.16, oy + 0.16], color="#333333", lw=1.5)
    ax.text(xx, oy - 0.55, lab, ha="center", va="top", fontsize=9.5, color=C_GRAY)

# 三个候选：与 checkpoint 同周期 t、上一周期 t−2³²、下一周期 t+2³²
cand = [
    (ox + 1.5, "t − 2³²", C_GRAY),
    (ox + 4.6, "t", C_GREEN),
    (ox + 7.8, "t + 2³²", C_GRAY),
]
for xx, lab, color in cand:
    ax.plot([xx], [oy], marker="v", ms=13, color=color, zorder=5)
    ax.text(xx, oy + 0.42, lab, ha="center", va="bottom", fontsize=11,
            color=color, weight="bold")

# checkpoint 标星
cpx = ox + 3.9
ax.plot([cpx], [oy], marker="*", ms=18, color=C_ORANGE, zorder=6)

# 距离比较：t 最近
ax.annotate("", xy=(cpx, oy + 1.35), xytext=(ox + 4.6, oy + 1.35),
            arrowprops=dict(arrowstyle="<->", color=C_GREEN, lw=1.6))
ax.text((cpx + ox + 4.6) / 2, oy + 1.5, "最近 ✓", ha="center", va="bottom",
        fontsize=10.5, color=C_GREEN, weight="bold")
ax.annotate("", xy=(ox + 1.5, oy + 2.35), xytext=(cpx, oy + 2.35),
            arrowprops=dict(arrowstyle="<->", color=C_GRAY, lw=1.2))
ax.text((ox + 1.5 + cpx) / 2, oy + 2.5, "更远", ha="center", va="bottom",
        fontsize=9.5, color=C_GRAY)
ax.annotate("", xy=(cpx, oy + 2.35), xytext=(ox + 7.8, oy + 2.35),
            arrowprops=dict(arrowstyle="<->", color=C_GRAY, lw=1.2))
ax.text((cpx + ox + 7.8) / 2, oy + 2.5, "更远", ha="center", va="bottom",
        fontsize=9.5, color=C_GRAY)

ax.text(ox + uw / 2, 1.4, "unwrap(w, zero, checkpoint)：候选只可能落在 checkpoint 前后各一个周期内，\n"
        "算出同周期的 t，再和 t−2³²、t+2³² 比距离，谁近选谁",
        ha="center", va="center", fontsize=10.5, color="#333333",
        bbox=dict(boxstyle="round,pad=0.4", fc=C_BG, ec="#999999", lw=1.0))

ax.text(0.4, 10.4, "就像只有 6 位的汽车里程表：999999 之后是 000000",
        ha="left", va="center", fontsize=10.5, color=C_GRAY)

save(fig, "w3d2_wrap_circle.png")
