package tcp

import (
	"minitcp/lab/stream"
	"minitcp/wire"
)

const (
	// MaxPayloadSize 是单个段最多携带的载荷字节数（对应真实世界的 MSS）。
	MaxPayloadSize = 1452
	// MaxRetxAttempts 是最大连续重传次数，超过后应当放弃这条连接。
	MaxRetxAttempts = 8
)

// Sender 是 TCP 的发送方：从输入流里读出字节，切成段发出去；
// 没收到确认就超时重传。
//
// 它要回答的问题：
//  1. 现在还能发多少？（接收窗口许可，窗口为 0 时按 1 试探）
//  2. 发出的段对方收到了吗？（跟踪确认号，移除被完全确认的段）
//  3. 等太久没收到确认怎么办？（超时重传最早的未确认段，RTO 指数退避；
//     但零窗口探测不做退避）
//
// 状态提示：SYN/FIN 发了吗、下一个待分配的绝对序号、对方确认到哪了、
// 最新窗口、已发未确认的段队列、在途序号数、连续重传次数……
type Sender struct {
	input *stream.ByteStream
	isn   Wrap32
	timer *RetransmissionTimer
	// TODO: 添加你需要的其他字段
}

// NewSender 创建一个发送方：从 input 读字节，isn 是本端的初始序号，
// initialRTOMs 是初始重传超时（毫秒）。
//
// 注意：还没收到任何窗口通告时，窗口按 1 处理（只够发出 SYN）。
func NewSender(input *stream.ByteStream, isn Wrap32, initialRTOMs uint64) *Sender {
	return &Sender{
		input: input,
		isn:   isn,
		timer: NewRetransmissionTimer(initialRTOMs),
		// TODO: 初始化你的字段
	}
}

// Input 返回输入流（应用层往里写字节、写完后关闭它）。
func (s *Sender) Input() *stream.ByteStream {
	return s.input
}

// Push 尽量把输入流里的字节切成段发出去（受接收窗口限制）。
// 每产生一个段就调用一次 transmit。
//
// 提示：
//   - 第一件事永远是发 SYN（独占一个段）；
//   - 之后按"窗口还剩多少序号空间"循环切段，单段载荷 ≤ MaxPayloadSize；
//   - 输入流已关闭且数据读尽时，给最后一个段带上 FIN（FIN 也占窗口空间）；
//   - 每发一个段：登记到未确认队列、启动定时器。
func (s *Sender) Push(transmit func(wire.SenderMessage)) {
	panic("TODO: 实现 Push")
}

// Receive 处理对方接收方回来的消息（确认号 + 窗口）。
// 注意：它只更新状态，不发段；窗口打开后要再次调用 Push 才会继续发数据。
//
// 提示：
//   - RST：给输入流标记错误；
//   - 窗口总是更新；确认号要 Unwrap 成绝对序号再比较；
//   - 确认了尚未发送的序号、重复/陈旧的确认：忽略（但窗口已更新）；
//   - 新的确认：移除被完全确认的段、RTO 恢复初始值、连续重传清零、
//     还有在途段就重启定时器，没有就停掉。
func (s *Sender) Receive(msg wire.ReceiverMessage) {
	panic("TODO: 实现 Receive")
}

// Tick 告诉发送方时间过去了 ms 毫秒；必要时触发超时重传。
//
// 提示：超时只重传最早的未确认段；窗口 > 0 时 RTO 翻倍（指数退避），
// 窗口为 0（零窗口探测）时不退避。
func (s *Sender) Tick(ms uint64, transmit func(wire.SenderMessage)) {
	panic("TODO: 实现 Tick")
}

// MakeEmptyMessage 生成一个不占序号的空段（用于纯 ACK）。
// 若输入流出过错，置 RST 标志。
func (s *Sender) MakeEmptyMessage() wire.SenderMessage {
	panic("TODO: 实现 MakeEmptyMessage")
}

// SequenceNumbersInFlight 返回已发出但尚未被确认的序号总数。
func (s *Sender) SequenceNumbersInFlight() uint64 {
	panic("TODO: 实现 SequenceNumbersInFlight")
}

// ConsecutiveRetransmissions 返回连续重传次数。
func (s *Sender) ConsecutiveRetransmissions() uint64 {
	panic("TODO: 实现 ConsecutiveRetransmissions")
}
