# 第 19 章（Day 3）：代码实战——NetworkInterface

> 本章你将：
> - 打开 `lab/netif/netif.go`，逐个实现 `SendDatagram / RecvFrame / Tick / DrainReceived`；
> - 设计两个核心数据结构：**ARP 缓存**（带过期时刻的地址簿）和**等待队列**（按下一跳分组的待发数据报）；
> - 把 Day 2 的协议流程翻译成两棵决策树：发送时怎么走、收帧时怎么走；
> - 亲手把 `go test ./lab/netif/` 的 6 个测试从红跑到绿。

---

## 3.1 战场全景

先打开 `lab/netif/netif.go`，读一遍文件头的注释——它把组件的职责说得明明白白：

```text
往外发：拿到 IP 数据报和下一跳 IP，查 ARP 缓存得到 MAC，包成以太网帧发出；
        不知道 MAC 就先广播 ARP 请求、把数据报排队（5 秒内不重复询问）。
往里收：收到以太网帧，是 IPv4 就交给上层队列，是 ARP 就学习映射/应答请求。
ARP 缓存 30 秒过期。
```

一个 `Interface` 就是一张网卡：**一个 MAC + 一个 IP + 一个出口**。出口由课程提供——`OutputPort` 接口只有一个方法：

```go
type OutputPort interface {
	Transmit(sender *Interface, frame wire.EthernetFrame)
}
```

你造好帧，调 `i.port.Transmit(i, frame)` 就算「发到线上了」。测试里它是一个收集帧的假端口（`fakePort`），实验里它连着共享网段模拟器——你不需要关心，**你的职责到 Transmit 为止**。

还有一条贯穿全课的设计约定，注释里专门强调了：

> 📌 **划重点：时间由外部驱动。** `Interface` 内部**不读真实时钟**，所有「过了多久」都靠 `Tick(ms)` 推进一个 `now` 计数器。这样测试是确定性的——想模拟「过了 31 秒」，直接 `Tick(31000)`，不用真等。Week 4 的重传定时器也是同一个套路。

## 3.2 两个数据结构：先设计，再写码

`Interface` 的空壳里只有 `name / port / eth / ip` 四个字段，`TODO` 等着你补。动笔之前，先在纸上把状态设计出来。你需要四样东西：

**① ARP 缓存**：IP → (MAC, 过期时刻)。

```go
type arpEntry struct {
	eth    wire.EthernetAddress
	expiry uint64 // 过期时刻（= 学到时的 now + ARPEntryTTLms）
}
arpCache map[wire.IPv4Address]arpEntry
```

为什么存「过期时刻」而不是「剩余时间」？因为 `Tick` 每推进一步，所有「剩余时间」都得跟着减——用绝对时刻，比较时一次减法都不用。

**② 等待队列**：按下一跳 IP 分组的待发数据报 + 该目标的 ARP 计时状态。

```go
type pendingQueue struct {
	datagrams   []wire.IPv4Datagram
	lastARP     uint64 // 上次对这个目标发 ARP 请求的时刻
	arpInFlight bool   // 是否已发过 ARP 请求
}
waiting map[wire.IPv4Address]*pendingQueue
```

`map` 的 key 是下一跳 IP——Day 2 说过，5 秒重问是**按目标独立计时**的，所以状态必须按目标分开存。`lastARP` 和 `arpInFlight` 合起来回答「现在该不该再喊一嗓子」。

**③ 接收队列**：`received []wire.IPv4Datagram`，收到待上层取走的数据报。

**④ 当前时刻**：`now uint64`，只被 `Tick` 推进。

> 💡 **你可能会问：为什么不给等待队列设上限 / 不清理等不到应答的队列？**
>
> 课程简化：测试只关心「等到了立刻发」和「5 秒内不重问」这两件事。真实系统会给排队数据报设超时和上限（等不到就丢弃并通知上层），那是工程加固，本周不必做。

## 3.3 发送决策树：SendDatagram

```go
func (i *Interface) SendDatagram(d wire.IPv4Datagram, nextHop wire.IPv4Address)
```

照着 Day 2 的流程，决策只有两条路：

```text
查缓存：arpCache[nextHop] 存在且未过期（now < expiry）？
├─ 是 → 直接包帧发出（类型 0x0800，目的 MAC = 缓存的 MAC）
└─ 否 → 数据报追加到 waiting[nextHop] 的队列
        再判断：没问过，或距上次问已满 5 秒？
        ├─ 是 → 广播 ARP 请求，记下 lastARP = now
        └─ 否 → 忍着，什么都不发
```

两个容易写错的点：

- **缓存命中判断必须带过期检查**：`entry, ok := ...; ok && i.now < entry.expiry`。到点即算过期（Day 2 手算过：t=30000 整就该重新 ARP）；
- **5 秒判断的条件是「没问过 || 间隔 ≥ 5000」**，别写成 `>`（`TestPendingMappingLastsFiveSeconds` 里第二次重问发生在 5010ms，但语义边界在「≥」；我写参考实现验证过 t=5000 整就会重问）。

包帧和发 ARP 请求建议抽成私有helper，各三五行：

```go
// 包 IPv4 帧：Dst=下一跳MAC, Src=i.eth, Type=wire.EtherTypeIPv4, Payload=d.Serialize()
// 发 ARP 请求：Dst=wire.BroadcastEthernetAddress, Type=wire.EtherTypeARP,
//             消息里 SenderEthernet/SenderIP 填自己，TargetIP 填 nextHop，TargetEthernet 置零
```

## 3.4 收帧决策树：RecvFrame

```go
func (i *Interface) RecvFrame(f wire.EthernetFrame)
```

按顺序过三道筛子：

```text
第一道：目的 MAC 既不是我、也不是广播？→ 忽略（return）
第二道：看类型
├─ EtherTypeIPv4 → ParseIPv4Datagram，成功就追加到 received
└─ EtherTypeARP  → ParseARPMessage，失败或不 Supported 就忽略；
                   成功则：
                   ① learn(发送方IP, 发送方MAC)  ← 请求和应答都学！
                   ② 若是请求 且 TargetIP == 我的 IP
                      → 单播应答（目的 MAC = 发送方 MAC，不是广播！）
```

其中 `learn` 是本周的「题眼」，建议抽成独立方法：

```text
learn(ip, eth):
  1. arpCache[ip] = {eth, now + ARPEntryTTLms}
  2. 若 waiting[ip] 非空：把队列里每个数据报包帧发给 eth，然后删除该队列
```

第 2 步就是 Day 2 时序图里「学到映射 → 排队的数据报立刻发出」那一幕。忘了它，`TestTypicalARPWorkflow` 里 `expectIPv4Frame` 就等不到帧。

## 3.5 Tick 与 DrainReceived：两个「小动作」

```go
func (i *Interface) Tick(ms uint64) {
	// now += ms，然后扫一遍 arpCache，把 now >= expiry 的条目删掉
}

func (i *Interface) DrainReceived() []wire.IPv4Datagram {
	// 返回 received，并把内部队列清空（置 nil）
}
```

`Tick` 的清理用 `for ip, e := range i.arpCache`，`now >= e.expiry` 就 `delete`——Go 里 range 时 delete 是安全的。`DrainReceived` 的语义是「**取走**」：返回后内部队列必须清空，不然下次会重复取出旧数据报（⚠️ 常见坑：忘了置空）。

## 3.6 测试情景剧：6 个测试在考什么

`lab/netif/netif_test.go` 里的 6 个测试，正好覆盖 Day 2 讲过的全部语义。建议按这个顺序逐个攻克：

| 测试 | 在考什么 | 对应章节 |
|---|---|---|
| `TestTypicalARPWorkflow` | 全流程：未知 MAC→广播问→数据报排队；应答到→立刻发出；收到 IPv4 帧→入队可取；发给别人的帧→忽略 | 3.3 / 3.4 |
| `TestReplyToARPRequest` | 问别人 IP 的请求→不回复；问我的→**单播**应答 | 3.4 第②步 |
| `TestLearnFromARPRequest` | 从请求里学习映射：学完再发数据报**不再 ARP** | 3.4 第①步 |
| `TestPendingMappingLastsFiveSeconds` | 5 秒内不重问；满 5 秒重问 | 3.3 的 5 秒判断 |
| `TestActiveMappingLastsThirtySeconds` | 30 秒内直接用缓存；31 秒过期重问；新应答把排队数据报发到**新** MAC | 3.3 / 3.5 |
| `TestDifferentMappingsIndependent` | 多条映射各自独立过期、独立重问 | 3.2 的 map 设计 |

跑法：

```bash
go test ./lab/netif/                          # 全部
go test ./lab/netif/ -run TestTypicalARPWorkflow -v   # 先攻第一个
```

> ⚠️ **本周三大常见坑（每个都对应一个测试的失败方式）：**
>
> 1. **应答用了广播**：`sendARPReply` 的目的 MAC 必须填请求方的 MAC（`m.SenderEthernet`），填成 `BroadcastEthernetAddress` 会在 `TestReplyToARPRequest` 的逐字节比较中挂掉；
> 2. **学到映射后忘了冲刷等待队列**：`TestTypicalARPWorkflow` 里应答到达后期望立刻看到 IPv4 帧；
> 3. **5 秒计时写成全局的**：`lastARP` 若只存一份（不按下一跳分开），`TestDifferentMappingsIndependent` 最后两个 `expectARPRequest` 会对不上。

## 3.7 动手练习

1. **必做**：实现 `lab/netif/netif.go` 的全部 TODO，把 `go test ./lab/netif/` 跑绿。建议顺序：先 `Tick`/`DrainReceived`（最简单），再 `SendDatagram` 的缓存命中分支，再 ARP 请求/排队，最后 `RecvFrame`。
2. **必做**：跑绿后用 `-v` 再跑一遍，对照 3.6 的表格，说出每个测试的最后一幕分别在验证什么。
3. 思考一下：`SendDatagram` 里「缓存过期但条目还在」和「缓存里根本没有」两种情况，走的路径一样吗？（提示：一样——都进等待队列并按需 ARP。`Tick` 的清理只是打扫卫生，不是正确性的唯一依赖。）
4. （挑战）给你的实现加一个「免费 ARP」能力：新增一个方法，广播一条「sender=自己、target=自己」的请求（像 exp01 里容器开机那样自报家门）。想想它的四个地址字段分别填什么、邻居收到后会做什么（用 Day 2 的决策树推）。

## 参考答案

卡住 20 分钟以上，打开 `reference/netif/netif.go`。**只看你卡住的那个方法**，看懂后合上文件自己重写。

第 3 题：路径完全一样——`SendDatagram` 的缓存判断（`ok && now < expiry`）把「过期」视同「没有」，两者都会入队、按需 ARP。所以即使 `Tick` 从不清理，行为也正确，只是 map 里攒垃圾；清理是卫生，判断才是正确性。

第 4 题：SenderEthernet/SenderIP 和 TargetIP 都填自己，TargetEthernet 置零，Opcode 填请求，帧广播发出。邻居收到后走 `learn(我的IP, 我的MAC)`——全网段的地址簿都被你「预热」了；而 TargetIP 恰好等于邻居自己的 IP 时才应答，免费 ARP 问的是自己，没人应答。这正是 exp01 抓包开头那几行 `who-has 172.20.0.10 tell 172.20.0.10`。

---

## 3.8 本章小结

- ✅ `Interface` = MAC + IP + 出口；时间靠 `Tick` 外部推进，测试确定性。
- ✅ 两个数据结构：`arpCache`（IP → MAC + 过期时刻）、`waiting`（下一跳 → 队列 + ARP 计时），都按目标 IP 分键。
- ✅ 发送决策树：缓存有效直接发；否则排队 + 「没问过或满 5 秒」才广播问。
- ✅ 收帧决策树：不是我的也不是广播就扔；IPv4 入队；ARP 先**学习**（请求应答都学）、再「问我才答」、应答**单播**。
- ✅ 6 个测试全绿 = Day 2 的全部语义落地。

明天是本周最爽的一天：回到 exp01 的抓包现场，把你实现的每一条行为，和真实内核的行为逐行对上。那种「我写的协议和真的协议说一样的话」的感觉，是本课程的核心奖励。

👉 **[第 20 章（Day 4）：再看抓包——你写的 ARP 和真 ARP 对上了吗](./04-Day4-再看抓包-你写的ARP和真ARP对上了吗.md)**
