# 第 11 章（Day 3）：代码实战——TCPReceiver

> 本章你将：
> - 把前两天的概念和 `Wrap32` 装配成真正的 TCP 接收方：`lab/tcp/receiver.go`；
> - 走通核心换算流水线：线上序号 → 绝对序号 → 流内下标 → 交给重组器；
> - 处理三个特殊情况：RST、SYN 之前的段、SYN 捎带数据；
> - 把 `go test ./lab/tcp/ -run TestRecv` 的连接建立、传输、乱序几组测试跑绿。

---

## 11.1 Receiver 要回答的三个问题

打开 `lab/tcp/receiver.go`，Receiver 的角色一句话就能说完：**它是「翻译官 + 调度员」**——把对方发来的 `SenderMessage` 翻译成重组器能吃的「流内下标」，并持续向对方汇报状态。

细拆成三个问题（也是 reference 注释里的官方版本）：

1. **这个段里的字节属于字节流的哪个位置？**——序号 → 流内下标（今天的主角）；
2. **我已经连续收到了哪里？**——确认号 ackno（明天 Day 4）；
3. **我还愿意再收多少？**——接收窗口 window（明天 Day 4）。

结构上，Receiver 只是重组器外面的一层薄壳：

```go
type Receiver struct {
	ra *reassembler.Reassembler
	// TODO: 添加你需要的字段（对方的初始序号 isn、是否已收到 SYN……）
}
```

你只需要再补两个字段：对方的 `isn`（Wrap32 类型）和一个「是否已收到 SYN」的布尔标志。为什么需要后者？因为没收到 SYN 就不知道 isn，不知道 isn 就没法做任何序号换算——**SYN 之前的段一律没有意义**。

## 11.2 核心换算：一个段到达时发生什么

`Receive` 的主线逻辑，就是把 Day 1 的换算流水线写成代码。假设已经收到了 SYN（isn 已知），来了一个不带 SYN 的数据段：

```
线上序号 msg.Seqno
  │
  │  Unwrap(isn, checkpoint)      ← checkpoint = 下一个期望字节的绝对序号
  ▼
绝对序号 absSeq
  │
  │  − 1（绝对序号 0 被 SYN 占了）
  ▼
流内下标 streamIndex
  │
  ▼
ra.Insert(streamIndex, msg.Payload, msg.FIN)
```

**checkpoint 取什么？** Day 2 说过，Unwrap 的正确性全靠 checkpoint 给得好。接收方手里最靠谱的参考点是「下一个期望字节的绝对序号」——重组器已经把 pushed 个字节连续写进了输出流，下一个期望的就是下标 pushed，对应绝对序号 **pushed + 1**（SYN 占了一个号）：

```go
checkpoint := r.ra.Output().BytesPushed() + 1
absSeq := Wrap32(msg.Seqno).Unwrap(r.isn, checkpoint)
streamIndex := absSeq - 1
r.ra.Insert(streamIndex, msg.Payload, msg.FIN)
```

> 💡 **你可能会问：为什么「下一个期望字节的绝对序号」是好 checkpoint？**
>
> 因为正常到达的段，第一个序号就在它附近（完全命中 = 正好是期望的段；超前 = 乱序到了未来的段；落后 = 重复/重传的段）。三种情况离 checkpoint 都远小于 2³¹，「取最近」必然选对。这正是 Day 2 挑战题的结论在干活。

**SYN 段要特殊处理一步**：如果段带 SYN，那么 `msg.Seqno` 指向的是 SYN 本身（绝对序号 0），而**载荷的第一个字节在它后面一位**。所以带 SYN 时 `streamIndex` 要再加 1。把两种情况合写：

```go
streamIndex := absSeq
if msg.SYN {
	streamIndex++
}
streamIndex-- // 绝对序号 0 是 SYN，流内下标从 0 开始
```

带 SYN 时：absSeq=0 → +1 → −1 = 0，载荷从流的开头放，✓；不带时：absSeq−1，✓。

## 11.3 三个特殊情况

换算主线之外，`Receive` 还要处理三种边角，全部能在测试里找到对应：

**① RST：流出错，立即中止。** 收到 RST 段，给输出流标记错误，然后直接返回：

```go
if msg.RST {
	r.ra.Output().SetError()
	return
}
```

（对应 `TestRecvRST`。应用层之后读这条流时，会通过 `HasError()` 感知到「连接被掐了」。）

**② SYN 之前的段：忽略。** 还没收到 SYN 时 isn 未知，任何段都无法换算，直接丢弃：

```go
if !r.haveISN {
	return
}
```

（对应 `TestRecvSegmentBeforeSYNIgnored`：先发 "hello" 被吞掉，流里一个字节都没有。）

**③ 收到 SYN：记下 isn。** SYN 段的 seqno 就是对方的 ISN：

```go
if msg.SYN {
	r.isn = Wrap32(msg.Seqno)
	r.haveISN = true
}
```

注意顺序：记完 isn 之后**不要返回**——SYN 段是可以捎带数据的（`TestRecvSYNWithPayload`：SYN 段里装着 "Hello, CS144!"），要继续走换算主线把载荷交给重组器。

> ⚠️ **常见坑：三个判断的顺序。** RST 最优先（任何状态下收到 RST 都要报错）；然后处理 SYN（记 isn）；然后拦截「还没 SYN」的段；最后才换算。顺序错了，`TestRecvRST` 或 `TestRecvSegmentBeforeSYNIgnored` 就会红。

## 11.4 先把 Send 写成「能编译的桩」

今天先不实现 `Send` 的确认号逻辑（那是 Day 4 的主菜），但为了编译通过和跑 `Receive` 相关测试，可以先写个桩：

```go
func (r *Receiver) Send() wire.ReceiverMessage {
	return wire.ReceiverMessage{} // Day 4 填肉
}
```

> 📌 **注意**：`TestRecvConnect` 里有一句 `expectNoAck()`（SYN 之前）紧跟 `expectAck(1)`（SYN 之后）——它同时考察 `Receive` 和 `Send`。所以实际上今天就得把 `Send` 的「SYN 前 AcknoSet=false」这条顺手做对：只有 `haveISN` 为真时才设置确认号。完整的确认号公式明天讲。

## 11.5 测试情景剧：逐幕看 Receive

跑起来：

```bash
go test ./lab/tcp/ -run TestRecv -v
```

`lab/tcp/receiver_test.go` 里 10 个测试，今天我们聚焦前一半，把它们当情景剧逐幕读（测试辅助函数 `arrive(off, data, syn, fin)` 里的 off 是相对 ISN 的偏移，off=0 即 ISN 本身）：

- **TestRecvConnect**：`arrive(0, "", true, false)`——一个纯 SYN。之后确认号应为 ISN+1（SYN 占了 0 号，下一个想要的是绝对序号 1）。
- **TestRecvSegmentBeforeSYNIgnored**：先发数据再发 SYN。数据段被忽略，流是空的；SYN 之后一切正常。
- **TestRecvSYNWithPayload**：ISN=0，SYN 段捎带 13 字节。确认号 = 1 + 13 = **14**（1 个 SYN + 13 个字节），流里读出 "Hello, CS144!"。
- **TestRecvTransmit**：SYN 之后，`arrive(1, "abc")` → ack 变 4；`arrive(4, "defg")` → ack 变 8。注意 arrive 的 off 从 1 开始——数据第一个字节的绝对序号是 1（SYN 占了 0），和你 Day 1 的手算完全对上。
- **TestRecvReorder**：先收到 off=4 的 "efgh"（中间有个洞），确认号**停在洞口**（还是 1）；补上 off=1 的 "bcd" 后，确认号一步跳到 8，流里读出 "bcdefgh"。——这就是 Week 2 重组器的空洞逻辑在 TCP 层面的样子。

后一半（窗口、关闭、RST）明天连确认号公式一起讲。

## 11.6 动手练习

1. **必做**：实现 `lab/tcp/receiver.go` 的 `Receive`（以及让测试编译通过的 `Send` 桩），跑 `go test ./lab/tcp/ -run 'TestRecvConnect|TestRecvSegmentBeforeSYNIgnored|TestRecvSYNWithPayload|TestRecvTransmit|TestRecvReorder'` 到全绿。
2. **必做（手算）**：`TestRecvTransmit` 里 ISN=100，第二个段 `arrive(4, "defg", false, false)` 的实际线上 seqno 是多少？它携带的 4 个字节的流内下标分别是几？（不许看代码，用 Day 1 的流水线算，再用测试验证。）
3. 用 `-run TestRecv -v` 观察每个测试的通过情况，把还红的测试名记下来，明天逐个击破。
4. （挑战）思考：如果攻击者往你的连接里注入一个伪造的 RST 段，会发生什么？真实 TCP 靠什么缓解这个问题？（提示：RST 段的序号也要落在接收窗口内才会被采信。）

## 参考答案

`reference/tcp/receiver.go` 的 `Receive` 一共不到 30 行。卡住时先对照 11.2 的流水线图检查：checkpoint 是不是 `BytesPushed()+1`？SYN 段的 `streamIndex` 加 1 了吗？

第 2 题：seqno = 100 + 4 = 104；绝对序号 4，流内下标 = 3，四个字节占下标 3、4、5、6（即紧跟在 "abc" 后面，✓ 与测试里 `readAll("defg")` 衔接一致）。

---

## 11.7 本章小结

- ✅ Receiver = 重组器外的一层壳，多了两个字段：`isn` 和「是否已收 SYN」。
- ✅ 换算流水线：`Unwrap(isn, BytesPushed()+1)` → 绝对序号 → 减 1（SYN 占位）→ `Insert`。
- ✅ 三个特殊情况的顺序：RST 报错 → SYN 记 isn → 没 SYN 就忽略 → 正常换算。
- ✅ 乱序到达时确认号停在洞口——重组器的空洞逻辑透过确认号暴露给了对方。

接收方已经能「收」了，但它现在还是个哑巴——对方完全不知道你收到了什么、还能收多少。明天 Day 4，给接收方装上「心跳」：确认号和接收窗口。

👉 **[第 12 章（Day 4）：确认号与窗口——接收方的心跳](./04-Day4-确认号与窗口-接收方的心跳.md)**
