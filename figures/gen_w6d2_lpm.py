"""W6D2 图：最长前缀匹配——10.1.2.3 同时命中 /8 和 /16，选 /16。

左侧：目的地址 10.1.2.3 的二进制，标出前 8 位 / 前 16 位两段前缀。
右侧：按前缀长度从长到短排序的路由表，从上往下找第一个命中。
"""
import sys, pathlib

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1]))
import matplotlib.pyplot as plt

from figures._common import (
    C_ORANGE, C_GREEN, C_GRAY, C_BG,
    save, clean_ax, box,
)

fig, ax = plt.subplots(figsize=(13, 6.6))
clean_ax(ax, xlim=(0, 30), ylim=(-1.6, 14.2))

# ---------- 左：目的地址的二进制 ----------
ax.text(6.2, 13.5, "目的地址 10.1.2.3 的二进制", ha="center", fontsize=12.5, weight="bold")

octets = [("10", "00001010"), ("1", "00000001"), ("2", "00000010"), ("3", "00000011")]
X0, W, H, GAP = 0.8, 2.75, 1.15, 0.22
y = 11.2
for i, (dec, bits) in enumerate(octets):
    x = X0 + i * (W + GAP)
    fc = "#fde9d9" if i < 2 else "#eef3fb"  # 前 16 位橙色底，后 16 位蓝色底
    box(ax, x, y, W, H, f"{dec}\n{bits}", fc=fc, ec="#333333", fontsize=10, rounded=False)

x8 = X0 + (W + GAP)          # 第 1、2 字节之间
x16 = X0 + 2 * (W + GAP)     # 第 2、3 字节之间
for xb, c in ((x8, C_ORANGE), (x16, C_GREEN)):
    ax.plot([xb, xb], [y - 0.3, y + H + 0.15], color=c, lw=2, ls="--")
ax.text((X0 + x8) / 2, y - 0.85, "前 8 位 = 10", ha="center", fontsize=10, color=C_ORANGE)
ax.text((X0 + x16) / 2, y - 1.5, "前 16 位 = 10.1", ha="center", fontsize=10, color=C_GREEN)

# ---------- 右：路由表（已按前缀长度从长到短排序） ----------
TX = 15.2
ax.text(TX + 6.9, 13.5, "路由表（长的排前面，从上往下找）", ha="center", fontsize=12.5, weight="bold")
ax.text(TX, 12.55, "① 第一个命中 → 就选它", ha="left", va="center",
        fontsize=11, color=C_GREEN, weight="bold")

routes = [
    ("10.1.0.0/16", "接口 1\n下一跳 172.17.0.1", "✓ 命中！\n前 16 位相同", C_GREEN, 2.2),
    ("10.0.0.0/8", "接口 0\n下一跳 172.16.0.1", "✓ 也命中\n但轮不到它", C_ORANGE, 1.4),
    ("0.0.0.0/0", "接口 0\n下一跳 172.16.0.254", "默认路由\n永远命中，兜底", C_GRAY, 1.4),
]
TH = 2.0
ty = 10.2
for prefix, action, verdict, color, lw in routes:
    box(ax, TX, ty, 3.4, TH, prefix, fc="#ffffff", ec=color, lw=lw, fontsize=11.5)
    box(ax, TX + 3.4, ty, 4.6, TH, action, fc=C_BG, ec="#666666", fontsize=9.5)
    box(ax, TX + 8.0, ty, 5.8, TH, verdict, fc="#ffffff", ec=color, lw=1.2, fontsize=9.5,
        text_color=color)
    ty -= TH + 0.5

# 从地址的 /16 分界线连到 /16 表项的箭头
ax.annotate("", xy=(TX - 0.15, 10.2 + TH), xytext=(x16, y - 1.9),
            arrowprops=dict(arrowstyle="-|>", color=C_GREEN, lw=2,
                            connectionstyle="arc3,rad=-0.15"))

# 底部结论
ax.text(15, -1.2, "匹配规则：dst & mask == prefix 就算命中；命中的条目里，前缀越长越精确，永远选最长的那条",
        ha="center", fontsize=11, color="#333333")

save(fig, "w6d2_lpm.png")
