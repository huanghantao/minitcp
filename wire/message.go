package wire

// 本文件定义 TCP 连接两端互相发送的两类"消息"。
// 它们不是独立的协议，而是 TCP 段里携带的两部分信息的 Go 表示：
//
// 每个 TCP 段 = SenderMessage（发送方告诉接收方的）+ ReceiverMessage（同一个段里捎带给对方发送方的）。
//
// 这样建模是为了让 TCP 发送方和接收方可以分开实现、分开测试（CS144 的经典做法），
// 到真正上线格式（TCPSegment）时才把两者拼起来。

// SenderMessage 是 TCP 发送方发给接收方的信息：
//
//	seqno   : 本段第一个字节的序号。若 SYN 置位，则是 SYN 的序号（即 ISN，初始序号）。
//	SYN     : 流的开始。占据一个序号。
//	payload : 字节流的一段（可以为空）。
//	FIN     : 流的结束。占据一个序号。
//	RST     : 流出错，立即中止连接。
type SenderMessage struct {
	Seqno   uint32
	SYN     bool
	Payload []byte
	FIN     bool
	RST     bool
}

// SeqLen 返回这个段占用了几个序号（SYN 和 FIN 各占一个，尽管它们不是数据）。
func (m SenderMessage) SeqLen() uint64 {
	n := uint64(len(m.Payload))
	if m.SYN {
		n++
	}
	if m.FIN {
		n++
	}
	return n
}

// ReceiverMessage 是 TCP 接收方回给发送方的信息（捎带在每一个反向段里）：
//
//	ackno      : "我下一个想收到的序号"（= 我已经连续收到的最后一个序号 + 1）。
//	             仅在 AcknoSet 为真时有效——还没收到 SYN 之前，接收方无从谈起确认号。
//	windowSize : 接收窗口：从 ackno 开始，我还愿意接收多少个序号。
//	RST        : 流出错，立即中止连接。
type ReceiverMessage struct {
	Ackno      uint32
	AcknoSet   bool
	WindowSize uint16
	RST        bool
}
