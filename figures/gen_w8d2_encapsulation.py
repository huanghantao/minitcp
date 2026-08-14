# Week 8 Day 2：exp03 里的「套娃」封装——我们的帧躺进别人的 UDP
#
# 一个 31 字节的应用数据，出隧道时身上叠了五层包装。
# 里三层（TCP/IPv4/以太网）全部出自我们的 wire 包和我们的协议栈；
# 外两层（UDP/真实 IP）是 Docker 网络的搬运工。
import sys, pathlib

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1]))
import matplotlib.pyplot as plt
from figures._common import save, clean_ax, box, C_BLUE, C_GREEN, C_ORANGE, C_PURPLE, C_RED, C_GRAY

fig, ax = plt.subplots(figsize=(13, 6.2))
clean_ax(ax, xlim=(0, 27.5), ylim=(0, 13.6))

# 由里到外的嵌套盒子
layers = [
    # (x, y, w, h, 标题, 颜色, 说明)
    (1.0, 1.0, 22.0, 11.0, "真实以太网帧（Docker 网桥）", C_GRAY, "Docker 网络自己的帧，我们看不见也不用管"),
    (1.7, 1.7, 20.6, 9.6, "真实 IPv4 数据报  172.31.0.10 → 172.31.0.2", C_BLUE, "隧道端点地址：UDP 包寄给谁的"),
    (2.4, 2.4, 19.2, 8.2, "UDP 首部  :5000 → :5000", C_PURPLE, "隧道本身：UDP 是搬运工，不提供任何可靠性"),
    (3.1, 3.1, 17.8, 6.8, "我们的以太网帧  02:00:…:0a:10 → 02:00:…:10:01", C_GREEN, "Week 5：wire.SerializeEthernetFrame 的产物"),
    (3.8, 3.8, 16.4, 5.4, "我们的 IPv4 数据报  192.168.1.10 → 10.0.2.10", C_ORANGE, "Week 6：TTL=64，协议号=TCP"),
    (4.5, 4.5, 15.0, 4.0, "我们的 TCP 段  12345 → 80", C_RED, "Week 7：序号/确认号/校验和全在这"),
]
for x, y, w, h, title, color, _note in layers:
    ax.add_patch(plt.Rectangle((x, y), w, h, fc="white", ec=color, lw=2.0, zorder=2))
    # 标签完整放在顶边上方的空档带里（相邻两条顶边间距 0.7，文字高约 0.31，放得下）
    ax.text(x + 0.25, y + h + 0.10, title, fontsize=10.5, color=color,
            weight="bold", va="bottom", zorder=3)

# 最中心：应用数据
box(ax, 9.3, 5.0, 5.4, 1.6, "应用数据 31 字节\n「hello minitcp …」", fc="#fdecea", ec=C_RED, fontsize=10.5)

# 右侧说明：哪层是谁写的
notes = [
    (layers[0], "Docker/内核"),
    (layers[1], "Docker/内核"),
    (layers[2], "tunnel/udpwire.go（几行 UDP）"),
    (layers[3], "我们的代码"),
    (layers[4], "我们的代码"),
    (layers[5], "我们的代码"),
]
for (x, y, w, h, _t, color, _n), who in notes:
    # 放在最外层框（右沿 x=23）之外，与该行层标签同高；颜色与层一致，像图例
    ax.text(23.3, y + h + 0.10, who, fontsize=9, color=color, va="bottom", zorder=4)

ax.text(12, 0.3, "中间三层：我们七周的全部心血；外面两层：只是帮我们搬箱子的快递",
        ha="center", fontsize=11, color="#333333")

save(fig, "w8d2_encapsulation.png")
