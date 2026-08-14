# Week 2：会乱序的信使——Reassembler（重组器）

## 上周回顾：我们造了一条"理想管道"

Week 1 你实现了 ByteStream：一条**可靠、有序、容量有限**的字节管道。写方 `Push`，读方 `Read`，字节按先来后到的顺序流过，岁月静好。

但那里藏着一个没说的前提：**所有字节都是按顺序、不重复地交到写方手上的**。这个前提在真实网络里不成立——IP 网络（Week 1 Day 2 那个"不靠谱的快递员"）会把你的数据切成一段段，然后**乱序、重复、甚至互相重叠**地送到对面。

## 本周你将实现什么

本周的组件叫 **Reassembler（重组器）**，它卡在"网络"和 ByteStream 之间：

```
网络送来乱序碎片 ──► Reassembler ──► ByteStream ──► 应用按序读出
                     （本周造它）      （上周已造）
```

每个碎片带着自己的**流内下标**（第一个字节在完整流里的位置）。重组器的工作就一句话：**把乱飞的碎片按序号拼回去，尽早、按序地写进 ByteStream**。

整个战场只有三个方法（`lab/reassembler/reassembler.go`）：

```go
func New(out *stream.ByteStream) *Reassembler
func (r *Reassembler) Output() *stream.ByteStream
func (r *Reassembler) BytesPending() uint64
func (r *Reassembler) Insert(firstIndex uint64, data []byte, isLast bool)
```

（数了数，是四个——但 `New` 和 `Output` 已经给你写好了。）

代码量不大，思维量不小。本周真正的难点是**容量窗口语义**：碎片落在一个随时间滑动的窗口 `[pushed, pushed+available)` 里才配被收下，超窗的要狠心扔掉；`isLast` 标记的"流的结束位置"又和数据本身可以分离。这些我们会用大量手算例子带你算到滚瓜烂熟。

## 本周地图

| 章节 | 标题 | 核心问题 |
|---|---|---|
| Day 1 | [碎片与空洞——重组器要做什么](./01-Day1-碎片与空洞-重组器要做什么.md) | 乱序到达时，哪些能立刻写、哪些要暂存？ |
| Day 2 | [容量窗口——存不下就扔掉](./02-Day2-容量窗口-存不下就扔掉.md) | 窗口 `[pushed, pushed+available)` 怎么算？超窗为什么敢扔？ |
| Day 3 | [代码实战——Reassembler](./03-Day3-代码实战-Reassembler.md) | Insert/BytesPending 怎么实现？区间怎么合并？ |
| Day 4 | [防御性编程——重复重叠乱序一起来](./04-Day4-防御性编程-重复重叠乱序一起来.md) | 重复、重叠、乱序混合轰炸下怎么不出错？ |

验收标准很朴素：`go test ./lab/reassembler/` 全绿——18 个行为测试 + 1 个速度测试。

## 怎么学本周

- **先手算，再写码**。Day 1、Day 2 几乎不动键盘，全是拿笔推演测试场景。重组器是那种"想清楚了半小时写完，没想清楚 debug 两天"的组件。
- 测试就是最好的需求文档：`lab/reassembler/reassembler_test.go` 每个测试都带中文注释，本周教程会挑其中最刁钻的几个当"情景剧"逐幕讲。
- 卡住 20 分钟，去看 `reference/reassembler/`，看懂后合上自己重写。

👉 **[第 5 章（Day 1）：碎片与空洞——重组器要做什么](./01-Day1-碎片与空洞-重组器要做什么.md)**
