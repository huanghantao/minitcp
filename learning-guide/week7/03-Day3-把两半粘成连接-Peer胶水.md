# 第 27 章（Day 3）：把两半粘成连接——Peer 胶水

> 本章你将：
> - 看懂 `sim.Peer` 如何把两条字节流 + 你的 Sender + 你的 Receiver 粘成「一条连接的一端」；
> - 讲清三件事：`Write`/`Close` 怎么驱动发送方、收到段之后什么时候回「纯 ACK」、SYN-ACK 为什么不用专门写代码就天然产生；
> - 逐行精读 `TestTCPHandshakeFlags`，并用真实输出对照三次握手的每一步。

---

## 3.1 两位客服，一个工位

回忆一下你前四周的作品：**接收方**（Receiver）只会收——收段、重组、报确认号；**发送方**（Sender）只会发——切段、按窗口发、超时重传。它俩像两位各管一摊的客服：一个只管接电话登记，一个只管往外寄包裹。

但一条 TCP 连接的一端，需要它俩**坐在同一个工位上协同办公**：

- 应用写了数据 → 得有人推动发送方去发；
- 收到一个段 → 里面的载荷要给接收方，里面的确认号要给发送方，**一个段喂两半**；
- 回给对方的段 → 得同时捎上发送方的话（数据）和接收方的话（确认号）。

这个「工位」就是 `sim/peer.go` 里的 `Peer`——课程提供的胶水层，把你写的零件粘成整体。它内部的结构一目了然：

```go
type Peer struct {
    LocalIP    wire.IPv4Address
    LocalPort  uint16
    RemoteIP   wire.IPv4Address
    RemotePort uint16 // 为 0 表示"还没学到对端"（服务端在收到 SYN 时学习）

    in       ByteStream  // 应用 → 发送方
    out      ByteStream  // 接收方 → 应用
    sender   Sender      // 你的 Week 4
    receiver Receiver    // 你的 Week 3

    outbox  []wire.TCPSegment
    aborted bool
}
```

> 💡 **你可能会问：`Sender`、`Receiver` 为什么是 interface？**
>
> 这样 sim 包既不依赖 reference 也不依赖 lab——`reference/tcp.Sender` 和你的 `lab/tcp.Sender` 只要方法集对上，都能粘进来。同一个 `Peer`，既能组装参考答案，也能组装你的实现。e2e 测试就是这么做到「一份测试，两边通用」的。

## 3.2 第一件事：Write / Close 怎么驱动发送方

应用侧的入口就两个，都只有两行：

```go
func (p *Peer) Write(data []byte) int {
    n := p.in.Push(data)      // ① 数据先推进字节流
    p.sender.Push(p.collect)  // ② 驱动发送方：看看现在能发多少
    return n
}

func (p *Peer) Close() {
    p.in.Close()              // ① 关闭流 = "没有更多数据了"
    p.sender.Push(p.collect)  // ② 驱动发送方：窗口允许就把 FIN 发出去
}
```

注意这个设计：**Peer 自己从不切段**。它只负责把数据搬进 `in` 流，然后摇铃（调 `sender.Push`）——「流里来新货了，你看着办」。切多大、现在能不能发、SYN/FIN 什么时候带上，全是你 Week 4 写的 `Push` 的决策。摇铃时传进去的 `p.collect` 是个回调：发送方每决定发一个段，就喊 `collect` 把它包成完整 `TCPSegment` 放进 `outbox`。

这就是为什么测试里客户端发起握手只需要一句 `client.Write([]byte("hi"))`——Write 推动 Push，发送方发现「还没发过 SYN」，第一个段自然是 SYN。

## 3.3 第二件事：收到段之后，什么时候回「纯 ACK」

网络侧的入口 `Receive` 是 Peer 最忙的方法，逐行拆：

```go
func (p *Peer) Receive(seg wire.TCPSegment) {
    if p.aborted {
        return
    }
    // 服务端模式：从第一个段里学到对端是谁
    if p.RemotePort == 0 {
        p.RemoteIP, p.RemotePort = seg.SrcIP, seg.SrcPort
    }
    p.receiver.Receive(seg.Sender)      // ① 段里的"发送方的话"喂给接收方
    p.sender.Receive(seg.Receiver)      // ② 段里的"接收方的话"喂给发送方

    before := len(p.outbox)
    p.sender.Push(p.collect)            // ③ 窗口可能打开了，尽量多发
    if seg.Sender.SeqLen() > 0 && len(p.outbox) == before {
        // ④ 收到了占序号的段却没有数据可捎带：回一个纯 ACK
        p.collect(p.sender.MakeEmptyMessage())
    }
}
```

①② 就是「一个段喂两半」：`seg.Sender`（对方的序号/载荷/FIN）交给接收方重组，`seg.Receiver`（对方确认的 ackno 和窗口）交给发送方销账。

③ 是顺势推一把：对方确认了新数据、窗口也许开了，发送方赶紧看看能不能多发几段。

④ 是**纯 ACK 规则**，值得划重点：

> 📌 **划重点：收到一个「占序号」的段（SYN / 数据 / FIN，`SeqLen() > 0`），就必须让对方知道「我收到了」。如果 ③ 正好发出了数据段，确认号捎在里面（捎带 ACK）；如果一个段都没发出去，就补发一个不带数据的「纯 ACK」**（`MakeEmptyMessage` 造出来的空段，只带确认号和窗口）。

为什么只对「占序号的段」回 ACK？因为纯 ACK 本身不占序号、不被确认——收到对方的纯 ACK 时 ③ 之后没有新动静，也不需要再有动静，否则两个 Peer 互相回 ACK 就永动机了。

我拿 reference 验证过这条规则：给服务端喂一个 5 字节的数据段（它自己没数据要发），它回的正是纯 ACK：

```text
服务端回: tcp 80 -> 12345 seq=138 ACK=48 (0 bytes payload, win 65531)
```

`ACK=48` = 43（数据起点）+ 5（5 字节）；窗口从 65535 缩到 65531——那 5 个字节正躺在重组器里等应用来读。接收方的心跳，一跳不差。

## 3.4 第三件事：SYN-ACK 为什么是「天然产生」的

三次握手最妙的一步是第二步：服务端回的段**同时**带 SYN（自己的流开始了）和 ACK（确认了对方的 SYN）。这个「SYN-ACK」没有任何一行专门的代码，它是 `collect` 的自然产物：

```go
func (p *Peer) collect(m wire.SenderMessage) {
    if p.RemotePort == 0 {
        return // 还不知道对端是谁，发不出去
    }
    p.outbox = append(p.outbox, wire.TCPSegment{
        SrcPort:  p.LocalPort,
        DstPort:  p.RemotePort,
        Sender:   m,                    // ← 发送方的话（SYN/数据/FIN）
        Receiver: p.receiver.Send(),    // ← 接收方此刻的话（ackno/窗口）
        SrcIP:    p.LocalIP,
        DstIP:    p.RemoteIP,
    })
}
```

**每一个外发的段，都会顺手装上接收方当前的确认号和窗口**——这就是 Day 1 说的「捎带」。推演一遍服务端的 SYN-ACK 是怎么来的：

1. 服务端的 `Receive` 收到客户端 SYN：接收方收下 SYN，期望序号变成 ISN+1；
2. 走到 ③，`sender.Push`：服务端的发送方发现自己还没发过 SYN，于是产出 `SenderMessage{SYN: true, Seqno: 137}`；
3. `collect` 打包时调 `receiver.Send()`：此刻接收方的确认号正是「客户端 ISN + 1」= 43，`AcknoSet = true`；
4. 出炉：一个 `SYN + ACK=43` 的段——SYN-ACK 就这么「顺便」诞生了。

> 📌 **划重点：** TCP 的握手不需要专门的「SYN-ACK 消息类型」。**SYN 是发送方的状态机产物，ACK 是接收方的状态机产物，`collect` 每次打包把两者拼在一起**——SYN-ACK 是两台状态机各走一步后的合影。这也是为什么 ③ 之后不会再触发 ④：SYN 段已经捎带了确认号，`outbox` 变了，纯 ACK 不必补。

顺带一提 `RemotePort == 0` 这个「服务端模式」：真实世界的服务器接受连接前并不知道客户端是谁，Peer 用 `RemotePort = 0` 表示「对端未知」——此时 `collect` 直接丢弃（发了也不知道寄给谁）；收到第一个段时，从段的源地址「学到」对端。测试里服务端就是这么建的：`makePeer("10.0.0.2", 80, "0.0.0.0", 0, ...)`。

## 3.5 逐行精读 TestTCPHandshakeFlags

理论齐备，打开 `lab/e2e/e2e_test.go` 的第二个测试（它和 reference 逐字相同），完美链路上的三次握手应该干净利落。测试没用 `Link`，直接手动 `TakeSegments` / `Receive`，像个放慢一千倍的放映机：

```go
client := makePeer("10.0.0.1", 12345, "10.0.0.2", 80, 42, 100, capacity)
server := makePeer("10.0.0.2", 80, "0.0.0.0", 0, 137, 100, capacity)
```

两端 ISN 分别是 42 和 137，RTO 都是 100ms。

**第一幕**：`client.Write([]byte("hi"))` —— Write 驱动 Push，客户端发出第一个段。断言：恰好一个段，且 SYN 置位。

**第二幕**：把段喂给 `server.Receive(...)`，服务端先学到对端、接收方收下 SYN、发送方产出自己的 SYN、`collect` 捎上 ACK=43。断言：服务端恰好回一个段，`SYN` 和 `AcknoSet` 同真，且 `Ackno == Wrap32(42).Add(1)` = 43。

**第三幕**：把 SYN-ACK 喂回 `client.Receive(...)`：客户端的发送方销掉 SYN 的账，接收方记下「对方下一个期望 138」。断言：客户端接下来发的段必须带 ACK。

我用 §5 的方法把三步真实打印了出来（TCPSegment.String() 的功劳）：

```text
第1步 client->server: tcp 12345 -> 80 seq=42 SYN (0 bytes payload, win 65535)
第2步 server->client: tcp 80 -> 12345 seq=137 SYN ACK=43 (0 bytes payload, win 65535)
第3步 client->server: tcp 12345 -> 80 seq=43 ACK=138 (2 bytes payload, win 65535)
```

![三次握手时序（真实序号）](../../figures/out/w7d3_handshake.png)

注意第三步的一个细节：客户端那个段**捎带了 2 字节载荷**——正是 `Write` 进去的 `"hi"`！SYN-ACK 确认了客户端的 SYN，窗口大开，`Receive` 里的 ③（`sender.Push`）顺手把待命的数据发了出去，确认号 `ACK=138` 也捎在里面。握手第三 ACK 和数据同车抵达，一个往返都没浪费。

> 💡 **你可能会问：如果客户端 Write 之前没数据呢？**
>
> 那第三步就是 §3.3 规则 ④ 补发的**纯 ACK**：`seq=43 ACK=138 (0 bytes payload)`。我也验证过这个变体——把 `Write(nil)` 换成只触发 SYN，第三步就是个干干净净的空 ACK。教科书上的握手图画的正是这种。

## 3.6 动手练习

1. **必做**：跑绿握手测试（lab 版，用你自己的组件）：

   ```bash
   go test ./lab/e2e/ -run TestTCPHandshakeFlags -v
   ```

2. **必做**：写个 `.scratch` 程序复刻 §3.5 的三步打印（组装两个 `sim.Peer`，手动 `TakeSegments`/`Receive`，打印每个段的 `String()`）。先 `Write([]byte("hi"))` 看捎带数据的第三 ACK，再改成「只握手不带数据」看纯 ACK 变体。
3. （挑战）在第三幕后继续：把客户端的数据段喂给服务端，打印服务端回的段——你应该看到一个 §3.3 那样的纯 ACK（ack=48，窗口 65531）。然后解释：为什么这个纯 ACK 的 `seq` 是 138 而不是 139？（提示：纯 ACK 不占序号，`seq` 字段填的是发送方「下一个要用的序号」。）

## 参考答案

- `sim/peer.go`：全部胶水的源码，注释写得很细；
- `reference/e2e/e2e_test.go` 的 `TestTCPHandshakeFlags`：三幕的标准断言；
- 第 3 题：纯 ACK 的 `Seqno` 来自发送方的 `MakeEmptyMessage`——它填的是 nextAbs 对应的线上序号（服务端 ISN 137 + SYN 占 1 = 138），纯 ACK 本身不消耗序号，所以不是 139。

---

## 3.7 本章小结

- ✅ `Peer` = 两条字节流 + 你的 Sender/Receiver + 一个 outbox；`Write`/`Close` 只搬数据加摇铃，切段决策全在你的 `Push` 里。
- ✅ 收到占序号的段必须回确认：能捎带就捎带（数据段里带 ACK），捎不了就补纯 ACK（`MakeEmptyMessage`）。
- ✅ SYN-ACK 没有专门代码：`collect` 每段必装 `receiver.Send()` 的确认号，两台状态机各走一步，合影即成。
- ✅ 服务端模式：`RemotePort == 0` 表示对端未知，从第一个段学习；学会之前 `collect` 发不出任何东西。

握手干净利落，是因为链路完美。明天上强度：给链路加 10ms 时延和 5% 丢包，传 48KB 随机数据——你 Week 4 写的重传机制，要第一次真的救火了。

👉 **[第 28 章（Day 4）：丢包链路上的 48KB——e2e 测试解读](./04-Day4-丢包链路上的48KB-e2e测试解读.md)**
