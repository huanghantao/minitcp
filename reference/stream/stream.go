// Package stream 实现课程的第一个组件：ByteStream（字节流）。
//
// 它是 TCP 的地基：一条"可靠、有序、容量有限"的字节管道。
// 写方（Writer）从一头推入字节，读方（Reader）从另一头按同样顺序取走字节；
// 管道里最多同时容纳 capacity 个字节；写方可以关闭（Close）表示"不会再有新字节"，
// 当所有字节都被取走后，读方看到 IsFinished() == true。
//
// 真实 TCP 里，这条管道跨越了两台电脑：你在这头写的字节，最终从对端的管道里
// 原样读出来——本课程后面几周就是要把这条"穿越时空的管道"造出来。
package stream

// ByteStream 是一条容量有限的先进先出字节管道。
// 零值不可用，请用 New 构造。
type ByteStream struct {
	capacity uint64   // 管道容量（最多同时缓冲多少字节）
	chunks   [][]byte // 分块队列：每次 Push 追加一个块，避免频繁整体拷贝
	head     int      // 第一个块中已被 Pop 掉的字节数
	buffered uint64   // 当前缓冲的总字节数
	pushed   uint64   // 累计推入的字节数
	popped   uint64   // 累计取走的字节数
	closed   bool     // 写方已关闭？
	err      bool     // 流出错？
}

// New 创建一条容量为 capacity 的 ByteStream。
func New(capacity uint64) *ByteStream {
	return &ByteStream{capacity: capacity}
}

// ---- 写方接口 ----

// Push 把 data 推入流中。受容量限制，可能只接受前一部分；
// 返回实际接受的字节数。
func (s *ByteStream) Push(data []byte) int {
	n := min64(uint64(len(data)), s.AvailableCapacity())
	if n == 0 {
		return 0
	}
	chunk := make([]byte, n)
	copy(chunk, data[:n])
	s.chunks = append(s.chunks, chunk)
	s.buffered += n
	s.pushed += n
	return int(n)
}

// Close 关闭写方：表示不会再有新字节推入。
func (s *ByteStream) Close() {
	s.closed = true
}

// IsClosed 报告写方是否已关闭。
func (s *ByteStream) IsClosed() bool {
	return s.closed
}

// AvailableCapacity 返回此刻还能推入多少字节。
func (s *ByteStream) AvailableCapacity() uint64 {
	return s.capacity - s.buffered
}

// BytesPushed 返回累计推入的字节数（含已被取走的）。
func (s *ByteStream) BytesPushed() uint64 {
	return s.pushed
}

// ---- 读方接口 ----

// Peek 返回缓冲队列中第一块数据的视图（不拷贝，请勿修改返回值），
// 不取走任何字节。缓冲区为空时返回 nil。
func (s *ByteStream) Peek() []byte {
	if len(s.chunks) == 0 {
		return nil
	}
	return s.chunks[0][s.head:]
}

// Pop 从流中丢弃前 n 个字节（n 不能超过当前缓冲的字节数）。
func (s *ByteStream) Pop(n uint64) {
	if n > s.buffered {
		panic("stream: Pop beyond buffered bytes")
	}
	s.buffered -= n
	s.popped += n
	for n > 0 {
		first := uint64(len(s.chunks[0]) - s.head)
		if n < first {
			s.head += int(n)
			return
		}
		n -= first
		s.chunks[0] = nil // 让 GC 回收
		s.chunks = s.chunks[1:]
		s.head = 0
	}
}

// Read 读走至多 n 个字节并返回（Peek + Pop 的组合）。
func (s *ByteStream) Read(n uint64) []byte {
	n = min64(n, s.buffered)
	out := make([]byte, 0, n)
	remaining := n
	for remaining > 0 {
		front := s.Peek()
		take := min64(uint64(len(front)), remaining)
		out = append(out, front[:take]...)
		s.Pop(take)
		remaining -= take
	}
	return out
}

// IsFinished 报告流是否"完结"：写方已关闭且所有字节都被取走。
func (s *ByteStream) IsFinished() bool {
	return s.closed && s.buffered == 0
}

// BytesBuffered 返回当前缓冲的字节数。
func (s *ByteStream) BytesBuffered() uint64 {
	return s.buffered
}

// BytesPopped 返回累计取走的字节数。
func (s *ByteStream) BytesPopped() uint64 {
	return s.popped
}

// ---- 错误状态 ----

// SetError 标记流出错（之后两端的读写都不再有意义）。
func (s *ByteStream) SetError() {
	s.err = true
}

// HasError 报告流是否出过错。
func (s *ByteStream) HasError() bool {
	return s.err
}

func min64(a, b uint64) uint64 {
	if a < b {
		return a
	}
	return b
}
