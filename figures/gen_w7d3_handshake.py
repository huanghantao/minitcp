"""W7D3 图：三次握手——用 reference 实跑出来的真实序号。

数据来自 .scratch 验证程序（client isn=42, server isn=137）：
  1. client → server: SYN seq=42（不带 ACK）
  2. server → client: SYN+ACK seq=137, ack=43
  3. client → server: ACK seq=43, ack=138（本例捎带 2 字节数据 "hi"）
"""
import sys, pathlib

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1]))
import matplotlib.pyplot as plt

from figures._common import (C_BLUE, C_ORANGE, C_GREEN, C_GRAY,
                             save, clean_ax, lifeline, msg_arrow)

fig, ax = plt.subplots(figsize=(11.5, 6.2))
clean_ax(ax, xlim=(0, 22), ylim=(-1.6, 12.6))

XC, XSV = 4.0, 16.0
TOP, BOT = 10.8, 0.8

lifeline(ax, XC, BOT, TOP, "客户端（isn = 42）")
lifeline(ax, XSV, BOT, TOP, "服务端（isn = 137）")

# 时间轴
ax.annotate("", xy=(1.0, BOT), xytext=(1.0, TOP),
            arrowprops=dict(arrowstyle="-|>", color=C_GRAY, lw=1.2))
ax.text(0.55, (TOP + BOT) / 2, "时间", rotation=90, va="center",
        fontsize=10.5, color=C_GRAY)

# 第一步 SYN
y1 = 9.6
msg_arrow(ax, XC, XSV, y1, "① SYN  seq=42", color=C_BLUE, y2=y1 - 1.0)
ax.text(XSV + 0.5, y1 - 0.5, "SYN 占一个序号 → 下一个期望 43",
        fontsize=9.5, color=C_GRAY, va="center")

# 第二步 SYN+ACK
y2 = 6.6
msg_arrow(ax, XSV, XC, y2, "② SYN+ACK  seq=137, ack=43", color=C_ORANGE, y2=y2 - 1.0)
ax.text(XSV + 0.5, y2 - 0.3, "ack=43 确认对方的 SYN；自己的 SYN 也占一个序号",
        fontsize=9.5, color=C_GRAY, va="center")

# 第三步 ACK（捎带数据）
y3 = 3.6
msg_arrow(ax, XC, XSV, y3, "③ ACK  seq=43, ack=138（捎带数据 hi）",
          color=C_GREEN, y2=y3 - 1.0)

ax.text(10.0, 0.35,
        "三步之后：双方都知道了对方的 ISN，序号空间对齐，数据正式上路",
        ha="center", fontsize=11, color="#333333",
        bbox=dict(boxstyle="round,pad=0.35", fc="#eef7ee", ec=C_GREEN, lw=1.2))

save(fig, "w7d3_handshake.png")
