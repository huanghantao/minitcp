"""W4D2 图：超时重传时间线——RTO 与指数退避。

两条生命线（发送方 / 接收方），演示：
  1. 数据段发出后丢失，RTO=100ms 超时 → 重传，RTO 翻倍为 200ms；
  2. 重传再次丢失，等满 200ms → 再重传，RTO 翻倍为 400ms；
  3. 第三次终于到达，确认回来 → RTO 恢复初始值、连续重传清零。
"""
import sys, pathlib

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1]))
import matplotlib.pyplot as plt

from figures._common import (C_BLUE, C_ORANGE, C_GREEN, C_RED, C_GRAY,
                             save, clean_ax, lifeline, msg_arrow)

fig, ax = plt.subplots(figsize=(11.5, 7.0))
clean_ax(ax, xlim=(0, 22), ylim=(-1.4, 13.4))

XS, XR = 4.0, 16.0   # 发送方、接收方的生命线 x 坐标
TOP, BOT = 11.2, 0.6

lifeline(ax, XS, BOT, TOP, "发送方 Sender")
lifeline(ax, XR, BOT, TOP, "接收方 Receiver")

# 时间轴（左侧）
ax.annotate("", xy=(1.0, BOT), xytext=(1.0, TOP),
            arrowprops=dict(arrowstyle="-|>", color=C_GRAY, lw=1.2))
ax.text(0.55, (TOP + BOT) / 2, "时间", rotation=90, va="center",
        fontsize=10.5, color=C_GRAY)

def lost_cross(x, y):
    """画一个红叉表示段在路上丢了。"""
    d = 0.28
    ax.plot([x - d, x + d], [y - d, y + d], color=C_RED, lw=2.4, zorder=6)
    ax.plot([x - d, x + d], [y + d, y - d], color=C_RED, lw=2.4, zorder=6)

def timer_bar(y0, y1, label):
    """发送方生命线旁的 RTO 计时条。"""
    x = XS - 1.15
    ax.annotate("", xy=(x, y1), xytext=(x, y0),
                arrowprops=dict(arrowstyle="<->", color=C_ORANGE, lw=1.8))
    ax.text(x - 0.25, (y0 + y1) / 2, label, rotation=90, va="center",
            ha="right", fontsize=9.5, color=C_ORANGE)

# --- 第一幕：发出数据段，丢了 ---
y = 10.2
msg_arrow(ax, XS, 11.6, y, "数据段 seq=1（5 字节）", color=C_BLUE, y2=y - 0.9)
lost_cross(11.6, y - 0.9)
ax.text(11.6, y - 1.5, "丢了！接收方毫无察觉", ha="center", fontsize=9.5, color=C_RED)

# --- RTO=100 超时，重传，RTO 翻倍 ---
y2 = 7.9
timer_bar(y, y2, "RTO = 100ms")
msg_arrow(ax, XS, 11.6, y2, "超时！重传最早的未确认段", color=C_ORANGE,
          dashed=True, y2=y2 - 0.9)
lost_cross(11.6, y2 - 0.9)
ax.text(11.6, y2 - 1.5, "又丢了（连续重传 1 次，RTO 翻倍为 200ms）",
        ha="center", fontsize=9.5, color=C_RED)

# --- RTO=200 超时，再重传，这次到了 ---
y3 = 5.0
timer_bar(y2, y3, "RTO = 200ms")
msg_arrow(ax, XS, XR, y3, "再次重传（连续重传 2 次，RTO → 400ms）",
          color=C_ORANGE, dashed=True, y2=y3 - 0.9)

# --- 确认回来 ---
y4 = 2.9
msg_arrow(ax, XR, XS, y4, "确认 ackno=6, window=…", color=C_GREEN, y2=y4 - 0.9)

# 底部结论
ax.text(10.0, 0.35,
        "收到新确认：RTO 恢复初始值，连续重传次数清零，还有在途段就重新计时",
        ha="center", fontsize=11, color="#333333",
        bbox=dict(boxstyle="round,pad=0.35", fc="#eef7ee", ec=C_GREEN, lw=1.2))

save(fig, "w4d2_retx_timeline.png")
