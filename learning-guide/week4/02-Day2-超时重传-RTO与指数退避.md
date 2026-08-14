# 第 14 章（Day 2）：超时重传——RTO 与指数退避

> 本章你将：
> - 跑（或读）`make exp02`，亲眼看真实 Linux 内核在「100ms 延迟 + 5% 丢包」下的 `retrans` 和 `cwnd`；
> - 搞懂重传定时器的语义：什么时候启动、什么时候停、超时了做什么；
> - 掌握两条铁律：**只重传最早的未确认段**、**新确认让 RTO 恢复初始值**；
> - 理解指数退避：连续超时为什么要把等待时间翻倍。

---

## 2.1 先看看真实世界：make exp02

在写我们自己的定时器之前，先花几分钟看看身经百战的 Linux 内核面对丢包时是什么样子。`experiments/exp02-netem-loss/run.sh` 用 `tc netem` 在两台容器之间注入「100ms 延迟 + 5% 丢包」，然后传数据、用 `ss -ti` 偷看内核 TCP 连接的内部状态。

```bash
make exp02    # 等价于 bash experiments/exp02-netem-loss/run.sh
```

（需要 Docker。跑不起来也没关系，下面是我真实跑出来的输出节选，读它一样有收获。）

**基线（完美链路）**：ping 的 RTT 只有 0.157ms，20MB 数据 1.2 秒传完：

```text
rtt min/avg/max/mdev = 0.134/0.157/0.185/0.021 ms
real    0m1.167s        # 传 20MB
```

**注入损伤后**：RTT 变成约 100ms，2MB 传了大约 24 秒——吞吐从「20MB/秒」跌到「不到 0.1MB/秒」，差了**两百多倍**。传输途中 `ss -ti` 拍到的连接状态（节选）：

```text
ESTAB  ...  cubic rto:305 rtt:104.004/1.101 mss:1448 ... cwnd:4 ssthresh:3
       bytes_sent:535640 bytes_retrans:47784 bytes_acked:482065
       ... unacked:4 retrans:0/33 ...
```

盯住这几个字段，它们就是本周和 Week 7 要亲手实现的东西：

| 字段 | 含义 | 本周对应的我们 |
|---|---|---|
| `rtt:104.004` | 实测往返时间 104ms（正是 netem 注入的 100ms） | 我们先用固定的初始 RTO |
| `rto:305` | 当前重传超时时间 ≈ 3 倍 RTT | 我们的 `RetransmissionTimer` |
| `retrans:0/33` | 此刻正在重传 0 段 / 累计重传过 33 段 | `ConsecutiveRetransmissions()` 的亲戚 |
| `bytes_retrans:47784` | 重传了 4.7 万字节（总发送 53 万，**近 9% 是重发的**） | 明天你的 `Tick` 干的事 |
| `unacked:4` | 4 个段在途等确认 | 我们的未确认队列 |
| `cwnd:4` | 拥塞窗口被丢包打到只剩 4 个段 | **本周不做**（Week 8 小结会提） |

> 📌 **划重点：** `retrans:0/33` 证明了一件事——**真实 TCP 的可靠性就是靠「重传」两个字硬扛出来的**。5% 丢包不是小概率事件，是一次传输里反复发生、每次都被定时器救回来的日常。今天你要写的机制，和内核里跑的是同一套思想。

## 2.2 重传定时器：什么时候响、响了干什么

发送方的可靠性循环可以总结成一句话：**发一个段，等它的确认；等太久没等到，就当它丢了，重发。**「等太久」的裁判就是重传定时器，等待时限叫 **RTO**（Retransmission Timeout，重传超时时间）。

课程已经提供了现成组件 `lab/tcp/timer.go` 的 `RetransmissionTimer`，你不用写它，但要精确地**驾驶**它。它的接口：

```go
func NewRetransmissionTimer(initialRTO uint64) *RetransmissionTimer
func (t *RetransmissionTimer) Start()           // 启动（或重启），累计清零
func (t *RetransmissionTimer) Stop()            // 停止，累计清零
func (t *RetransmissionTimer) Tick(ms uint64)   // 时间过去 ms 毫秒
func (t *RetransmissionTimer) Expired() bool    // 累计达到当前 RTO 了吗
func (t *RetransmissionTimer) Reset()           // 累计清零（RTO 不变）
func (t *RetransmissionTimer) DoubleRTO()       // RTO 翻倍 + 累计清零（指数退避）
func (t *RetransmissionTimer) RestoreRTO()      // RTO 恢复初始值 + 累计清零
```

驾驶规则（每一条都对应测试，错一条就红）：

1. **启动**：从「没有在途段」变成「有在途段」的那一刻（比如刚发出 SYN、刚发出第一个数据段），`Start()`。
2. **计时**：外部每隔一段时间调 `Sender.Tick(ms)`，你转交给定时器。
3. **超时**（`Expired()` 且还有在途段）：**只重传最早的未确认段**，连续重传计数 +1，然后 `DoubleRTO()`。
4. **新确认到达**：`RestoreRTO()`（RTO 回初始值）、连续重传清零；还有在途段就 `Reset()` 重新计时，没有就 `Stop()`。

> 💡 **你可能会问：Tick 为什么是外部喂进来的，而不是定时器自己跑？**
>
> 为了让一切可测试、可复现。真实内核里有硬件时钟中断，我们的 lab 里没有真时钟——测试想「快进 100ms」就调 `Tick(100)`，整个世界 deterministic。这也是为什么测试能写出「tick(rto-1) 不该有段，再 tick(1) 必须重传」这种精确断言。

## 2.3 为什么只重传「最早」的未确认段

假设你在途有 3 个段：序号区间 [1,6)、[6,11)、[11,16)。定时器响了，重传谁？

答案是**只重传 [1,6)**。两个理由：

- **丢包大概率丢的是最前面那个**。TCP 的确认是累积的（Week 3 讲过）：ackno 卡在 1 不动，说明对方连序号 1 都没见着——后面两个段到没到根本不知道，但最老的段肯定出了问题。
- **省带宽**。链路已经在丢包了（可能正拥塞），一口气把 3 个段全重发只会雪上加霜。重传一个、等一等、看 ackno 动不动，是更温和的策略。

对应测试 `TestSendRetxData`：发出 `"abcd"` 后 `tick(99)` 没动静，`tick(1)`（累计满 rto=100）就重传 `"abcd"`，且 `ConsecutiveRetransmissions()` 变成 1。

## 2.4 指数退避：连续失败就等更久

如果重传也丢了呢？死磕同一个 RTO 每隔 100ms 重发一次，就像有人在拥堵的高速路口每 5 秒按一次喇叭——除了添堵没用。**指数退避**（exponential backoff）说：每连续超时一次，RTO 翻倍：100 → 200 → 400 → 800……

![超时重传时间线：丢包、退避、最终确认](../../figures/out/w4d2_retx_timeline.png)

看图：第一次发出后丢包，等满 RTO=100ms 重传；又丢，这次要等 200ms 才再重传；第三次终于送达，确认回来——**RTO 立刻恢复初始值、连续重传清零**（注意：不是慢慢降回来，是一步到位）。

对照测试 `TestSendSYNAndRetransmit`（rto=500）把这张图翻译成代码断言：

```go
f.tick(rto - 1);    f.expectNoSegment()           // 499ms：还没超时
f.tick(1);          f.expectSegment(true, false, "", 0)  // 满 500ms：重传 SYN
f.tick(2*rto - 1);  f.expectNoSegment()           // RTO 已翻倍为 1000，999ms 不超时
f.tick(1);          f.expectSegment(true, false, "", 0)  // 满 1000ms：再重传
f.ack(1, testWindow)                              // 确认 SYN：RTO 恢复、计数清零
f.expectConsecRetx(0)
```

> 💡 **你可能会问：退避翻倍，等得越来越久，会不会「等死」在一条其实还活着的连接上？**
>
> 会有这个风险，所以有两个安全阀：一是任何新确认到达都立刻 `RestoreRTO()` 满血复活；二是连续重传不是无限次的——`MaxRetxAttempts = 8` 次之后应当放弃这条连接（明天 Day 3 细讲）。真实内核也一样，重传到一定次数就给应用报「连接超时」错误。

> ⚠️ **常见坑：** 超时重传后**不要再发新数据**。`Tick` 里只做一件事：重传最早的未确认段。新数据归 `Push` 管，重传归 `Tick` 管，两条路别串。另外注意 `Expired()` 为真但**没有在途段**时，什么都不做（定时器本该已停，这是防御）。

## 2.5 和内核输出对上

回到 2.1 的 `ss -ti` 输出，现在你能读懂更多了：

- `rto:305` vs `rtt:104`：内核的 RTO 也是「比 RTT 留足余量」，只是它动态测量 RTT，而我们课程版用固定初始值——思想一样，精度从简；
- `retrans:0/33`：累计 33 次重传，全是定时器（或快速重传，Week 8 会提）救回来的；
- 内核重传时同样做退避，同样只重传老段——你在 Day 3 写的每一行，都能在内核里找到对应。

## 2.6 动手练习

1. **必做**：跑 `make exp02`（或细读 2.1 的输出节选），回答：注入损伤后 `retrans` 累计是多少？`bytes_retrans / bytes_sent` 大约是百分之几？这个比例和 netem 注入的 5% 丢包是什么关系（提示：重传的段自己也可能再丢）？
2. **必做**：手算 `TestSendSYNAndRetransmit` 的完整时间线：rto=500，列出 t=0（发 SYN）、t=500、t=1500、t=3000 各发生了什么，RTO 各是多少。
3. **必做**：读 `lab/tcp/timer.go` 全文（只有 60 行），回答：`Stop()` 之后 `Expired()` 一定为假吗？`DoubleRTO()` 会不会顺手把累计时间清零？
4. （挑战）`TestSendRetxData` 最后几步：`ack(5, testWindow)` 之后 `tick(10*rto)`，为什么断言「不会再有任何段」？用「定时器什么时候 Stop」的规则解释。

## 参考答案

练习 2：t=0 发 SYN，定时器启动（RTO=500）；t=500 首次超时，重传 SYN，consecRetx=1，RTO→1000；t=500+1000=1500 第二次超时，重传 SYN，RTO→2000；t=1500+2000=3500 第三次超时（注意不是 3000），RTO→4000。这正是 `TestSendRetxGivesUpCounting` 用 `rto << i` 枚举的等比数列。

练习 3：`Stop()` 把 `active` 置假，`Expired()` 恒为假；`DoubleRTO()` 的注释写明「翻倍并清零累计时间」，看代码确认 `t.elapsed = 0`。

练习 4：确认 `"abcd"` 全部 4 字节后在途清零，规则 4 要求 `Stop()`；定时器停了，`Tick` 再多也不会 `Expired()`，自然无段。

---

## 2.7 本章小结

- ✅ 真实内核在 5% 丢包下靠重传硬扛：`retrans:0/33`、近 9% 字节是重发的——我们的定时器干的是同一桩事。
- ✅ 定时器四条驾驶规则：有在途就启动、超时重传**最早的**未确认段、连续超时 RTO 翻倍、新确认恢复初始值并按需重启/停止。
- ✅ `Tick` 只负责重传，`Push` 才发新数据，互不越界。
- ✅ `MaxRetxAttempts = 8`：连续重传有上限，超了就该放弃连接。

窗口（Day 1）+ 定时器（Day 2），理论齐了。明天进 `lab/tcp/sender.go` 真刀真枪写代码。

👉 **[第 15 章（Day 3）：代码实战——TCPSender](./03-Day3-代码实战-TCPSender.md)**
