# 第 23 章（Day 3）：代码实战——Router

> 本章你将：
> - 打开 `lab/router/router.go`，把 `AddInterface` / `AddRoute` / `Route` 三个方法从 `panic` 变成真实现；
> - 把 Day 2 的查表理论落成代码：路由表排序、第一个命中即最优；
> - 处理两条「丢弃」规则：TTL 耗尽、查无路由；
> - 把 `go test ./lab/router/` 的 5 个测试全部跑绿。

---

## 3.1 战场速览

打开 `lab/router/router.go`，三个方法都是空壳：

```go
// New 创建一台没有接口、没有路由表的路由器。
func New() *Router {
	return &Router{}
}

// AddInterface 给路由器装一个网络接口，返回接口编号。
func (r *Router) AddInterface(iface *netif.Interface) int

// Interface 按编号取接口。
func (r *Router) Interface(n int) *netif.Interface

// AddRoute 添加一条路由：目的地址落在 prefix/prefixLen 网段内的数据报，
// 从 ifNum 接口转发给 nextHop（nextHop 为 nil 表示直连，直接发给目的地址）。
func (r *Router) AddRoute(prefix uint32, prefixLen uint8, nextHop *wire.IPv4Address, ifNum int)

// Route 把所有接口上排队的数据报各处理一次：查表、TTL 减 1、转发。
// 没有匹配路由或 TTL 耗尽的数据报直接丢弃。
func (r *Router) Route()
```

文件开头的包注释把路由器的职责说得明明白白：

> 从某个接口收到 IP 数据报后，查路由表决定「从哪个接口、发给哪个下一跳」，并把 TTL 减 1（减完是 0 就丢弃）。查表遵循最长前缀匹配：匹配到的前缀越长，路由越精确。

注意一个设计：**路由器自己不收帧**。帧的接收、ARP 应答、数据报排队，全是 Week 5 的 `NetworkInterface` 干的。`Route()` 被调用时，数据报已经躺在各接口的接收队列里了，路由器只做「分拣」这一件事。

## 3.2 数据结构怎么选

两个状态，都很直白：

```go
type Router struct {
	ifaces []*netif.Interface  // 接口列表，AddInterface 返回的就是下标
	routes []route             // 路由表：始终按前缀长度从长到短排序
}
```

`route` 是内部结构，照 Day 2 的定义来：

```go
type route struct {
	prefix    uint32 // 已按掩码截断的网络前缀
	mask      uint32
	prefixLen uint8
	nextHop   *wire.IPv4Address // nil 表示直连
	ifNum     int
}
```

> 📌 **划重点：路由表在 AddRoute 时就维持「前缀长度降序」**，查找时从上往下第一个命中的就是最优（Day 2 §2.5）。用 `sort.SliceStable` 保持同长度条目的相对顺序，行为可预期。路由表通常很小（几条到几十条），每次插入重排一次完全够快——别在这里过度设计。

匹配函数注意 Day 2 的 ⚠️：`prefixLen == 0` 要显式特判为「命中一切」，别让它走移位那条路。

## 3.3 Route() 的四步流水线

`Route()` 的骨架只有两层循环：

```go
func (r *Router) Route() {
	for _, iface := range r.ifaces {
		for _, dgram := range iface.DrainReceived() {
			r.forward(dgram) // 你内部的转发函数
		}
	}
}
```

「每个接口上排队的数据报各处理一次」——`DrainReceived` 取走即清空，天然满足。重头戏在 `forward` 里，四步：

1. **TTL 检查与递减**：`if d.Header.TTL <= 1 { return }`，然后 `d.Header.TTL--`。
   ⚠️ 顺序很关键：**先判再减**。TTL=1 的数据报减完是 0，直接丢弃——而且要在查表**之前**就丢，连 ARP 请求都不许发出去（`TestTTLExpiredDrops` 盯的就是这个：TTL=1 进来，对端连一个帧都不该看到）。
2. **查表**：拿 `d.Header.Dst` 做最长前缀匹配，没命中 → 静默丢弃（`TestNoRouteDrops`）。
3. **定下一跳**：`nextHop` 为 nil 表示目标网段**直连**在这个接口上，下一跳就是目的地址本身；否则用表项里的 `nextHop`。
4. **转发**：`r.ifaces[rt.ifNum].SendDatagram(d, nextHop)`。剩下的事——ARP 询问、等待队列、包成帧——全是网络接口的老本行，你 Week 5 已经写完了。

> 💡 **你可能会问：校验和呢？TTL 都减了！**
>
> Day 1 验证过了：`SendDatagram` 内部会调 `Serialize`，**序列化时校验和自动重算**（我们实测 64→63 时校验和从 `0x6c13` 变成 `0x6d13`）。你什么都不用补。这也是「为什么校验和要在序列化时算」的设计智慧——任何一层改了首部字段，都不用记得去修校验和。

## 3.4 五个测试各守什么

跑 `go test ./lab/router/`，一共 5 个测试（lab 和 reference 的测试文件除了 import 路径一模一样）：

| 测试 | 守的行为 |
|---|---|
| `TestLongestPrefixMatch` | 10.1.2.3 选 /16、10.2.3.4 选 /8、8.8.8.8 走默认路由——通过「ARP 在问谁的 IP」来判断你选了哪条路由 |
| `TestNoRouteDrops` | 查无路由 → 静默丢弃，一个帧都不许发 |
| `TestTTLDecremented` | 正常转发后，对端收到的数据报 TTL = 64 − 1 = **63**，载荷原样 |
| `TestTTLExpiredDrops` | TTL=1 进来 → 丢弃，连 ARP 请求都不许发 |
| `TestRouteBetweenTwoSegments` | 双网段端到端：hostA → 路由器 → hostB，明天专场讲它 |

前两个测试用了个取巧的探针：给接口配一个假的「出口」（`collectPort`），把接口发出的每个帧收集起来，然后看**最后一个 ARP 请求在问谁的 IP**——ARP 问谁，就说明你的路由器把包裹判给了哪个下一跳。不需要真的网段就能测路由决策，这个测试技巧值得学。

后三个测试用了 `sim.Medium`（共享网段模拟器）：把若干接口 `Attach` 到同一个网段上，任何接口发的帧，网段上其他接口同步收到。循环 `seg.Tick(10); r.Route()` 就是在「推进时间 + 让路由器干活」之间交替，几轮之后 ARP 握手完成、包裹送达。

## 3.5 常见坑

- ⚠️ **`prefixLen = 0` 的移位**：再说一遍，`^uint32(0) << 32` 在 Go 里运行时得 0、常量直接编译报错，语义上还「碰巧对」——三种别扭凑一起，显式特判是唯一体面解法。
- ⚠️ **先查表还是先减 TTL？** 先减（减不动就丢）。TTL=1 的包裹不配消耗一次查表，更不配引发一次 ARP 广播。
- ⚠️ **`nextHop == nil` 的含义**：直连路由，下一跳 = 目的地址本身。忘了这个分支，直连测试（`TestTTLDecremented`）会把包发给 nil 解引用出来的零地址 `0.0.0.0`。
- ⚠️ **丢弃要「静默」**：真实路由器丢弃时通常还会回一个 ICMP 报错，但本实验**省略**（reference 注释里写明了的）——你回了反而多事，测试只认「什么都没发」。
- ⚠️ **别把 `Route()` 写成只处理一个接口**：所有接口的队列都要扫一遍。双网段测试里包裹从 r0 进、从 r1 出，少扫一个就断流。

## 3.6 动手练习

1. **必做**：实现三个方法，跑 `go test ./lab/router/`，5 个测试全绿。卡住先重读 3.3 的四步流水线。
2. 逐个击破地调：`go test ./lab/router/ -run TestTTLDecremented -v`，再 `-run TestLongestPrefixMatch`。红了先看测试在断言什么。
3. （挑战）给你的 `lookup` 加个 debug 打印：每次查表打印目的地址、命中了哪条。然后跑 `TestRouteBetweenTwoSegments -v`，观察打印顺序和你预期的「故事」是否一致——为明天的 Day 4 热热身。

## 参考答案

卡在实现上 20 分钟以上，打开 `reference/router/router.go`——它只有 115 行，核心就是 `forward` 和 `lookup` 两个小函数。**先看懂 `matches` 里 `prefixLen == 0` 的特判写法，再看 `forward` 里 TTL 判断的位置**，合上文件自己重写。路由表的排序在 `AddRoute` 末尾用 `sort.SliceStable` 完成。

---

## 3.7 本章小结

- ✅ 路由器的状态就两样：**接口列表** + **按前缀长度降序的路由表**。
- ✅ `Route()` = 遍历每个接口的接收队列，逐个走「TTL → 查表 → 定下一跳 → `SendDatagram`」四步。
- ✅ 两条静默丢弃：TTL 减到 0（先判再减，查表之前丢）、查无路由。
- ✅ 校验和不用管，`Serialize` 自动重算；ARP 不用管，网络接口全包。
- ✅ `go test ./lab/router/` 5 个测试全绿。

代码绿了，但测试里那个双网段的故事值得你专门花一天细品：一个数据报从 hostA 出发，两次 ARP、一次转发、TTL 减 1，最终落在 hostB 手里。明天我们把这个「奇幻漂流」逐帧放映。

👉 **[第 24 章（Day 4）：一个数据报的奇幻漂流](./04-Day4-一个数据报的奇幻漂流.md)**
