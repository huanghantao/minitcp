# 第 30 章（Day 2）：把协议栈塞进容器——UDP 隧道

> 本章你将：
> - 搞懂一个根本障碍：我们的协议栈活在用户态，碰不到真网卡，怎么上真实网络？
> - 读懂 `tunnel/udpwire.go`：把以太网帧装进 UDP 包，借 Docker 网络当「网线」；
> - 看 `cmd/minitcp-host` 和 `cmd/minitcp-router` 两个真实二进制怎么组装你的组件；
> - 跑通 `make smoke`：不用 Docker，在本机让数据穿过你自己的路由器打个来回。

---

## 2.1 一个尴尬的处境：我们没有网卡

Day 1 的测试里，一切都发生在 `go test` 的虚拟世界：时间是摇出来的，网段是 `sim.Medium` 演的。可是明天我们要进 Docker 真实网络，第一个问题就来了：

**我们的以太网帧，怎么发到真实的网络上？**

答案是：发不了。真实网卡由操作系统内核独占，用户态程序想直接收发以太网帧，需要 TUN/TAP 设备或 raw socket，还要 root 权限，跨平台更是一团乱麻。我们的协议栈是一个普通的 Go 程序，不想也不该碰这些。

那怎么办？网络世界对此有一个标准答案，名字你一定听过：**隧道（tunnel）**。思想一句话：

> 📌 **划重点：** 走不了正门，就把包裹塞进别人的包裹里寄。我们发不出以太网帧，但任何一个 Go 程序都能发 UDP 包——那就**把整个以太网帧当成 UDP 包的载荷**寄出去，对端拆出来，喂给自己的协议栈。

对 Docker 网络（和路上所有真实的交换机、网桥）来说，它们看到的只是两个容器之间在互发普通 UDP 包；只有隧道两端的我们自己知道，UDP 载荷里躺着的是一整套「野生互联网」：ARP 请求、IP 数据报、TCP 段，全在里面。

> 💡 **你可能会问：这不是作弊吗？说好的「自己的协议栈」呢？**
>
> 恰恰相反，这是最硬核的部分。真实的 VPN（WireGuard、OpenVPN）就是这么干的：把 IP 包塞进 UDP 里穿过别人的网络。我们借的只有**「把字节从 A 搬到 B」**这一件事——UDP 不提供任何可靠性、不保证顺序、不管你是谁。帧里的 ARP、IP 路由、TCP 可靠性，**从头到尾全是我们自己的代码在处理**。UDP 是搬运工，不是协议栈。

## 2.2 udpwire.go：60 行的「网线」

打开 `tunnel/udpwire.go`，整个包只有一个类型：

```go
// UDPWire 是一条点到点的 UDP"网线"，两端各绑一个地址。
type UDPWire struct {
	conn *net.UDPConn
	peer *net.UDPAddr
	buf  []byte
}
```

四个方法，个个直白：

- `NewUDPWire(listen, peer)`：在 `listen`（如 `":5000"`）上监听，记住对端 `peer`（如 `"172.31.0.2:5000"`）。注意 `ListenUDP` 同时也用来发——一条 UDP「网线」是双向的。
- `Send(b)`：把一段字节（通常是一个序列化后的以太网帧）发给对端。就一行 `WriteToUDP`。
- `TryRecv()`：尝试收一个包，**至多等 2 毫秒**，有数据返回 `(数据, true)`，超时返回 `(nil, false)`。
- `Close()`：关闭。

唯一值得停下来想的是 `TryRecv` 的那 2 毫秒：

```go
_ = w.conn.SetReadDeadline(time.Now().Add(2 * time.Millisecond))
n, _, err := w.conn.ReadFromUDP(w.buf)
if err != nil {
	return nil, false // 超时或其他错误都按"暂无数据"处理
}
```

为什么不是一直阻塞着等？因为协议栈还有别的事要干——TCP 的重传定时器、ARP 的超时重问，都需要时钟往前走。如果程序死在 `ReadFromUDP` 上，对端不说话我们就永远不重传。所以这 2 毫秒**同时充当主循环的节拍**：没数据就当空转一拍，接着 Tick。Day 1 说的「摇手柄」，在真实程序里就长这样。

> ⚠️ **常见坑：** UDP 不保证送达——隧道本身就是一条「可能丢包的链路」。这非但不是缺陷，反而是卖点：我们可以在隧道上注入丢包和延迟（Day 4 的 `tc netem`），亲眼看我们的 TCP 如何对抗恶劣网络。如果隧道是可靠的，实验反而没意思了。

## 2.3 套娃时刻：一个帧的五层包装

隧道打通后，hostA 发一个 TCP 段，在网线上实际跑的东西是这样的：

![套娃封装：我们的帧躺进别人的 UDP](../../figures/out/w8d2_encapsulation.png)

由里到外，逐层看是谁的手笔：

1. **应用数据**（比如 56 字节的 payload）——你写的；
2. **我们的 TCP 段**——`seg.Serialize()`，Week 7 的线上格式，带序号/确认号/校验和；
3. **我们的 IPv4 数据报**——源 192.168.1.10、目的 10.0.2.10、TTL=64；
4. **我们的以太网帧**——源 MAC 02:00:…:0a:10、目的 MAC 是 ARP 问出来的下一跳；
5. **UDP 包**——`UDPWire.Send` 寄出，地址是隧道端点（172.31.x.x）；
6. **真实的 IPv4 + 以太网**——Docker 网桥的世界，我们看不见也不用管。

中间三层是我们七周的心血；外面两层只是快递公司的包装袋。对端容器收到 UDP 包，拆开袋子，把里面原封不动的以太网帧交给自己的协议栈——接力棒交回我们手里。

## 2.4 minitcp-host：一台真实主机的组装说明书

打开 `cmd/minitcp-host/main.go`。它是 Week 8 实验的主角，程序结构就是 Day 1 那张「字节之旅」图的可执行版。分四块看。

**第一块：组装协议栈**（是不是和 e2e 测试里的 `makePeer` 一模一样？）：

```go
in := stream.New(capacity)
out := stream.New(capacity)
sender := tcp.NewSender(in, tcp.Wrap32(42), *rto)
receiver := tcp.NewReceiver(reassembler.New(out))
peer := sim.NewPeer(localIP, uint16(*localPort), remoteIPWire, rport, in, sender, receiver, out)
```

**第二块：接网线**。隧道建好后，用一个 4 行的适配器把网络接口的出口绑到隧道上：

```go
type framePort struct{ w *tunnel.UDPWire }

func (p *framePort) Transmit(_ *netif.Interface, f wire.EthernetFrame) {
	_ = p.w.Send(f.Serialize())
}
```

你的 `netif.Interface` 以为自己连着以太网，其实每个帧都被序列化后塞进了 UDP。这就是「端口」抽象（`OutputPort` 接口）的威力：**接口不知道、也不需要知道自己接的是 sim.Medium 还是 UDP 隧道**。

**第三块：主循环**。一个 5 毫秒的 ticker 不停摇手柄，顺序和 Day 1 的 `PumpNet` 完全对应：

```go
for range ticker.C {
	// ① 隧道 → 网络接口：拆 UDP，把帧喂给 netif
	for { b, ok := w.TryRecv(); ... iface.RecvFrame(f) }
	iface.Tick(5)   // ARP 计时器
	peer.Tick(5)    // TCP 重传定时器
	// ② IP → TCP：解数据报、验校验和、喂 Peer（-v 时打印 << 段）
	for _, d := range iface.DrainReceived() { ... peer.Receive(seg) }
	// ③ 应用逻辑：send 模式写数据并 Close；echo 模式原样写回
	// ④ TCP → IP → 隧道：取段、包数据报、SendDatagram 到网关（-v 时打印 >> 段）
	for _, seg := range peer.TakeSegments() { ... iface.SendDatagram(d, gwIP) }
}
```

**第四块：应用逻辑**，简单到可爱——`send` 模式把 `-payload` 写进 Peer、Close，然后等回声，收完比对一致就打印 `SUCCESS` 退出；`echo` 模式收到什么就原样写回去。一个回声程序：简单，但足以证明「每个字节都完好地打了个来回」。

> 💡 **你可能会问：ISN 怎么是固定的 42？**
>
> 你眼很尖。真实 TCP 的 ISN 必须随机（Week 3 讲过：防旧连接的迷途段）。这里写死 42 是为了实验可复现——两边甚至都是 42，靠四元组（双方 IP+端口）区分方向。这是「教学简化」，Day 5 的「还差什么」清单里有它。

## 2.5 minitcp-router：我们的 Router 第一次上真网

`cmd/minitcp-router/main.go` 更短。它有**两条腿**：两条 UDP 隧道、两个网络接口，分别连着两个网段：

```go
for i, leg := range legs {
	w, _ := tunnel.NewUDPWire(leg.listen, leg.peer)
	iface := netif.New("eth"+..., &framePort{w: w}, mac, ip)
	ifNum := r.AddInterface(iface)
	// 直连路由：本接口网段的数据报从本接口直接发给目的地址
	prefix := uint32(wire.MustParseIPv4Address(leg.ip)) & 0xffffff00
	r.AddRoute(prefix, 24, nil, ifNum)
}
```

注意那行 `& 0xffffff00`：把接口 IP 掩掉最后 8 位，得到本网段的 /24 前缀，自动配出一条直连路由——和 Day 1 测试里手写的两条 `AddRoute` 是同一回事，只是这里算出来的。

主循环只有三件事：每条隧道收帧喂接口、接口 Tick、`r.Route()` 转发。你 Week 6 写的最长前缀匹配、TTL-1、重算校验和，从这一行开始，转发的是**真实网络上真实的包**。

## 2.6 先不碰 Docker：make smoke 本地冒烟

Docker 实验明天再上。今天先在本机把三个进程跑起来——`experiments/exp03-minitcp-tun/smoke_local.sh` 干的就是这件事：在本机用 127.0.0.1 上的 UDP 隧道，搭出和 Docker 一模一样的「hostA — router — hostB」：

```bash
make smoke
```

它会自动 `go build` 两个二进制到 `bin/`，先后拉起 router（两条隧道）、hostB（echo 模式）、hostA（send 模式，31 字节 payload），最多等 30 秒。我跑出来的真实输出：

```text
=== hostA ===
minitcp 主机上线: ip=192.168.1.10 mac=02:00:00:00:0a:10 gateway=192.168.1.1 mode=send
发送 31 字节，等待回声……
SUCCESS: 收到回声 31 字节，与发送完全一致 ✓
=== hostB ===
minitcp 主机上线: ip=10.0.2.10 mac=02:00:00:00:0b:10 gateway=10.0.2.1 mode=echo
回声 31 字节
对端已关闭，回显完毕，再见
✓ 冒烟测试通过：数据经过我们自己的协议栈和路由器完好往返
```

31 个字节，经过了：你的 ByteStream、TCPSender、TCP 段序列化、IPv4 数据报、ARP（问网关的 MAC）、以太网帧、UDP 隧道、路由器的两张网卡和最长前缀匹配、又一次 ARP（问 hostB 的 MAC）、对端的 netif、TCPReceiver、Reassembler、ByteStream——然后原路回来。**一次 `make smoke`，全员上岗。**

## 2.7 动手练习

1. **必做**：跑 `make smoke`，确认看到 SUCCESS 行。
2. 给 hostA 加上 `-v` 重跑一次（照抄 `smoke_local.sh` 里的三条命令，在 hostA 的命令行上加 `-v`），把每个 `>>`/`<<` 段和 Week 3/4 的知识对上：哪个是 SYN？SYN-ACK 的 ACK 号为什么是 43？
3. 给 router 也加 `-v`，观察它打印的帧：找到类型 `0x0806`（ARP）和 `0x0800`（IPv4）的帧，数一数一次完整回声里各有几帧。第一个帧是什么类型？为什么是它？
4. （挑战）打开 `cmd/minitcp-host/main.go`，把 `framePort.Transmit` 里加一行：每发 10 个帧就故意丢掉 1 个不发。重跑 smoke，还能 SUCCESS 吗？谁救的场？（玩完记得改回来。）

## 参考答案

- 两个二进制的完整源码：`cmd/minitcp-host/main.go`、`cmd/minitcp-router/main.go`，隧道：`tunnel/udpwire.go`；
- 第 2 题提示：SYN-ACK 里 `ACK=43` = 对端 SYN（seq=42）占了一个序号，42+1；
- 第 3 题提示：第一个帧是 ARP 请求（广播，目的 MAC 全 f）——hostA 要发数据报给网关，得先问出 192.168.1.1 的 MAC，Week 5 的流程原样上演；
- 第 4 题：仍然 SUCCESS——你亲手造的丢包被你自己的超时重传救了回来，这正是 Day 4 的预演。

---

## 2.8 本章小结

- ✅ 用户态碰不了真网卡 → 隧道思想：以太网帧装进 UDP，借别人的网络当网线；
- ✅ `UDPWire` 只有 Send/TryRecv 两个动作，TryRecv 的 2 毫秒兼当主循环节拍；
- ✅ 出隧道的包是五层套娃：里三层（TCP/IPv4/以太网）全是我们的代码，外两层（UDP/真实 IP）只是搬运工；
- ✅ `minitcp-host`/`minitcp-router` 就是 Day 1 那张字节之旅图的可执行版；`framePort` 让 netif 分不清自己接的是 Medium 还是隧道；
- ✅ `make smoke` 全绿：31 字节在本机穿越我们自己的路由器打了个来回。

本机玩明白了，明天进 Docker：三个容器、两个真实网桥、还有一个最容易混的坑——**两层地址**。

👉 **[第 31 章（Day 3）：动手实验——完美链路回声](./03-Day3-动手实验-完美链路回声.md)**
