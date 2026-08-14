// Package stream 是 Week 1 的战场：ByteStream（字节流）。
//
// 一条"可靠、有序、容量有限"的字节管道：
// 写方从一头推入字节，读方从另一头按同样顺序取走；
// 管道里最多同时容纳 capacity 个字节；写方关闭后，读方取走所有字节即"完结"。
//
// 你要实现的方法都标了 TODO。测试已经写好：
//
//	go test ./lab/stream/
//
// 全绿即过关。卡住超过 20 分钟，去看 reference/stream（看懂后自己重写一遍）。
package stream

// ByteStream 是一条容量有限的先进先出字节管道。
//
// 提示：你已经看到了公开 API，内部状态由你设计。
// 想想：需要什么才能支持 Push/Peek/Pop/Read？需要什么才能回答
// "还能写多少/已经写了多少/读了多少/关了吗/完了吗"？
type ByteStream struct {
	capacity uint64
	// TODO: 添加你需要的字段（缓冲区、计数器、标志位……）
}

// New 创建一条容量为 capacity 的 ByteStream。
func New(capacity uint64) *ByteStream {
	return &ByteStream{capacity: capacity}
}

// ---- 写方接口 ----

// Push 把 data 推入流中。受容量限制，可能只接受前一部分；
// 返回实际接受的字节数。
func (s *ByteStream) Push(data []byte) int {
	panic("TODO: 实现 Push")
}

// Close 关闭写方：表示不会再有新字节推入。
func (s *ByteStream) Close() {
	panic("TODO: 实现 Close")
}

// IsClosed 报告写方是否已关闭。
func (s *ByteStream) IsClosed() bool {
	panic("TODO: 实现 IsClosed")
}

// AvailableCapacity 返回此刻还能推入多少字节。
func (s *ByteStream) AvailableCapacity() uint64 {
	panic("TODO: 实现 AvailableCapacity")
}

// BytesPushed 返回累计推入的字节数（含已被取走的）。
func (s *ByteStream) BytesPushed() uint64 {
	panic("TODO: 实现 BytesPushed")
}

// ---- 读方接口 ----

// Peek 返回缓冲队列中第一块数据的视图（不取走任何字节）。缓冲区为空时返回 nil。
func (s *ByteStream) Peek() []byte {
	panic("TODO: 实现 Peek")
}

// Pop 从流中丢弃前 n 个字节（n 不会超过当前缓冲的字节数）。
func (s *ByteStream) Pop(n uint64) {
	panic("TODO: 实现 Pop")
}

// Read 读走至多 n 个字节并返回（Peek + Pop 的组合）。
func (s *ByteStream) Read(n uint64) []byte {
	panic("TODO: 实现 Read")
}

// IsFinished 报告流是否"完结"：写方已关闭且所有字节都被取走。
func (s *ByteStream) IsFinished() bool {
	panic("TODO: 实现 IsFinished")
}

// BytesBuffered 返回当前缓冲的字节数。
func (s *ByteStream) BytesBuffered() uint64 {
	panic("TODO: 实现 BytesBuffered")
}

// BytesPopped 返回累计取走的字节数。
func (s *ByteStream) BytesPopped() uint64 {
	panic("TODO: 实现 BytesPopped")
}

// ---- 错误状态 ----

// SetError 标记流出错。
func (s *ByteStream) SetError() {
	panic("TODO: 实现 SetError")
}

// HasError 报告流是否出过错。
func (s *ByteStream) HasError() bool {
	panic("TODO: 实现 HasError")
}
