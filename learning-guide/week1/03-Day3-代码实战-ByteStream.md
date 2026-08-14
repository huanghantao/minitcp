# 第 3 章（Day 3）：代码实战——ByteStream，你的第一个组件

> 本章你将：
> - 逐个搞懂 `lab/stream` 的 11 个方法各自承诺什么；
> - 用 capacity=3 的手算例子，把「容量语义」算得明明白白；
> - 想清楚内部状态该怎么设计（缓冲区 + 计数器 + 标志位）；
> - 亲手把 `go test ./lab/stream/` 从全红跑到全绿。

---

## 3.1 打开你的战场

本周要实现的文件只有一个：`lab/stream/stream.go`。打开它，你会看到一个 `ByteStream` 结构体和 11 个 `panic("TODO: ...")` 的方法。文件开头的注释把规则说得很清楚：

> 一条「可靠、有序、容量有限」的字节管道：写方从一头推入字节，读方从另一头按同样顺序取走；管道里最多同时容纳 capacity 个字节；写方关闭后，读方取走所有字节即「完结」。

注意，这个文件里**没有任何网络**。它就是一条内存里的管子。但请记住 Day 2 说过的话：这条管子就是 TCP 给应用的「门面」，后面七周都是在给管子中间接上一段「穿越时空」的部分。

> 📌 **划重点：今天不写任何涉及网络的东西。** 如果你在实现时想到了 socket、goroutine、锁——都想多了。这个组件就是普通的数据结构练习，难度约等于「手写一个队列」。真正的挑战在理解每个方法的**语义承诺**。

## 3.2 把 API 分成三组看

11 个方法看着多，其实就三组。

**写方接口**（往管子里塞东西的人用的）：

```go
func (s *ByteStream) Push(data []byte) int     // 推入 data，受容量限制可能只接受前一部分，返回实际接受的字节数
func (s *ByteStream) Close()                   // 关闭写方：表示不会再有新字节推入
func (s *ByteStream) IsClosed() bool           // 写方是否已关闭
func (s *ByteStream) AvailableCapacity() uint64 // 此刻还能推入多少字节
func (s *ByteStream) BytesPushed() uint64      // 累计推入的字节数（含已被取走的）
```

**读方接口**（从管子另一头取东西的人用的）：

```go
func (s *ByteStream) Peek() []byte        // 返回缓冲队列中第一块数据的视图（不取走任何字节），空时返回 nil
func (s *ByteStream) Pop(n uint64)        // 丢弃前 n 个字节（n 不会超过当前缓冲的字节数）
func (s *ByteStream) Read(n uint64) []byte // 读走至多 n 个字节并返回（Peek + Pop 的组合）
func (s *ByteStream) IsFinished() bool    // 流是否「完结」：写方已关闭且所有字节都被取走
func (s *ByteStream) BytesBuffered() uint64 // 当前缓冲的字节数
func (s *ByteStream) BytesPopped() uint64   // 累计取走的字节数
```

**错误状态**（一个逃生门，后面几周 TCP 出错时会用到）：

```go
func (s *ByteStream) SetError()      // 标记流出错
func (s *ByteStream) HasError() bool // 流是否出过错
```

有两对概念必须现在就掰清楚，不然实现时一定拧巴：

- **Closed ≠ Finished**。`Close` 是写方的动作：「我不再写了」。`IsFinished` 是读方关心的状态：「写方关了，**并且**管子里的字节也被我读光了」。管子空了但没关闭？没完结。关闭了但管子里还有存货？也没完结。**两个条件缺一不可**。
- **累计值 ≠ 当前值**。`BytesPushed` / `BytesPopped` 是出生至今的累计数，只涨不跌；`BytesBuffered` 是此刻管子里还剩多少，有涨有跌。三者满足一个恒等式，可以拿来当自检：`BytesPushed() - BytesPopped() == BytesBuffered()`。

## 3.3 手算例子：capacity=3 的一生

这一节请拿笔跟着算。它几乎是测试 `TestCapacity` 的逐句翻译，也是「容量语义」的全部考点。

造一条容量 3 的流，然后逐步操作：

| 步骤 | 操作 | 管子里剩 | AvailableCapacity | 说明 |
|---|---|---|---|---|
| 1 | `New(3)` | （空） | 3 | 新管子 |
| 2 | `Push("abcde")` | `abc` | 0 | **只接受了 3 个，返回 3**；`de` 被顶回去了 |
| 3 | `Push("xy")` | `abc` | 0 | 满了，**返回 0**，一个字节都没进 |
| 4 | `Pop(2)` | `c` | 2 | 取走 `ab`，腾出两个位置 |
| 5 | `Push("xy")` | `cxy` | 0 | 这次正好全进去了，返回 2 |
| 6 | `Close()` | `cxy` | 0 | 写方宣布「没了」 |
| 7 | `Read(99)` | （空） | 3 | 读出 `cxy`——**注意顺序**：是剩下的 `c` 加后来的 `xy` |

三个要点，个个都考：

1. **Push 是「尽力而为」的**：放得下多少放多少，返回实际放进去的数量。调用方（未来的 TCP）拿着这个返回值就知道还剩多少没发。绝不允许「容量 3 硬塞 5 个」。
2. **Pop 之后空间立刻释放**：第 4 步一取走，`AvailableCapacity` 马上变 2。这正是 Day 2 说的「反压力」在单机上的样子——读得越快，写方就能写得越快。
3. **Read 的顺序是 FIFO**：第 7 步读出 `cxy` 而不是别的什么顺序——第 2 步先进去的 `c` 永远在第 5 步的 `xy` 前面。管子不允许「插队」。

> 💡 **你可能会问：第 7 步 `Read(99)`，管子里只有 3 个字节，会不会报错？**
>
> 不会。`Read` 是「至多 n 个」：不够就读现有的全部，返回 3 字节。反过来 `Pop` 是严格的——`Pop` 的 n 不允许超过当前缓冲量，那是调用方的义务（参考答案里超了就 `panic`，属于「程序写错了，赶紧炸出来」）。

## 3.4 内部状态怎么设计（只给思路）

动手前，先想清楚要存什么。对照 3.2 的方法清单反推，你至少需要：

- **一个缓冲区**：保存「还在管子里」的字节。问题是用什么结构？
- **三个计数器**：`buffered`（当前量）、`pushed`、`popped`（两个累计量）。`AvailableCapacity` 就是 `capacity - buffered`，不用单独存。
- **两个标志位**：`closed`、`err`。

缓冲区是最值得琢磨的地方。一个朴素方案是「一个大 `[]byte`，Push 就 append，Pop 就切片前移」——能过测试，但每次 Pop 后头部空出的空间会浪费，频繁整体搬运还慢。

更舒服的方案（参考答案用的就是它）是**分块队列**：

- 每次 `Push` 把接受的部分拷成一个独立的块，追加到队列尾部（`[][]byte`）；
- 队首维护一个偏移量 `head`，表示「第一个块已经被取走了前 head 字节」；
- `Pop` 时从头往后消化：够不着块尾就只挪 `head`，消化完整个块就把这个块从队列里摘掉。

这样一来，`Peek` 是零拷贝的——返回「第一个块从 head 开始的那段」的视图即可；`Pop` 摘掉的块置 nil 后交给 GC。这也是为什么 lab 里 `Peek` 的注释特意强调「返回**第一块**数据的视图」而不是「全部缓冲」：

> ⚠️ **常见坑：以为 `Peek` 会返回管子里所有字节。** 不会。它只给你队列里**第一块**的视图。Push 了 `hello ` 又 Push 了 `world`，`Peek()` 看到的是 `hello `，想拿到连续的 8 个字节请用 `Read(8)`——`Read` 才是那个帮你跨块拼好、拷进新切片返回的方法（所以它天然是「Peek + Pop 的循环」）。

> ⚠️ **常见坑 2：`IsFinished` 写成「关闭了就算完结」。** 再看一眼定义：`写方已关闭 且 缓冲为空`。测试 `TestBasics` 专门设计了一个场景抓这个错：先 Push 再 Close，此时断言 `IsFinished() == false`；把字节读光之后才允许变 true。写成 `return s.closed` 的同学会在这里挂掉。

> ⚠️ **常见坑 3：Push 没拷贝，直接存了调用方的切片。** 如果调用方 Push 完之后修改了自己那个切片，你管子里的内容就跟着变了——灵异 bug 的经典来源。接受多少字节，就 `make` 多大一块、拷进去再存。

## 3.5 测试都在考什么

`lab/stream/stream_test.go` 就是你的需求文档，建议**先通读一遍再动手**。逐个看：

| 测试 | 在考什么 |
|---|---|
| `TestBasics` | 全套基本语义：初始状态、Push/Peek/Pop 计数、Closed≠Finished、读光后完结 |
| `TestCloseEmptyStream` | 空流一关就立刻 `IsFinished`（两个条件天然同时满足） |
| `TestCapacity` | 就是 3.3 那个手算：截断、腾位、再写入 |
| `TestOneWrite` / `TestTwoWrites` | 一次写满、两次写（第二次被截到只剩的容量） |
| `TestManyWritesSmallCapacity` | 容量 1，写一读一循环 1000 次——考边界 |
| `TestStressRandom` | 随机写随机读 500 轮，全程核对内容——考实现真不真 |
| `TestError` | `SetError`/`HasError` 两个方法别忘写 |
| `TestSpeed` | 1MB 容量过手 200MB，超 10 秒算挂——考有没有病态的平方级拷贝 |

`TestSpeed` 值得多说一句：它就是「为什么建议分块队列」的硬约束。如果你的 `Pop` 每次都把剩下的字节整体往前搬，200MB 的流量会让你搬出天文数字的拷贝量。正常的实现（包括朴素的 append+切片方案）这个测试通常在零点几秒内跑完，真跑了 10 秒以上就该想想哪里在重复劳动了。

## 3.6 动手练习

1. **必做**：实现 `lab/stream/stream.go` 的全部 11 个方法，跑到全绿：

   ```bash
   go test ./lab/stream/
   ```

   目标输出（`TestSpeed` 的耗时因机器而异，只要过就行）：

   ```text
   ok      minitcp/lab/stream    0.3s
   ```

2. 写个小程序验证 3.3 的手算表（容量 3，照表操作，每步打印 `AvailableCapacity()` 和 `BytesBuffered()`），确认和你手算的一致。提示：可以参考写作指南 §5 的 `.scratch` 玩法。
3. （挑战）跑 `go test ./lab/stream/ -run TestSpeed -v` 看看你实现的吞吐量是多少 MB/s。然后把缓冲区改成「一个大切片 + Pop 时整体前移」的朴素写法再跑一次，对比数字，体会有没有无谓拷贝的差别。

## 参考答案

卡住 20 分钟以上，打开 `reference/stream/stream.go`。**只看你卡住的那个方法**，看懂后合上，自己重写，再跑测试。几个提示（不算剧透）：

- `Push` 的核心三行：算 `n = min(len(data), AvailableCapacity())`，拷贝成新块，更新 `buffered` 和 `pushed`。
- `Read` 用 `Peek` + `Pop` 循环拼出来最省事，不用自己重造轮子。
- `IsFinished` 就是一行：`s.closed && s.buffered == 0`。

---

## 3.7 本章小结

- ✅ ByteStream 的 11 个方法分三组：写方、读方、错误状态。
- ✅ 核心语义：Push 尽力而为、Pop 严格、Read 至多 n；`Closed ≠ Finished`；`pushed - popped == buffered`。
- ✅ 容量是管子的「反压力」来源，也是未来 TCP 接收窗口的种子。
- ✅ 分块队列 + head 偏移是个兼顾简单与性能的缓冲区设计。
- ✅ `go test ./lab/stream/` 全绿，课程的第一个组件到手。

管子造好了，但它现在还躺在你一台机器的内存里。明天我们换个视角：去看看真实的两台电脑是怎么通信的——动手做本课程的第一个实验，再写一个 30 行的小程序，体验一把「内核已经把 TCP 做完了」是什么感觉。

👉 **[第 4 章（Day 4）：动手实验——第一次抓包](./04-Day4-动手实验-第一次抓包.md)**
