// Package reassembler 是 Week 2 的战场：Reassembler（重组器）。
//
// 网络不保证按顺序送达：字节流被切成带序号的一段段发出后，
// 可能乱序、重复、重叠地到达。重组器把它们拼回原来的字节流：
//
//   - 正好接上"下一个期望字节"的段：立刻写入输出流；
//   - 空洞之后的段：先存下来，等空洞被补齐；
//   - 超出输出流可用容量的部分：直接丢弃（等对方重传）；
//   - 看到 isLast 且所有字节都已写入：关闭输出流。
//
// 测试：go test ./lab/reassembler/
package reassembler

import (
	"minitcp/lab/stream"
)

// Reassembler 把带序号的字节碎片重组成有序字节流，写入 out。
//
// 提示：你需要暂存"还不能写入的碎片"。它们之间可能重叠，
// 重叠部分以先到先得为准。想想用什么数据结构表示这些区间。
type Reassembler struct {
	out *stream.ByteStream
	// TODO: 添加你需要的字段（暂存区、暂存字节数、流的结束位置……）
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
	panic("TODO: 实现 BytesPending")
}

// Insert 插入一个碎片：data 的第一个字节在流中的下标是 firstIndex；
// isLast 为真表示这是流的最后一个碎片。
func (r *Reassembler) Insert(firstIndex uint64, data []byte, isLast bool) {
	panic("TODO: 实现 Insert")
}
