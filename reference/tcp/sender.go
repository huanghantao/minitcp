package tcp

import (
	"minitcp/reference/stream"
	"minitcp/wire"
)

const (
	// MaxPayloadSize 是单个段最多携带的载荷字节数（对应真实世界的 MSS）。
	MaxPayloadSize = 1452
	// MaxRetxAttempts 是最大连续重传次数，超过后应当放弃这条连接。
	MaxRetxAttempts = 8
)

// outstandingSegment 记录一个已发出但还没被确认的段。
type outstandingSegment struct {
	msg    wire.SenderMessage
	absSeq uint64 // 段的第一个序号的绝对值
}

// Sender 是 TCP 的发送方：从输入流里读出字节，切成段发出去；
// 并负责可靠性的另一半——没收到确认就重传。
//
// 它要回答的问题：
//  1. 现在还能发多少？（接收窗口许可，窗口为 0 时按 1 试探）
//  2. 发出的段对方收到了吗？（跟踪确认号）
//  3. 等太久没收到确认怎么办？（超时重传，RTO 指数退避）
type Sender struct {
	input *stream.ByteStream
	isn   Wrap32

	timer *RetransmissionTimer

	synSent bool
	finSent bool

	nextAbs uint64 // 下一个待分配的绝对序号（SYN 占 0，所以第一个数据字节是 1）
	ackAbs  uint64 // 对方已确认到的绝对序号
	window  uint16 // 对方通告的最新接收窗口

	outstanding []outstandingSegment // 已发未确认的段（按序号升序）
	inFlight    uint64               // 未确认序号总数
	consecRetx  uint64               // 连续重传次数
}

// NewSender 创建一个发送方：从 input 读字节，isn 是本端的初始序号，
// initialRTOMs 是初始重传超时（毫秒）。
func NewSender(input *stream.ByteStream, isn Wrap32, initialRTOMs uint64) *Sender {
	return &Sender{
		input:  input,
		isn:    isn,
		timer:  NewRetransmissionTimer(initialRTOMs),
		window: 1, // 还没收到任何通告时，只允许发出 SYN 这一个序号
	}
}

// Input 返回输入流（应用层往里写字节、写完后关闭它）。
func (s *Sender) Input() *stream.ByteStream {
	return s.input
}

// Push 尽量把输入流里的字节切成段发出去（受接收窗口限制）。
// 每产生一个段就调用一次 transmit。
func (s *Sender) Push(transmit func(wire.SenderMessage)) {
	// 第一件事永远是发 SYN（它独占一个段，不占载荷）
	if !s.synSent {
		s.synSent = true
		s.send(wire.SenderMessage{Seqno: uint32(s.isn), SYN: true}, transmit)
	}

	// 窗口为 0 时按 1 处理：试探性地发一个字节，
	// 防止"窗口更新"的确认丢失后双方干等（零窗口探测）。
	window := uint64(s.window)
	if window == 0 {
		window = 1
	}

	for s.ackAbs+window > s.nextAbs {
		room := s.ackAbs + window - s.nextAbs // 还能占用的序号数
		n := min64(room, MaxPayloadSize)
		payload := s.input.Read(min64(n, s.input.BytesBuffered()))

		msg := wire.SenderMessage{
			Seqno:   uint32(Wrap(s.nextAbs, s.isn)),
			Payload: payload,
		}
		// 输入流已关闭且数据已读尽：给这个段带上 FIN（如果窗口还容得下）
		if !s.finSent && s.input.IsClosed() && s.input.BytesBuffered() == 0 &&
			uint64(len(payload))+1 <= room {
			msg.FIN = true
			s.finSent = true
		}
		if len(payload) == 0 && !msg.FIN {
			break // 没东西可发
		}
		s.send(msg, transmit)
	}
}

// Receive 处理对方接收方回来的消息（确认号 + 窗口）。
// 注意：它只更新状态，不发段；窗口打开后要再次调用 Push 才会继续发数据。
func (s *Sender) Receive(msg wire.ReceiverMessage) {
	if msg.RST {
		s.input.SetError()
		return
	}
	s.window = msg.WindowSize
	if !msg.AcknoSet {
		return
	}
	ackAbs := Wrap32(msg.Ackno).Unwrap(s.isn, s.nextAbs)
	if ackAbs > s.nextAbs {
		return // 确认了尚未发送的序号：非法，忽略
	}
	if ackAbs <= s.ackAbs {
		return // 重复或陈旧的确认：没有新信息（窗口已在上文更新）
	}
	s.ackAbs = ackAbs

	// 移除已被完全确认的段
	for len(s.outstanding) > 0 {
		first := s.outstanding[0]
		if first.absSeq+first.msg.SeqLen() <= ackAbs {
			s.inFlight -= first.msg.SeqLen()
			s.outstanding = s.outstanding[1:]
		} else {
			break
		}
	}

	// 收到了新确认：RTO 恢复初始值，连续重传计数清零，重新计时
	s.timer.RestoreRTO()
	s.consecRetx = 0
	if s.inFlight == 0 {
		s.timer.Stop()
	} else {
		s.timer.Reset()
	}
}

// Tick 告诉发送方时间过去了 ms 毫秒；必要时触发超时重传。
func (s *Sender) Tick(ms uint64, transmit func(wire.SenderMessage)) {
	s.timer.Tick(ms)
	if !s.timer.Expired() || len(s.outstanding) == 0 {
		return
	}
	// 超时：只重传最早的未确认段
	transmit(s.outstanding[0].msg)
	s.consecRetx++
	if s.window > 0 {
		s.timer.DoubleRTO() // 零窗口探测不做 RTO 退避
	} else {
		s.timer.Reset()
	}
}

// MakeEmptyMessage 生成一个不占序号的空段（用于纯 ACK）。
// 若输入流出过错，置 RST 标志。
func (s *Sender) MakeEmptyMessage() wire.SenderMessage {
	return wire.SenderMessage{
		Seqno: uint32(Wrap(s.nextAbs, s.isn)),
		RST:   s.input.HasError(),
	}
}

// SequenceNumbersInFlight 返回已发出但尚未被确认的序号总数。
func (s *Sender) SequenceNumbersInFlight() uint64 {
	return s.inFlight
}

// ConsecutiveRetransmissions 返回连续重传次数。
func (s *Sender) ConsecutiveRetransmissions() uint64 {
	return s.consecRetx
}

// send 发出一个段并登记为未确认。
func (s *Sender) send(msg wire.SenderMessage, transmit func(wire.SenderMessage)) {
	abs := s.nextAbs
	s.nextAbs += msg.SeqLen()
	s.inFlight += msg.SeqLen()
	s.outstanding = append(s.outstanding, outstandingSegment{msg: msg, absSeq: abs})
	if s.inFlight == msg.SeqLen() {
		s.timer.Start() // 从"无在途"到"有在途"，启动定时器
	}
	transmit(msg)
}

func min64(a, b uint64) uint64 {
	if a < b {
		return a
	}
	return b
}
