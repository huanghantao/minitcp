// Package reassembler 实现课程的第二个组件：Reassembler（重组器）。
//
// 网络不保证按顺序送达：字节流被切成一段段（每段带着自己的流内序号）发出后，
// 可能乱序、重复、甚至互相重叠地到达。重组器的职责就是把这些碎片按序号
// 拼回原来的字节流，尽早写入输出流：
//
//   - 正好接上"下一个期望字节"的段：立刻写入输出流；
//   - 还没到手的空洞之后的段：先存下来，等空洞被补齐；
//   - 超出输出流可用容量的部分：直接丢弃（等对方以后重传）；
//   - 看到流结束标记（isLast）且所有字节都已写入：关闭输出流。
package reassembler

import (
	"fmt"

	"minitcp/reference/stream"
)

// interval 是缓冲区里一段连续已知的数据：[start, start+len(data))。
type interval struct {
	start uint64
	data  []byte
}

func (iv interval) end() uint64 { return iv.start + uint64(len(iv.data)) }

// Reassembler 把带序号的字节碎片重组成有序字节流，写入 out。
type Reassembler struct {
	out *stream.ByteStream

	buf     []interval // 暂存区间：按 start 升序、互不重叠
	pending uint64     // buf 中暂存的总字节数

	endIdx  uint64 // 流的结束下标（即总长度）
	haveEnd bool   // 是否已经知道流在哪里结束
}

// New 创建一个向 out 写入的 Reassembler。
func New(out *stream.ByteStream) *Reassembler {
	return &Reassembler{out: out}
}

// Output 返回输出流（读方从它里面按顺序读出重组好的字节）。
func (r *Reassembler) Output() *stream.ByteStream {
	return r.out
}

// BytesPending 返回重组器内部暂存（还无法写入输出流）的字节数。
func (r *Reassembler) BytesPending() uint64 {
	return r.pending
}

// Insert 插入一个碎片：data 的第一个字节在流中的下标是 firstIndex；
// isLast 为真表示这是流的最后一个碎片（流在 firstIndex+len(data) 处结束）。
func (r *Reassembler) Insert(firstIndex uint64, data []byte, isLast bool) {
	if isLast {
		r.endIdx = firstIndex + uint64(len(data))
		r.haveEnd = true
	}

	// 只接受落在接收窗口 [next, limit) 内的字节：
	// next 之前是已经写入的，limit 之后超出输出流容量，存了也没用。
	next := r.out.BytesPushed()
	limit := next + r.out.AvailableCapacity()

	lo := firstIndex
	if lo < next {
		lo = next
	}
	hi := firstIndex + uint64(len(data))
	if hi > limit {
		hi = limit
	}
	if lo < hi {
		piece := make([]byte, hi-lo)
		copy(piece, data[lo-firstIndex:hi-firstIndex])
		r.store(lo, piece)
	}
	r.flush()
}

// store 把一段数据存入缓冲区。与现有区间重叠的部分以现有数据为准（先到先得）。
func (r *Reassembler) store(start uint64, data []byte) {
	end := start + uint64(len(data))

	// 二分找到第一个 end() > start 的区间，即第一个可能与新区间相交的区间
	lo, hi := 0, len(r.buf)
	for lo < hi {
		mid := (lo + hi) / 2
		if r.buf[mid].end() > start {
			hi = mid
		} else {
			lo = mid + 1
		}
	}

	// 用"新区间 + 被波及的现有区间"重建 [lo, j) 这一段：
	// 重叠部分保留现有数据，空洞部分填入新数据，相邻的合并。
	var rebuilt []interval
	pos := start
	j := lo
	add := func(iv interval) {
		if n := len(rebuilt); n > 0 && rebuilt[n-1].end() == iv.start {
			// 首尾相接，合并成一个区间
			rebuilt[n-1].data = append(rebuilt[n-1].data, iv.data...)
			return
		}
		rebuilt = append(rebuilt, iv)
	}
	for j < len(r.buf) && r.buf[j].start < end {
		iv := r.buf[j]
		if pos < iv.start { // 现有区间之前的空洞：用新数据填
			piece := data[pos-start : iv.start-start]
			add(interval{pos, piece})
			r.pending += uint64(len(piece))
		}
		add(iv) // 现有区间原样保留
		if iv.end() > pos {
			pos = iv.end()
		}
		j++
	}
	if pos < end { // 尾巴上还有未被覆盖的部分
		piece := data[pos-start : end-start]
		add(interval{pos, piece})
		r.pending += uint64(len(piece))
	}

	// 把 r.buf[lo:j] 替换成 rebuilt
	tail := append([]interval(nil), r.buf[j:]...)
	r.buf = append(r.buf[:lo], rebuilt...)
	r.buf = append(r.buf, tail...)

	// 拼接处可能与左右邻居首尾相接，顺手合并
	r.coalesce(lo - 1)
}

// coalesce 从 from 开始向右扫描，合并所有首尾相接的相邻区间。
func (r *Reassembler) coalesce(from int) {
	if from < 0 {
		from = 0
	}
	for from+1 < len(r.buf) {
		a, b := r.buf[from], r.buf[from+1]
		if a.end() != b.start {
			from++
			continue
		}
		a.data = append(a.data, b.data...)
		r.buf[from] = a
		r.buf = append(r.buf[:from+1], r.buf[from+2:]...)
	}
}

// flush 把能接上的前缀尽量写入输出流，并在写完全部字节后关闭流。
func (r *Reassembler) flush() {
	for len(r.buf) > 0 && r.buf[0].start == r.out.BytesPushed() {
		iv := r.buf[0]
		n := r.out.Push(iv.data)
		if uint64(n) != uint64(len(iv.data)) {
			// 不变量保证暂存字节都在容量窗口内，不该发生
			panic(fmt.Sprintf("reassembler: output stream accepted %d of %d bytes", n, len(iv.data)))
		}
		r.pending -= uint64(len(iv.data))
		r.buf = r.buf[1:]
	}
	if r.haveEnd && r.out.BytesPushed() == r.endIdx {
		r.out.Close()
	}
}
