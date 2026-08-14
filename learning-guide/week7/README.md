# Week 7：端到端①——段格式、校验和与丢包链路

> 本周你将：
> - 读懂真实的 TCP 首部：20 个字节，逐字段对照 `wire/tcpseg.go`；
> - 手算一遍 RFC 1071 的 Internet Checksum，搞懂「伪首部」为什么要掺和 IP 地址；
> - 看 `sim.Peer` 怎么把你写的 Sender + Receiver 粘成「一条连接的一端」；
> - 逐行精读两个端到端测试：完美链路上的三次握手、5% 丢包链路上的 48KB 传输；
> - 把你的 lab 实现组装起来，跑绿 `go test ./lab/e2e/`——第一次端到端通车！

---

## 上周我们做到了哪

Week 6 结束时，你的路由器已经能让一个 IP 数据报跨网段「奇幻漂流」：查路由表、TTL 减一、重算校验和、ARP 找下一跳。网络层以下的路，全部打通了。

现在回头看一眼我们手里的零件：

- Week 1~4：**TCP 的两端**（字节流、重组器、接收方、发送方），能收发 `SenderMessage` / `ReceiverMessage`；
- Week 5~6：**网络层以下**（以太网、ARP、IPv4、路由器），能搬运 `EthernetFrame` 和 `IPv4Datagram`。

但这两堆零件还没正式「对接」过：TCP 的段从来没有真的被装进字节、放上链路跑过。Week 7 和 Week 8 就是全书的大合龙——本周先直连两台主机，下周穿越我们自己的路由器。

## 本周没有新 lab 组件

是的，你没看错：**本周一行 lab 代码都不用写**。但这绝不意味着轻松——本周的任务是「组装与解读」：

1. 读懂课程提供的两块基础设施：`wire/tcpseg.go`（TCP 段的线上格式）和 `sim` 包（模拟器）；
2. 逐行精读 `lab/e2e/e2e_test.go` 里的两个测试——它们就是你前六周所有工作的总验收；
3. 跑绿它们。如果红，说明前面某周的组件还有暗病，按报错回去修。

打个比方：前六周你在车间里造发动机、造变速箱、造底盘，本周把它们第一次拼成整车，点火，上路。拧螺丝的手可以停了，但眼睛要比任何时候都亮。

## 本周地图

| 章节 | 内容 | 动手量 |
|---|---|---|
| Day 1 | 真实 TCP 首部 20 字节逐字段；标志位；`TCPSegment` 与两类消息的关系 | 序列化一个段，人肉解码十六进制 |
| Day 2 | Internet Checksum 手算（RFC 1071 经典例子）；伪首部为什么掺 IP 地址 | 篡改一个字节，亲眼看解析报错 |
| Day 3 | `sim.Peer` 胶水：Write/Close 驱动发送方、纯 ACK 的时机、SYN-ACK 天然产生 | 逐行精读 `TestTCPHandshakeFlags` |
| Day 4 | `sim.Link` 丢包链路；`TestTCPOverLossyLink` 逐行讲；联动 exp02 对比内核重传 | 跑绿 `TestTCPOverLossyLink`，改参数玩 |

## 战场预览

本周你**只读不写**的文件：

- `wire/tcpseg.go`、`wire/checksum.go`、`wire/ipv4.go`（伪首部在那里面）；
- `sim/peer.go`、`sim/link.go`（注释非常详细，是绝佳的阅读材料）；
- `lab/e2e/e2e_test.go`（和 `reference/e2e/e2e_test.go` 逐字相同——测试本身就是规格）。

验收命令（本周最后一天要全绿）：

```bash
go test ./lab/e2e/ -run 'TestTCPHandshakeFlags|TestTCPOverLossyLink' -v
```

> 📌 **划重点：** 这两个测试用的是你自己的 `lab/` 组件（`lab/stream`、`lab/tcp`、`lab/reassembler`……）。它们绿，等于宣告：你前六周写的每一行代码，真的能撑起一次 48KB 的可靠传输。

👉 **[第 25 章（Day 1）：真实的 TCP 首部——20 个字节的艺术](./01-Day1-真实的TCP首部-20个字节的艺术.md)**
