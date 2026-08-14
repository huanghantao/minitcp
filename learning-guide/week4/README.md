# Week 4：可靠性的另一半——TCPSender

> 本周你将：
> - 实现 TCP 的发送方 `Sender`：把字节流切成段、按窗口限速发出去；
> - 掌握全书最重要的公式：**还能发 = ackAbs + window − nextAbs**；
> - 搞懂 SYN/FIN 为什么「各占一个序号」，以及 FIN 为什么会被窗口卡住；
> - 给发送方装上重传定时器：RTO、指数退避、零窗口探测；
> - 先跑 `make exp02` 看真实内核在丢包链路上的 `retrans` 和 `cwnd`，再亲手写出我们自己的版本；
> - 把 `go test ./lab/tcp/ -run TestSend` 从红跑到绿。

---

## 上周我们做到了哪

Week 3 结束时，你的 `TCPReceiver` 已经能稳稳接住乱序到达的段：用 `Wrap32` 把线上序号翻译成绝对序号，交给重组器拼回字节流，再回报「确认号 + 接收窗口」。那是可靠性的**一半**——接收方这一侧。

但接收方再能干，也只是被动地「收」和「报」。如果段在路上丢了，接收方除了干等什么也做不了。**真正为丢包负责的是发送方**：它得记住自己发过什么、对方确认到哪了、等了多久，等不下去就重发。这就是本周的主角 `TCPSender`。

打个比方：Week 3 你造的是一个认真负责的**收件人**（收到包裹就登记、回执）；Week 4 要造的是一个负责到底的**寄件人**（每寄出一个包裹都留底单，超时没收到回执就重新寄一份）。

## 为什么这是全书最难的一周

接收方的世界是「别人给什么我处理什么」，状态少、分支少。发送方的世界要同时 juggling 五件事：

1. **窗口**：对方说还能收多少，我就最多发多少（SYN/FIN 也要占名额）；
2. **在途段**：发出去还没被确认的段要排队留底，确认到了才销账；
3. **定时器**：有在途段就得计时，超时就重传，连续超时要退避；
4. **关闭**：流写完了要发 FIN，FIN 也要被确认、也要重传；
5. **边角**：不可能的确认、陈旧的确认、零窗口……每个都是坑。

所以本周节奏放慢：Day 1 先把「还能发多少」这一个公式吃透，Day 2 只看定时器和重传，Day 3 才进代码，Day 4 专门收拾边角情景。

## 本周地图

| 章节 | 内容 | 动手量 |
|---|---|---|
| Day 1 | 滑动窗口：`ackAbs + window − nextAbs`；SYN/FIN 占窗口空间；`MaxPayloadSize` 切段 | 手算三个窗口场景 |
| Day 2 | 超时重传：先跑 `make exp02` 看内核的 `retrans/cwnd`，再学 RTO 与指数退避 | 跑实验 + 读测试 |
| Day 3 | 代码实战：实现 `lab/tcp/sender.go` 的 `Push/Receive/Tick/MakeEmptyMessage` | 跑绿 TestSend 大部分测试 |
| Day 4 | 零窗口探测（按 1 试探、不退避）；不可能/陈旧/重复确认 | 跑绿全部 TestSend |

## 战场预览

你要填的文件是 `lab/tcp/sender.go`（API 签名）：

```go
func NewSender(input *stream.ByteStream, isn Wrap32, initialRTOMs uint64) *Sender
func (s *Sender) Input() *stream.ByteStream
func (s *Sender) Push(transmit func(wire.SenderMessage))
func (s *Sender) Receive(msg wire.ReceiverMessage)
func (s *Sender) Tick(ms uint64, transmit func(wire.SenderMessage))
func (s *Sender) MakeEmptyMessage() wire.SenderMessage
func (s *Sender) SequenceNumbersInFlight() uint64
func (s *Sender) ConsecutiveRetransmissions() uint64
```

有一个好消息：重传定时器**不用你写**——`lab/tcp/timer.go` 里的 `RetransmissionTimer` 是课程提供的现成组件（`Start/Stop/Tick/Expired/Reset/DoubleRTO/RestoreRTO`），你只要学会在正确的时机调它。难的不是工具，是**时机**。

验收命令（本周最后一天要全绿）：

```bash
go test ./lab/tcp/ -run TestSend
```

👉 **[第 13 章（Day 1）：滑动窗口——现在还能发多少](./01-Day1-滑动窗口-现在还能发多少.md)**
