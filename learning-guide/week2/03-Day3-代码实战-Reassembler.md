# 第 7 章（Day 3）：代码实战——Reassembler

> 本章你将：
> - 打开 `lab/reassembler/reassembler.go`，把 `Insert` 和 `BytesPending` 从 `panic("TODO")` 变成真实现；
> - 用「裁剪 → 暂存 → flush」三步拆解 `Insert`；
> - 为暂存区选一个顺手的数据结构：有序、互不重叠的区间列表；
> - 亲手把 `go test ./lab/reassembler/` 从红跑到绿。

---

## 7.1 战场与军规

打开 `lab/reassembler/reassembler.go`。结构体现在长这样：

```go
type Reassembler struct {
	out *stream.ByteStream
	// TODO: 添加你需要的字段（暂存区、暂存字节数、流的结束位置……）
}
```

注释已经把你要加的三类状态点出来了：

1. **暂存区**：存「到了但还写不出去」的碎片；
2. **暂存字节数**：`BytesPending()` 要 O(1) 回答，所以用一个计数器维护，别每次现算；
3. **流的结束位置**：`haveEnd bool` + `endIdx uint64`（`isLast` 见过没有、流在哪结束）。

两条军规（昨天推导出来的）：

- 任何时刻，暂存区里的字节 + 输出流里没读走的字节，不超过 capacity——**只要每个碎片进暂存区前都裁剪到 `[next, limit)`，这条自动成立**；
- 关流只在 `haveEnd && out.BytesPushed() == endIdx` 时发生。

## 7.2 送分题：BytesPending

如果你按上面的设计维护了一个 `pending` 计数器：

```go
func (r *Reassembler) BytesPending() uint64 {
	return r.pending
}
```

难点不在返回它，而在**保持它正确**：暂存区每收下 n 个新字节就 +n，每 flush 出去一个碎片就减去它的长度。明天的 `TestDupNoDoubleCounting` 专治这里的 bug——重复碎片进暂存区时，重叠部分一个字节都不能重复计数。

## 7.3 Insert 三步曲

`Insert` 按固定三步走，每步都不长：

```
Insert(firstIndex, data, isLast):
  1. 记账：如果 isLast，记下 endIdx = firstIndex + len(data)，haveEnd = true
  2. 裁剪 + 暂存：把碎片裁到窗口 [next, limit) 内，剩下的存进暂存区
  3. flush：把接得上 next 的前缀尽量写入输出流；写完检查要不要关流
```

**第 1 步**是纯赋值，注意它**无条件执行**——哪怕这个数据整个超窗被扔，结束位置也要记住（昨天的 `TestCapLastBeyondCapacity`）。

**第 2 步的裁剪**就这几行（这是全章最关键的三五行，值得抄进你的实现）：

```go
next := r.out.BytesPushed()
limit := next + r.out.AvailableCapacity()

lo := max(firstIndex, next)                    // 左裁：已写入的不要
hi := min(firstIndex+uint64(len(data)), limit) // 右裁：超窗的不要
if lo < hi {
	// 把 data[lo-firstIndex : hi-firstIndex] 这段存进暂存区
}
```

> ⚠️ **常见坑：** 从 `data` 里取有效片段时，下标要减去 `firstIndex`——`lo`、`hi` 是**流内下标**，`data` 的切片下标是**碎片内下标**，两者差一个 `firstIndex`。十个人里有八个在这里 off-by-one 过。

**第 3 步 flush** 的循环语义是：

```
只要暂存区最左边的碎片正好从 next 开始：
    把它整个 Push 进输出流（裁剪不变量保证一定放得下）
    pending 减去它的长度，从暂存区移除
如果 haveEnd 且 out.BytesPushed() == endIdx：
    out.Close()
```

「最左边的碎片正好从 next 开始」——这句话暗示了暂存区数据结构的第一需求：**能快速拿到下标最小的碎片**。

## 7.4 暂存区：有序、不重叠的区间列表

暂存区要支持两种操作：「按 start 从小到大看」和「插入一个可能与现有碎片重叠的新碎片」。一个够用且好写的选择是：

```go
type interval struct {
	start uint64
	data  []byte
}
// 一个 []interval，始终保持两个不变量：
//   1. 按 start 升序；
//   2. 互不重叠（相邻的可以首尾相接，也可以直接合并成一个）。
```

slice + 升序 + 不重叠，就能让 flush 只盯着 `buf[0]` 看，插入时用二分找到位置。如果你更喜欢 `map[uint64]byte`（下标→字节）也能做对，但 flush 和合并时会很啰嗦，而且 `TestSpeed` 的 64MB 数据会教你做人——**按区间存，别按字节存**。

> 💡 **你可能会问：为什么强调「互不重叠」？让重叠的碎片并存不行吗？**
>
> 并存等于同一个下标存了两份字节，`pending` 会虚高，flush 时还得现查「哪个算数」。在**插入那一刻**就把重叠解决掉，后面所有操作都简单。这就是下一步 `store` 的事。

## 7.5 store：重叠了，先到先得

把一段 `[start, end)` 的新数据插进有序不重叠的区间列表，思路一句话：**重叠的部分保留旧的，空洞的部分填新的，首尾相接的合并**。

为什么重叠保留旧的？看 `TestOverlapKeepsExistingBytes`：

```go
f.insert(1, "b", false)
f.insert(0, "aX", false) // "X"@1 与暂存的 "b"@1 冲突，保留 "b"
f.expectPushed(2)
f.readAll("ab") // 读出的是 "ab"，不是 "aX"
```

先到先得的深层原因：在真实 TCP 里，**先到的版本更可能是「原始版本」**，后到的重叠段往往是重传或乱序的冗余拷贝。而且保留旧数据有个工程好处：旧碎片可能已经和邻居合并、被 flush 逻辑引用，动它徒增复杂度。

`store` 的实现路线（只给思路，代码你自己写）：

1. **二分定位**：找到第一个「可能与新区间相交」的现有区间（它的 `end() > start`）；
2. **扫描重建**：从那个位置开始，一路扫描所有与 `[start, end)` 相交的现有区间——现有区间之间的**空隙**用新数据的对应部分填上（`pending += 填进去的长度`），现有区间**原样保留**；扫描结束还有尾巴没被覆盖，也填上；
3. **合并**：新填的碎片和左右邻居首尾相接时，合并成一个区间（少一个区间，flush 就少一次判断）。

> 📌 **划重点：** `pending` 只在「真的填了新字节」时增加。重叠部分不增加——这正是 `TestDupNoDoubleCounting` 的检查点：连续两次 `insert(4,"ef")`，第二次后 pending 必须还是 2。

如果你卡住，最小可用版本其实更简单：裁剪后先检查「这段和现有区间有没有任何重叠」，没有就直接插入到正确位置；有就把重叠部分从新数据里抠掉再插。先把简单测试跑绿，再回头处理花式重叠。

## 7.6 测试：从单碎片开始，一组组点亮

测试文件里 19 个测试（18 个行为 + 1 个速度），按由易到难分好了组，建议按这个顺序攻关：

```bash
# 第 1 组：单个碎片（3 个）——验证三步曲的骨架
go test ./lab/reassembler/ -run 'TestSingle' -v

# 第 2 组：容量窗口（6 个）——昨天的手算全在这
go test ./lab/reassembler/ -run 'TestCap' -v

# 第 3 组：空洞与重复
go test ./lab/reassembler/ -run 'TestHoles|TestDup' -v

# 第 4 组：重叠（5 个）
go test ./lab/reassembler/ -run 'TestOverlap' -v

# 全部
go test ./lab/reassembler/
```

跑绿的正确姿势是**一组一组来**，挂了就用昨天的手算表对：哪一步 pushed/pending 和预期不符，问题就是出在那一步对应的代码里。

## 7.7 两个大 boss 在考什么

**`TestWinShuffledOverlapping`**（乱序 + 重叠的综合压力测试）：程序生成 64 个**首尾互相重叠**的碎片（每个随机回退最多 1023 字节与前任重叠），洗牌后乱序插入，重复 4 轮，最后要求：全部字节按原样读出、pending 归零、流正常完结。它考的不是某个单一功能，而是**所有功能的组合不变量**：

- 任意插入顺序下，最终拼出的字节流必须和原始数据**逐字节一致**；
- 重叠再多，`pending` 也不能虚报；
- 海量 `isLast=false` 的碎片里夹着真正的结束标记，关流时机不能错。

这个测试过不了，几乎一定是 `store` 的重叠处理有洞——比如「新碎片横跨两个现有区间、中间还有空洞」的情形没处理对。明天我们会专门复盘。

**`TestSpeed`**：64MB 数据按 1452 字节一段（模拟真实 TCP 段大小）顺序重组，限时 10 秒。它在提醒你算法的**渐进复杂度**：每次 Insert 都去线性扫描整个暂存区、或者按字节存储，都会退化成平方级。区间列表 + 二分 + 合并，就是为了让每次操作的代价正比于「波及的区间数」而不是「总字节数」。

## 7.8 动手练习

1. **必做**：实现 `Insert` 和 `BytesPending`，按 §7.6 的顺序一组组跑绿，最终 `go test ./lab/reassembler/` 全绿。
2. **必做**：在代码里写下并维护这条不变量注释：「暂存区字节数 + 输出流 buffered ≤ capacity」。然后写一个小实验故意打破它（比如裁剪时忘了右裁），看哪个测试第一个挂。
3. （挑战）给你的 flush 循环加个断言：`Push` 的返回值必须等于碎片长度（放不下说明裁剪有 bug，直接 panic 出来）。这个断言在 `TestSpeed` 的 64MB 轰炸下也不能响。

## 参考答案

卡在 `Insert` 的整体结构上：重读本章 §7.3，三步曲的顺序不能乱（记账 → 裁剪暂存 → flush）。卡在 `store` 的区间合并上：重读 §7.5 的三步路线；超过 20 分钟还没写出来，打开 `reference/reassembler/reassembler.go`，**只看 `store` 和 `coalesce` 两个函数**，看懂后合上自己重写。`flush` 里那个「Push 返回值必须等于碎片长度」的检查，reference 里原样有——第 3 题的答案就是它。

---

## 7.9 本章小结

- ✅ `Insert` = 记账（isLast）→ 裁剪到 `[next, limit)` → 暂存 → flush；
- ✅ 裁剪三行：`next`、`limit`、`lo/hi` 双裁；切片时记得减 `firstIndex`；
- ✅ 暂存区 = 按 start 升序、互不重叠的区间列表；重叠先到先得，空洞填新数据，相接就合并；
- ✅ `pending` 只在新字节真正进暂存区时增加；flush 只盯最左区间；
- ✅ `TestWinShuffledOverlapping` 考组合不变量，`TestSpeed` 考渐进复杂度。

代码跑绿了，但「跑绿」和「想透」之间还隔着一层：那三组刁钻测试（重复、空洞、重叠）到底在防什么 bug？明天我们把它们当情景剧逐幕复盘，顺便盘点本周的三大常见坑。

👉 **[第 8 章（Day 4）：防御性编程——重复重叠乱序一起来](./04-Day4-防御性编程-重复重叠乱序一起来.md)**
