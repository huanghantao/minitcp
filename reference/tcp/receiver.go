package tcp

import (
	"math"

	"minitcp/reference/reassembler"
	"minitcp/wire"
)

// Receiver 是 TCP 的接收方：把收到的 SenderMessage 翻译成流内下标，
// 交给重组器拼装字节流；并持续向对方报告"我接下来想要什么"（确认号）
// 和"我还能收多少"（接收窗口）。
//
// 它回答了三个问题：
//  1. 这个段里的字节属于字节流的哪个位置？（序号 → 流内下标）
//  2. 我已经连续收到了哪里？（确认号 ackno）
//  3. 我还愿意再收多少？（窗口 window size）
type Receiver struct {
	ra *reassembler.Reassembler

	isn     Wrap32 // 对方的初始序号（收到 SYN 时记下）
	haveISN bool   // 是否已经收到 SYN
}

// NewReceiver 创建一个接收方，重组结果写入 ra 的输出流。
func NewReceiver(ra *reassembler.Reassembler) *Receiver {
	return &Receiver{ra: ra}
}

// Receive 处理一个来自对方发送方的消息。
func (r *Receiver) Receive(msg wire.SenderMessage) {
	if msg.RST {
		r.ra.Output().SetError()
		return
	}
	if msg.SYN {
		r.isn = Wrap32(msg.Seqno)
		r.haveISN = true
	}
	if !r.haveISN {
		return // SYN 之前的段没有意义，忽略
	}

	// 参考点：下一个期望字节的绝对序号 = 已写入字节数 + 1（SYN 占了 0 号）
	checkpoint := r.ra.Output().BytesPushed() + 1
	// 段的第一个占用序号的绝对值（若带 SYN，则是 SYN 本身）
	absSeq := Wrap32(msg.Seqno).Unwrap(r.isn, checkpoint)
	// 载荷第一个字节的流内下标：跳过 SYN（如果本段携带的话）
	streamIndex := absSeq
	if msg.SYN {
		streamIndex++
	}
	streamIndex-- // 绝对序号 0 是 SYN，流内下标从 0 开始

	r.ra.Insert(streamIndex, msg.Payload, msg.FIN)
}

// Send 生成回给对方发送方的消息（确认号 + 接收窗口）。
func (r *Receiver) Send() wire.ReceiverMessage {
	out := r.ra.Output()
	m := wire.ReceiverMessage{
		WindowSize: windowSize(out.AvailableCapacity()),
		RST:        out.HasError(),
	}
	if r.haveISN {
		// 已写入 pushed 个字节，下一个想要的是下标 pushed，
		// 对应绝对序号 pushed+1（SYN 占了一个）。
		ack := out.BytesPushed() + 1
		if out.IsClosed() {
			ack++ // FIN 也占一个序号
		}
		m.Ackno = uint32(Wrap(ack, r.isn))
		m.AcknoSet = true
	}
	return m
}

// Reassembler 返回内部的重组器（供测试与组装使用）。
func (r *Receiver) Reassembler() *reassembler.Reassembler {
	return r.ra
}

// windowSize 把可用容量裁剪到协议允许的 16 位窗口上限。
func windowSize(available uint64) uint16 {
	if available > math.MaxUint16 {
		return math.MaxUint16
	}
	return uint16(available)
}
