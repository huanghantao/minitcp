# 第 15 章（Day 3）：代码实战——TCPSender

> 本章你将：
> - 逐方法实现 `lab/tcp/sender.go`：`Push` / `Receive` / `Tick` / `MakeEmptyMessage`；
> - 设计发送方的状态字段（SYN/FIN 发了吗、两个指针、窗口、未确认队列、在途数、连续重传数）；
> - 把 Day 1 的窗口公式和 Day 2 的定时器规则全部落成代码；
> - 跑 `go test ./lab/tcp/ -run TestSend`，先绿大部分，边角留给 Day 4。

---

## 3.1 打开战场

```bash
cd ~/codeDir/study/minitcp   # 你的仓库根目录
go test ./lab/tcp/ -run TestSend
```

现在应该是一片红（全是 `panic: TODO`）。打开 `lab/tcp/sender.go`，你要填的是这四个方法加两个小查询：

```go
func (s *Sender) Push(transmit func(wire.SenderMessage))
func (s *Sender) Receive(msg wire.ReceiverMessage)
func (s *Sender) Tick(ms uint64, transmit func(wire.SenderMessage))
func (s *Sender) MakeEmptyMessage() wire.SenderMessage
func (s *Sender) SequenceNumbersInFlight() uint64
func (s *Sender) ConsecutiveRetransmissions() uint64
```

> 💡 **你可能会问：`transmit func(...)` 这个参数是什么路数？为什么不直接 return 段？**
>
> 这是把「怎么发」的决定权留给调用方。Sender 只负责**决定要发什么**，每决定好一个段就调一次 `transmit` 交出去。测试里 `transmit` 就是「把段append 到一个切片里待查」；将来（Week 7）它会变成「塞进 TCP 段、交给网络接口发出去」。一个回调，两种世界都能用，还顺手支持了一次 `Push` 发多个段。

## 3.2 先设计状态：Sender 的脑子里装什么

`lab/tcp/sender.go` 里的 `Sender` 结构体现在只有 `input / isn / timer` 三个字段和一行 `// TODO: 添加你需要的其他字段`。对着 Day 1、Day 2 的规则，把这张购物清单补齐：

| 字段 | 类型建议 | 记住什么 |
|---|---|---|
| `synSent` / `finSent` | `bool` | SYN/FIN 各只发一次（重传不算「再发一次」，是重发同一个） |
| `nextAbs` | `uint64` | 下一个待分配的绝对序号（SYN 占 0，所以第一个数据字节是 1） |
| `ackAbs` | `uint64` | 对方已确认到的绝对序号 |
| `window` | `uint16` | 对方通告的最新窗口 |
| 未确认队列 | 切片，元素 = `{msg wire.SenderMessage, absSeq uint64}` | 已发未确认的段，按序号升序 |
| `inFlight` | `uint64` | 在途序号总数（= 队列里各段 `SeqLen()` 之和） |
| `consecRetx` | `uint64` | 连续重传次数 |

还有一个初始值的坑，注释里写明白了：

> 📌 **划重点：** `NewSender` 时**窗口初始化为 1**——还没收到任何通告时，只允许发出 SYN 这一个序号（Day 1 的第 0 步手算过）。别忘了，否则 `TestSendZeroWindowProbing` 的第一步「SYN 占满初始窗口 1，数据发不出」就过不了。

## 3.3 Push：能发多少发多少

`Push` 的结构（伪码，注释在 lab 里也有）：

```
1. 如果 SYN 还没发：发一个纯 SYN 段（Seqno = isn，SYN=true），登记在途；
2. 窗口为 0 按 1 处理（明天的零窗口探测，今天先把这行写上）；
3. 循环：当 ackAbs + window > nextAbs 时——
     room = ackAbs + window - nextAbs
     n    = min(room, MaxPayloadSize)
     payload = input.Read(min(n, input.BytesBuffered()))
     如果流已关闭、数据读尽、且 len(payload)+1 <= room：给这个段带上 FIN
     如果 payload 为空且没带 FIN：break（没东西可发）
     发出并登记
```

每一行都对应一条规则，挑三个最容易翻车的讲：

**① FIN 的判断时机。** FIN 不是单独一轮循环发的，而是在**装数据段的时候顺手判断**「这能不能是最后一个段」。条件四个缺一不可：没发过 FIN、流已关闭（`input.IsClosed()`）、数据已读尽（`input.BytesBuffered() == 0`）、窗口容得下（`len(payload)+1 <= room`）。这就是为什么 win=7 发 7 字节后 FIN 出不去——`7+1 > 0`，条件四挂了。

**② 空 payload 且没 FIN 就 break。** 流里没数据、窗口开着，不该发空段（空段不占序号，发了也没人确认，纯浪费）。`TestSendRespectsWindow` 的第一步就在考这个：窗口开了但流是空的，`expectNoSegment()`。

**③ 登记在途 = 三件事。** `nextAbs += SeqLen()`、`inFlight += SeqLen()`、段副本入队；然后**如果这是从「无在途」到「有在途」的第一个段**（发之前 inFlight 是 0），`timer.Start()`。建议写一个内部小函数 `send(msg, transmit)` 统一干这套，Push 和明天的代码都受益。

## 3.4 Receive：只更新状态，不发段

> ⚠️ **常见坑：** `Receive` 收到窗口打开的通告后，**不要自己发数据**！注释写明：「它只更新状态，不发段；窗口打开后要再次调用 Push 才会继续发数据。」测试 fixture 里的 `ack()` 辅助函数正是 `Receive` 之后紧跟一次 `Push`。你在 `Receive` 里多发段，时序就全乱了。

`Receive` 的处理顺序（顺序本身就是考点）：

```
1. msg.RST 置位      → input.SetError()，返回；
2. 窗口总是更新      → s.window = msg.WindowSize（哪怕下面的确认号是垃圾）；
3. msg.AcknoSet 为假 → 返回（对方还没 SYN，无从确认）；
4. ackAbs = msg.Ackno 按 isn、以 nextAbs 为 checkpoint Unwrap 成绝对序号；
5. ackAbs > nextAbs  → 「不可能的确认」，忽略（但窗口已在第 2 步更新）；
6. ackAbs <= s.ackAbs → 重复/陈旧确认，忽略（同上）；
7. 走到这里才是「新确认」：
   - s.ackAbs = ackAbs；
   - 从头扫未确认队列，整段被确认（段末序号 ≤ ackAbs）就出队、inFlight 减去它；
   - timer.RestoreRTO()、consecRetx = 0；
   - inFlight == 0 → timer.Stop()，否则 timer.Reset()。
```

第 4 步用的是 Week 3 的 `Unwrap`——`Unwrap(isn, checkpoint)` 里 checkpoint 传 `nextAbs`，因为确认号对应的绝对序号一定在「已发出的最大序号」附近。

第 5、6 步是 Day 4 情景剧的主角，今天先记住一个反直觉的点：**不可能的确认（ackAbs > nextAbs）只是忽略，不是错误**——`TestSendImpossibleAckIgnored` 明确要求忽略之后 `Input().HasError()` 仍为 false，在途数不变。网络里什么都可能发生，发送方要皮实。

> 📌 **划重点：** 第 7 步销账的粒度是「整段」。队列头的段 `absSeq + SeqLen() <= ackAbs` 才出队。只确认段内前几个字节？整段留下（`TestSendPartialAckKeepsSegmentInFlight`）。队列**按序号升序**，所以从头部一个个看就行，遇到第一个没被完全确认的就停。

## 3.5 Tick 与 MakeEmptyMessage

`Tick` 是四个方法里最短的，规则在 Day 2 背过了：

```
timer.Tick(ms)
如果 timer.Expired() 且未确认队列非空：
    transmit(队列头的段)        // 只重传最早的
    consecRetx++
    如果 window > 0：timer.DoubleRTO()
    否则：           timer.Reset()   // 零窗口探测不退避，明天细讲
```

`MakeEmptyMessage` 生成一个不占序号的空段（Week 7 拼完整连接时，接收方用它做纯 ACK 的载体）：

```
Seqno = Wrap(nextAbs, isn)   // 注意：用 nextAbs，不是 ackAbs
RST   = input.HasError()      // 流出过错的标记
```

`SequenceNumbersInFlight()` 和 `ConsecutiveRetransmissions()` 就是返回对应字段——但它们不是摆设，测试全程用这两个方法窥探你的内部状态。

## 3.6 MaxRetxAttempts：重传不是无限责任

`MaxRetxAttempts = 8` 的语义：**连续**重传超过 8 次，这条连接基本没救了，上层应当放弃它。注意两件事：

- 计数器是 `consecRetx`，而**放弃与否的决策不在 Sender 内部**——Sender 只负责如实计数（`ConsecutiveRetransmissions()`），将来由连接管理代码（Week 7/8）读这个值决定断不断。所以你的 `Tick` 里**不要**加「超过 8 次就不重传」之类的逻辑。
- `TestSendRetxGivesUpCounting` 就是验证「计数会老实超过上限」：它连续触发 10 次超时重传，断言 `ConsecutiveRetransmissions() > MaxRetxAttempts`。每次重传 RTO 按 `rto << i` 翻倍——这个测试顺便把指数退避的等比数列也考了。

## 3.7 从红到绿：建议的攻坚顺序

18 个 `TestSend*` 测试一次全绿不现实，按这个顺序推进（每一档跑 `go test ./lab/tcp/ -run <名字> -v`）：

1. `TestSendSYNAndRetransmit` —— SYN + 定时器 + 退避，地基中的地基；
2. `TestSendRespectsWindow`、`TestSendConsecutiveWithinWindow` —— 窗口公式；
3. `TestSendSplitsByMaxPayload` —— 切段；
4. `TestSendRetxData`、`TestSendRetxGivesUpCounting` —— 重传与计数；
5. `TestSendCloseWithData`、`TestSendFINRetransmit` —— FIN 的发送与重传；
6. 全量：`go test ./lab/tcp/ -run TestSend`。

> 💡 **卡住了怎么办：** 测试失败信息会打出「发出的段 (syn, fin, payload, seqno) vs 期望」。先**手算**那个场景（Day 1 的方法），算出期望值，再看你的代码哪一步偏了。发送方 bug 九成是：窗口公式里把 `nextAbs` 当成了窗口起点、FIN 条件漏了「数据读尽」、确认后忘了 `RestoreRTO`。

## 3.8 动手练习

1. **必做**：实现全部六个方法，按 3.7 的顺序把测试一档档跑绿。
2. **必做**：实现完后，给自己出个题：在 `TestSendWindowShrinks` 里，`ack(2, 8)` 只确认了 `"123"` 段的第 1 个字节，为什么下一个发出的段是 `"4567"` 而不是从 `"234567"` 重发？用「销账粒度」解释，并指出你代码里对应的那几行。
3. （挑战）故意把 `Receive` 第 2 步「窗口总是更新」挪到「确认号校验通过之后」，跑测试，看哪个测试红了？（提示：Day 1 手算题 2 的剧情。）理解了这个测试在守护什么，再把代码改回来。

## 参考答案

实现提示都嵌在正文里了。完整答案在 `reference/tcp/sender.go`（约 190 行，含注释）。卡住 20 分钟以上再看，**只看卡住的那个方法**，合上重写。

练习 2：确认号 2 只越过了 `"123"` 段的第一个字节，段末序号 4 没被越过，整段留在队列里；但**数据本身不需要重发**——窗口公式只管「还没分配序号的字节」，`nextAbs = 4` 之后流里剩 `"4567"`，room = 2+8−4 = 6，所以新段是 `"4567"`。已发未确认的 `"123"` 靠未确认队列留底，超时才会重传。

练习 3：`TestSendFINSentWhenWindowWidensWithoutNewAck` 会红——它用「陈旧确认号 + 更大窗口」让 FIN 得以发出，窗口若在确认号校验后才更新，room 算出来就是旧窗口，FIN 发不出。

---

## 3.9 本章小结

- ✅ 状态字段：两个指针 + 窗口 + SYN/FIN 标志 + 未确认队列 + 在途数 + 连续重传数；窗口初始为 1。
- ✅ `Push`：先发 SYN；按 `ackAbs + window − nextAbs` 循环切段；FIN 捎在「最后一个数据段」上且要窗口容得下。
- ✅ `Receive`：RST → 窗口总是更新 → 确认号三级校验（不可能/陈旧忽略）→ 新确认销账、恢复 RTO、重启或停止定时器。
- ✅ `Tick`：超时只重传队头段；window > 0 才 `DoubleRTO()`。
- ✅ `MaxRetxAttempts = 8`：Sender 只计数，放弃与否是上层的事。

今天你可能还剩几个红测试——`TestSendZeroWindowProbing`、三个 ack 边角测试。别急，它们每一个背后都是一个真实网络里的经典故障场景，明天一个个当情景剧看。

👉 **[第 16 章（Day 4）：零窗口探测与那些边角](./04-Day4-零窗口探测与那些边角.md)**
