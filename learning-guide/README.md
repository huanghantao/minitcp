# 🌐 minitcp：从零手写一个 TCP/IP 协议栈

> 用 Go 亲手实现 ByteStream、Reassembler、TCPReceiver、TCPSender、
> NetworkInterface(ARP)、Router，最后让两台 Docker 容器通过**你自己写的
> 协议栈**互相传数据。实验骨架来自 Stanford CS144，代码与讲解全部重新打造。

## 这套教程适合你吗

- ✅ Go 写得挺熟，但计算机网络几乎零基础
- ✅ 背过"三次握手四次挥手"，但说不清楚序号、窗口、重传到底怎么工作
- ✅ 想真正把 TCP 吃透，而不只是应付面试
- ✅ 喜欢"代码 + 实验"的学习方式，讨厌纯理论

每天 1~2 小时，八周通关。

## 怎么用这套教程

1. **按顺序读，别跳。** 每周都依赖前面。
2. **边读边动手。** 教程说"请这样写"，就真的打开 `lab/` 里对应的包去写。
3. **每写完一块就跑测试。** 绿了再往下走，测试就是最好的需求文档。
4. **卡住超过 20 分钟，去看参考答案**（`reference/` 同名包），看懂后**自己重写一遍**。

三个代码目录各司其职：

```
lab/         ← 你的战场：函数体是 panic("TODO")，测试已经写好
reference/   ← 参考答案：完整实现，测试全绿
wire/ + sim/ ← 课程提供的基础设施：线上格式编解码 + 网络模拟器
```

## 每周一览

| 周 | 主题 | 你实现的组件 |
|---|---|---|
| [Week 1](./week1/README.md) | 两台电脑怎么通信 + 字节流 | ByteStream |
| [Week 2](./week2/README.md) | 网络会乱序：重组器 | Reassembler |
| [Week 3](./week3/README.md) | 序号的魔法：回绕与接收方 | Wrap32 + TCPReceiver |
| [Week 4](./week4/README.md) | 可靠性的另一半：发送方 | TCPSender |
| [Week 5](./week5/README.md) | 链路层：以太网与 ARP | NetworkInterface |
| [Week 6](./week6/README.md) | 网络层：IP 与路由器 | Router |
| [Week 7](./week7/README.md) | 端到端①：段格式、校验和、丢包链路 | （组装周） |
| [Week 8](./week8/README.md) | 端到端②：穿越自己的路由器 | （毕业周） |

## 动手实验总表

| 命令 | 内容 |
|---|---|
| `make exp01` | 两台容器第一次说话：亲眼看 ARP → ICMP |
| `make exp02` | 注入丢包延迟，看真实 TCP 的重传与拥塞窗口 |
| `make exp03` | 跑你自己的协议栈：主机—你的路由器—主机 回声 |
| `make exp03-lossy` | 同上，但链路 10% 丢包 + 100ms 延迟 |

> 🖼️ 所有精确坐标图都是脚本生成的 PNG（`figures/`），想改图改 `gen_*.py` 重跑即可。
