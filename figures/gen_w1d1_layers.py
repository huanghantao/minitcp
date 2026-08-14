"""W1D1 图：TCP/IP 四层模型——一封信的四次打包。

两台主机，各自的四层协议栈；数据从应用层一路向下打包，
经过链路传到对方，再一路向上拆包。
"""
import sys, pathlib

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1]))
import matplotlib.pyplot as plt

from figures._common import C_BLUE, C_ORANGE, C_GREEN, C_PURPLE, C_GRAY, save, clean_ax, box, msg_arrow

fig, ax = plt.subplots(figsize=(11.5, 6.5))
clean_ax(ax, xlim=(0, 23), ylim=(-1.2, 13.8))

layers = [
    ("应用层", "你想说的话：\"你好\"", C_PURPLE),
    ("传输层 (TCP)", "把字节流切成段，编号，保证可靠", C_BLUE),
    ("网络层 (IP)", "写清收件地址（IP），选路 forwarding", C_ORANGE),
    ("链路层 (Ethernet)", "管相邻两台设备之间怎么发帧", C_GREEN),
]

XA, XB, W, H, GAP = 2.0, 14.0, 7.0, 1.7, 0.55
y = 10.8
centers_a, centers_b = [], []
for name, desc, color in layers:
    box(ax, XA, y, W, H, f"{name}", fc="#ffffff", ec=color, fontsize=13, lw=2)
    box(ax, XB, y, W, H, f"{name}", fc="#ffffff", ec=color, fontsize=13, lw=2)
    ax.text(XA + W / 2, y + H / 2, "", fontsize=1)
    centers_a.append((XA + W / 2, y + H / 2))
    centers_b.append((XB + W / 2, y + H / 2))
    # 层内职责注脚
    ax.text(XA - 0.4, y + H / 2, desc, ha="right", va="center", fontsize=9.5, color=C_GRAY)
    y -= H + GAP

# 顶部标注两台主机
ax.text(XA + W / 2, 13.0, "主机 A", ha="center", fontsize=14, weight="bold")
ax.text(XB + W / 2, 13.0, "主机 B", ha="center", fontsize=14, weight="bold")

# A 内部向下、B 内部向上的实心箭头（打包/拆包）
for i in range(3):
    ax.annotate("", xy=(XA + W / 2, centers_a[i + 1][1] + H / 2 + 0.06),
                xytext=(XA + W / 2, centers_a[i][1] - H / 2 - 0.06),
                arrowprops=dict(arrowstyle="-|>", color="#555555", lw=2))
    ax.annotate("", xy=(XB + W / 2, centers_b[i][1] - H / 2 - 0.06),
                xytext=(XB + W / 2, centers_b[i + 1][1] + H / 2 + 0.06),
                arrowprops=dict(arrowstyle="-|>", color="#555555", lw=2))

# 底层之间：真实物理链路（粗箭头）
y_link = centers_a[3][1]
ax.annotate("", xy=(XB, y_link), xytext=(XA + W, y_link),
            arrowprops=dict(arrowstyle="-|>", color=C_GREEN, lw=3.5))
ax.text((XA + W + XB) / 2, y_link - 0.55, "真的有一根线/一束电波", ha="center",
        fontsize=10.5, color=C_GREEN)

# 对等层之间的虚线："逻辑上"各层在跟对方同层说话
peer_notes = ["报文 message", "段 segment（带序号）", "数据报 datagram（带 IP）"]
for i, note in enumerate(peer_notes):
    yy = centers_a[i][1]
    ax.plot([XA + W, XB], [yy, yy], color="#aaaaaa", lw=1.3, ls="--", zorder=1)
    ax.text((XA + W + XB) / 2, yy + 0.18, note, ha="center", fontsize=9.5, color=C_GRAY,
            bbox=dict(boxstyle="round,pad=0.2", fc="white", ec="none", alpha=0.9))

# 底部结论
ax.text(11.5, -0.9, "每一层只跟对方的同一层「逻辑对话」，实际字节永远从最底层走",
        ha="center", fontsize=11.5, color="#333333")

save(fig, "w1d1_layers.png")
