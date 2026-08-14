# Week 5：链路层——以太网与 ARP

> 本周你将：
> - 搞懂一个萦绕已久的问题：**有了 IP 地址，为什么还要 MAC 地址？**
> - 记住全书链路层的第一直觉：**IP 是最终收件地址，MAC 是下一跳的投递工号**；
> - 拆开以太网帧的 14 字节首部，看懂 `dst / src / type` 三个字段；
> - 吃透 ARP 的三字经：**广播问、单播答、顺便学习**，以及 30 秒缓存过期、5 秒重问间隔这两个时间常数；
> - 实现课程的第五个组件 `NetworkInterface`（`lab/netif`），把 `go test ./lab/netif/` 从红跑到绿；
> - 回到 exp01 的抓包现场，逐行核对：真实内核的 ARP 和你写的 ARP 是不是一回事。

---

## 上周我们做到了哪

Week 4 结束时，你的 TCP 发送方已经相当靠谱：切段、编号、按窗口限速、超时重传、指数退避，样样齐全。加上 Week 3 的接收方，TCP 的两端都活了。

但它们还是两座孤岛。`SenderMessage`、`ReceiverMessage` 只是内存里的结构体，从没真的上过「网线」。一个段要想离开你的机器，得先被装进 **IP 数据报**，数据报再被装进**以太网帧**，帧才能真正在线路上跑。而装帧的时候会遇到一个全新问题：

> 帧的首部要填「目的 MAC 地址」。可上层只告诉我「下一跳的 IP 是 192.168.0.1」——**MAC 地址从哪来？**

这就是本周要解决的「最后一公里」问题，也是你电脑里网卡驱动 + ARP 模块每天都在做的事。

## 本周地图

| 章节 | 内容 | 动手量 |
|---|---|---|
| Day 1 | 为什么有了 IP 还要 MAC；以太网帧格式；广播地址；回看 exp01 抓包 | 手算帧字节 + 读抓包 |
| Day 2 | ARP 协议：请求/应答流程、从请求里学习、30 秒过期与 5 秒重问 | 手算时间轴 + 造一条 ARP 消息 |
| Day 3 | 代码实战：`lab/netif` 的 `SendDatagram/RecvFrame/Tick/DrainReceived` | 跑绿全部 6 个测试 |
| Day 4 | 再看抓包：把真实抓包和你的实现逐行对上；小结 + 预告 Week 6 | 重跑 exp01 + 对照清单 |

## 战场预览

你要填的文件是 `lab/netif/netif.go`（API 签名）：

```go
func New(name string, port OutputPort, eth wire.EthernetAddress, ip wire.IPv4Address) *Interface
func (i *Interface) Name() string
func (i *Interface) EthernetAddress() wire.EthernetAddress
func (i *Interface) IPAddress() wire.IPv4Address
func (i *Interface) SendDatagram(d wire.IPv4Datagram, nextHop wire.IPv4Address)
func (i *Interface) RecvFrame(f wire.EthernetFrame)
func (i *Interface) Tick(ms uint64)
func (i *Interface) DrainReceived() []wire.IPv4Datagram
```

和两个必须遵守的时间常数（已经替你定义好了）：

```go
const (
	ARPEntryTTLms      = 30 * 1000 // ARP 缓存条目的寿命：30 秒
	ARPRetryIntervalMs = 5 * 1000  // 对同一目标重发 ARP 请求的最小间隔：5 秒
)
```

编解码不用你写：`wire/ethernet.go` 和 `wire/arp.go` 已经把帧和 ARP 消息的线上格式封好了（`Serialize` / `Parse`），你的工作是**决策**：什么时候发帧、发给谁、收到之后学什么。

验收命令（本周最后一天要全绿）：

```bash
go test ./lab/netif/
```

👉 **[第 17 章（Day 1）：同一根线上的对话——MAC 与帧](./01-Day1-同一根线上的对话-MAC与帧.md)**
