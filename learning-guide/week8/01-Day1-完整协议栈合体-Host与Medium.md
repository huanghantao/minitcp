# 第 29 章（Day 1）：完整协议栈合体——Host 与 Medium

> 本章你将：
> - 看懂 `sim.Medium`：一个「共享以太网段」怎么同时模拟交换机、丢包和损坏；
> - 逐行读懂 `sim.Host` 的 `PumpNet`：TCP 层和 IP 层之间的搬运工；
> - 逐段精读 `TestTCPOverRouter`：两台主机隔着你写的路由器传 32KB；
> - 亲手跑绿 `go test ./lab/e2e/ -run TestTCPOverRouter -v`。

---

## 1.1 上周直连，本周隔一台路由器

Week 7 的 `TestTCPOverLossyLink` 里，两台主机用一根 `sim.Link` 直连——段从这头进去，从那头出来，世界很小。

本周的世界大一点，也真实一点：

```text
client(192.168.1.10) ── seg1 ── router ── seg2 ── server(10.0.2.10)
```

两台主机在**不同的网段**，中间隔着你 Week 6 写的路由器。一个 TCP 段想到达对端，要走完这条完整的流水线：

![一个字节的全程：每一站都是我们写的组件](../../figures/out/w8d1_byte_journey.png)

注意看这张图：从 `ByteStream` 到 `TCPSender`、到 `NetIf`、到 `Router`、再到对端的 `TCPReceiver` 和 `Reassembler`——**每一个有颜色的站点，都是你这七周亲手写的代码**。本周没有新零件，只有总装。

总装需要两块新的「场地设施」（课程提供，不用你写）：

- `sim.Medium`——共享以太网段，顶替 Week 7 的一对一 `Link`；
- `sim.Host`——一台完整的主机，把 TCP 协议栈和网络接口粘起来。

---

## 1.2 sim.Medium：一根「谁都能听见」的总线

Week 5 说过，以太网段（想象成一台交换机或一条老式总线）的特点是：**一个接口发出的帧，段上其他所有接口都收得到**。`sim.Medium` 就是这个模型（`sim/medium.go`）：

```go
type Medium[I Iface] struct {
	name        string
	ifaces      []I
	lossRate    float64 // 帧丢失概率 [0,1)
	corruptRate float64 // 帧损坏概率 [0,1)（随机翻转载荷一个字节）
	...
}
```

它的 `Transmit` 是「输出端口」的回调——网络接口要发帧时调它。核心逻辑三句话：

1. 遍历段上所有接口，**跳过发送者自己**（你不会收到自己发的帧）；
2. 对每个接收者独立掷一次骰子：小于 `lossRate` 就丢（`FramesLost++`）；
3. 没丢的话再掷一次：小于 `corruptRate` 就**翻转载荷里的随机一个字节**（`^= 0xff`），再交付（`FramesCorrupted++`）。

> 💡 **你可能会问：为什么是对每个接收者独立掷骰子？**
>
> 因为真实网段上，丢包往往发生在「最后一跳」——同一台交换机发出的帧，到 A 的线好好的，到 B 的线可能就接触不良。逐接收者掷骰子，模拟的正是这种「同一帧、不同命运」。

还有一个泛型细节值得看一眼：`Medium[I Iface]` 是泛型，`Iface` 只要求几个方法（`SendDatagram`/`RecvFrame`/`Tick`/`DrainReceived`）。这意味着**同一个 Medium 既能装 reference 的接口，也能装你 lab 的接口**——测试和实验用的是同一块场地。

## 1.3 损坏一个字节，会发生什么？

`corruptRate` 是本周的新角色。Medium 损坏帧的方式很「坏」：翻转载荷里随机一个字节的全部 8 位。载荷是什么？是层层套娃的「IPv4 数据报 → TCP 段 → 应用数据」。

翻到任何一个字节，TCP 校验和都会兜不住——因为 Week 7 讲过，校验和覆盖了**整个 TCP 段 + 伪首部**。我用一个一次性程序验证过（WRITING_GUIDE §5 的方法，你也可以照做）：

```text
完好段解析 OK
损坏 1 字节后解析报错: tcp checksum mismatch
源 IP 对不上时报错: tcp checksum mismatch   ← 伪首部掺了 IP，换源地址同样露馅
```

于是整条因果链是：

```text
Medium 翻转 1 字节
  → 对端 Host.PumpNet 调 wire.ParseTCPSegment
  → 校验和不对，直接 continue（丢弃，连 Peer.Receive 都不会调）
  → 发送方等不到 ACK，RTO 到期，超时重传
```

> 📌 **划重点：** 「损坏」在 TCP/IP 世界里**不需要任何特殊处理**——它就退化成了「丢包」。校验和是分拣员，重传是兜底。这就是为什么 `TestTCPOverRouter` 敢同时开 2% 丢帧 + 1% 损坏。

## 1.4 sim.Host：把 TCP 层和 IP 层粘起来的 30 行

`sim.Host`（`sim/host.go`）是「一台完整的主机」：

```go
type Host[I Iface] struct {
	IP      wire.IPv4Address
	Gateway wire.IPv4Address // 默认网关（简化：所有出站流量都发给网关）
	Peer    *Peer
	Iface   I
}
```

四个字段恰好是四层：`Peer` 是 TCP 层（Week 1~4 + Week 7 的胶水），`Iface` 是链路层接口（Week 5），`IP`/`Gateway` 是网络层配置（Week 6 的概念）。它的灵魂是 `PumpNet`——每被调用一次，就在 TCP 层和 IP 层之间**搬运一个来回**。先看下行（网络 → TCP）：

```go
for _, d := range h.Iface.DrainReceived() {
	if d.Header.Protocol != wire.ProtocolTCP {
		continue                      // 不是 TCP 的数据报：本课程不处理
	}
	seg, err := wire.ParseTCPSegment(d.Payload, d.Header.Src, d.Header.Dst)
	if err != nil {
		continue                      // 校验和不对：丢弃（对方会重传）
	}
	h.Peer.Receive(seg)
}
```

再看上行（TCP → 网络）：

```go
for _, seg := range h.Peer.TakeSegments() {
	d := wire.IPv4Datagram{
		Header: wire.IPv4Header{
			TTL:      64,
			Protocol: wire.ProtocolTCP,
			Src:      h.IP,
			Dst:      h.Peer.RemoteIP,
		},
		Payload: seg.Serialize(),
	}
	h.Iface.SendDatagram(d, h.Gateway)
}
```

三处细节值得停下来看：

1. **`ParseTCPSegment` 为什么要传 `Src`/`Dst`？** 因为伪首部！Week 7 的考点在这里上岗了：校验和要掺 IP 地址，只能从数据报首部里取。
2. **TTL 固定 64**。这是真实世界的常见初始值（Linux 默认就是 64）。经过我们的一台路由器减 1，到对端时是 63。
3. **`SendDatagram(d, h.Gateway)`**——所有出站数据报的下一跳都是默认网关。这是一台「只有默认路由」的主机：它不做最长前缀匹配，把选择困难症全丢给路由器。

> 💡 **你可能会问：为什么叫 Pump（泵）？**
>
> 因为我们的协议栈没有中断、没有 epoll，一切动静都靠外面有人「摇手柄」。`PumpNet` 摇一次，数据在两层之间流动一次；`Tick` 摇一次，时钟前进一格。Week 7 是 `Link.Step` 替你摇，本周的测试里换成你自己摇——Day 2 你会看到真实程序里是一个 5 毫秒的 ticker 在摇。

## 1.5 TestTCPOverRouter 逐段讲

打开 `lab/e2e/e2e_test.go`（与 `reference/e2e/e2e_test.go` 逐字相同），找到 `TestTCPOverRouter`。它搭的拓扑就是 1.1 那张图，我们分四幕看。

**第一幕：场地。** 两个共享网段，各带 2% 丢帧 + 1% 损坏，随机种子不同：

```go
seg1 := sim.NewMedium[*netif.Interface]("seg1", 11, 0.02, 0.01)
seg2 := sim.NewMedium[*netif.Interface]("seg2", 22, 0.02, 0.01)
```

**第二幕：演员。** 两台 Host（client 在 192.168.1.10、server 在 10.0.2.10，各自的 Gateway 指向路由器），一台 Router 挂两个接口：

```go
client := sim.NewHost(...192.168.1.10, 网关 192.168.1.1, clientPeer, clientIf)
server := sim.NewHost(...10.0.2.10,  网关 10.0.2.1,  serverPeer, serverIf)
r := router.New()
r0 := netif.New("router-eth0", seg1, ...02:00:00:00:10:01, 192.168.1.1)
r1 := netif.New("router-eth1", seg2, ...02:00:00:00:20:01, 10.0.2.1)
```

然后 `Attach` 把四个接口分别挂到两个网段上，再配两条直连路由：

```go
r.AddRoute(uint32(wire.MustParseIPv4Address("192.168.1.0")), 24, nil, 0)
r.AddRoute(uint32(wire.MustParseIPv4Address("10.0.2.0")), 24, nil, 1)
```

`nextHop = nil` 表示「直连网段」：目的 IP 本身就是下一跳，ARP 直接问目的主机。这正是 Week 6 路由表语义的真实用法。

**第三幕：开演。** client 写入 32KB 随机数据并 Close，然后主循环摇手柄：

```go
for step := 0; step < 40000; step++ {
	client.Tick(10)
	server.Tick(10)
	r0.Tick(10)
	r1.Tick(10)
	client.PumpNet()
	server.PumpNet()
	r.Route()
	if b := server.Peer.Read(server.Peer.BytesBuffered()); len(b) > 0 {
		got = append(got, b...)
	}
	if server.Peer.Finished() {
		finished = true
		break
	}
}
```

每一轮 10 毫秒虚拟时间：两个主机各摇一次泵（收数据报喂 TCP、把 TCP 段包成数据报发走），路由器跑一次转发（TTL-1、重算校验和、查路由、ARP、发帧）。注意这个循环里**每一行都对应你写过的一个组件**。

**第四幕：验收。** 数据必须完好（`bytes.Equal`），并且把两个网段的统计打出来。reference 实现的真实输出（我跑了一遍）：

```text
=== RUN   TestTCPOverRouter
    e2e_test.go:189: seg1: {FramesSent:51 FramesLost:1 FramesCorrupted:1}
    e2e_test.go:190: seg2: {FramesSent:51 FramesLost:0 FramesCorrupted:0}
--- PASS: TestTCPOverRouter (0.00s)
```

读懂这三行：seg1 上一共交付了 51 帧，其中 1 帧被丢、1 帧被损坏——**丢包和损坏真的发生了**，但 32KB 数据分毫不差地到了。兜底的就是你的校验和和超时重传。

> ⚠️ **常见坑：** 这个测试对前面所有周「秋后算账」。如果它红而你本周什么都没写，别怀疑测试——回去看报错指向哪一层：握手卡住多半是 TCP（Week 3/4），数据报不动多半是 netif/router（Week 5/6），数据对不上多半是重组（Week 2）。

## 1.6 动手练习

1. **必做**：跑绿本周的总验收：

   ```bash
   go test ./lab/e2e/ -run TestTCPOverRouter -v
   ```

   盯着你自己的统计行：三个数字各是多少？和 reference 的一样吗？（种子固定，应该一样。）
2. 把 `lab/e2e/e2e_test.go` 里 seg1 的丢包率从 `0.02` 改成 `0.2`（20%！），重跑。还过吗？看统计行的 `FramesLost` 涨了多少。改回来再提交。
3. 在测试里 `r.Route()` 调用前后分别打印 `seg1.Stats` 和 `seg2.Stats`，跑前几步就退出：你能看到第一帧是 ARP 请求吗？（提示：ARP 也是帧。）
4. （挑战）把 client 的 `Gateway` 改成一个不存在的地址（比如 192.168.1.99），预测会发生什么再跑：哪一步卡住了？`FramesLost` 涨不涨？为什么？

## 参考答案

本周没有新组件要实现，「答案」就是读懂的确认：

- `TestTCPOverRouter` 的完整参考行为见 `reference/e2e/e2e_test.go`，配合 `reference/` 全绿套件：`go test ./reference/e2e/ -run TestTCPOverRouter -v`；
- 第 2 题：20% 丢包下仍能传完，只是步数变多、统计里 `FramesLost` 大涨——重传机制就是为这个存在的；
- 第 4 题提示：数据报照发不误，但 ARP 永远问不到 192.168.1.99 的 MAC，等待队列里的数据报超时被丢，于是 TCP 段根本没上过线，`FramesLost` 反而**不涨**（帧压根没发出来）——卡住的是 ARP，不是 TCP。

---

## 1.7 本章小结

- ✅ `sim.Medium` = 共享网段：广播式交付 + 逐接收者丢包 + 随机翻转一个字节的损坏；
- ✅ 损坏不需要特殊处理：校验和把它变成丢包，重传兜底；
- ✅ `sim.Host.PumpNet` 摇一次 = TCP↔IP 搬运一个来回；主机只有默认路由，选择困难症交给路由器；
- ✅ `TestTCPOverRouter` 全绿 = 你七周的所有组件第一次全员上岗，32KB 穿越你自己的路由器。

模拟世界里，毕业典礼已经办完了。但这一切还活在 `go test` 的虚拟时间里。明天，我们把整套协议栈塞进真实的 Docker 网络——靠一条不起眼的 UDP 隧道。

👉 **[第 30 章（Day 2）：把协议栈塞进容器——UDP 隧道](./02-Day2-把协议栈塞进容器-UDP隧道.md)**
