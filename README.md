# 🌐 minitcp：从零手写一个 TCP/IP 协议栈（Go 版）

> 这是一套**完全面向网络零基础**的手把手教程：从"两台电脑怎么说话"开始，
> 用 Go 亲手造出字节流、乱序重组器、TCP 接收/发送方、ARP、路由器，
> 最后让两台 Docker 容器通过**你自己写的协议栈**互相传数据。
>
> **主线**：Stanford CS144 的实验骨架——TCP 不是背出来的，是一行一行写出来的。
>
> **适合谁：** Go 比较熟、但网络几乎零基础，想把 TCP 真正吃透的开发者。
>
> **承诺：** 每个概念都从 0 讲透；每一行代码都有测试守护；
> 每个"网络现象"都能在 Docker 容器里亲眼看到。

---

## 🤔 这门课长什么样？

```
minitcp/（仓库根）
├── learning-guide/   ← 教程正文（按周组织，从这里开始读）
├── lab/              ← 你的战场：函数体是空的（panic("TODO")），测试已经写好
├── reference/        ← 参考答案：完整实现，测试全绿
├── wire/             ← 课程提供的"线上格式"库（以太网/IP/ARP/TCP 段的编解码）
├── sim/              ← 课程提供的网络模拟器（会丢包的链路、共享网段、主机胶水）
├── tunnel/           ← UDP 隧道（实验用：把以太网帧装进 UDP 穿过 Docker 网络）
├── cmd/              ← 可跑的二进制：minitcp-host / minitcp-router
├── experiments/      ← Docker 网络实验（抓包、注入丢包、跑自己的协议栈）
└── figures/          ← 所有配图的生图脚本 + 生成好的 PNG（想改图就改脚本重跑）
```

1. **按顺序读，别跳。** 每周都依赖前面。
2. **边读边动手。** 看到"请这样写代码"，就真的去 `lab/` 里写。
3. **每写完一块就跑测试。** `go test ./lab/stream/` 绿了再往下走。
4. **卡住超过 20 分钟，去看参考答案**（`reference/` 里的同名包），看懂后**自己重写一遍**。

> 🖼️ 关于图片：所有涉及精确坐标的图都是**脚本生成的 PNG**（在 `figures/` 里），
> 不用容易变形的 ASCII 图。想调整任何一张图，改 `figures/gen_*.py` 重新运行即可。

## 📚 课程地图

| 周 | 主题 | 你会实现 | CS144 对应 |
|---|---|---|---|
| Week 1 | 两台电脑怎么通信 + 字节流 | ByteStream | checkpoint 0 |
| Week 2 | 网络会乱序：重组器 | Reassembler | checkpoint 1 |
| Week 3 | 序号的魔法：回绕与接收方 | Wrap32 + TCPReceiver | checkpoint 2 |
| Week 4 | 可靠性的另一半：发送方 | TCPSender（超时重传） | checkpoint 3 |
| Week 5 | 链路层：以太网与 ARP | NetworkInterface | checkpoint 4/5 |
| Week 6 | 网络层：IP 与路由器 | Router（最长前缀匹配） | checkpoint 6 |
| Week 7 | 端到端①：段格式与校验和 | 把 TCP 跑在丢包链路上 | checkpoint 6/7 |
| Week 8 | 端到端②：穿越自己的路由器 | 完整协议栈 + Docker 实战 | checkpoint 7 |

## 🧪 Docker 实验

| 实验 | 内容 | 对应周 |
|---|---|---|
| `make exp01` | 两台容器第一次说话：抓包亲眼看 ARP → ICMP | Week 1/5 |
| `make exp02` | tc netem 注入 100ms+5% 丢包，看真实 TCP 重传、吞吐暴跌 | Week 4 |
| `make exp03` | **跑你自己的协议栈**：hostA → 你的路由器 → hostB 回声 | Week 8 |
| `make exp03-lossy` | 同上，但链路有 10% 丢包 + 100ms 延迟 | Week 8 |

## 🚀 快速开始

```bash
# 0. 需要：Go 1.24+、Docker、Python3 + matplotlib（仅改图时需要）
# 1. 验证参考答案全部通过
make test-reference

# 2. 开始学习：读 Week 1 导读，然后在 lab/ 里写你的第一块组件
go test ./lab/stream/    # 现在应该全是 TODO panic，写完全绿
```
