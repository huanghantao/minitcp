package tcp

import (
	"minitcp/lab/reassembler"
	"minitcp/wire"
)

// Receiver 是 TCP 的接收方：把收到的 SenderMessage 翻译成流内下标，
// 交给重组器拼装字节流；并持续向对方报告确认号和接收窗口。
//
// 关键换算（Week 3 教程会讲透）：
//
//	线上序号 seqno --Unwrap(isn, checkpoint)--> 绝对序号 --减 1（SYN 占位）--> 流内下标
//
// 确认号 = 已写入字节数 + 1（SYN 占一个序号），流关闭时再 +1（FIN 占一个序号）。
// 接收窗口 = 输出流的可用容量（注意协议字段只有 16 位）。
type Receiver struct {
	ra *reassembler.Reassembler
	// TODO: 添加你需要的字段（对方的初始序号 isn、是否已收到 SYN……）
}

// NewReceiver 创建一个接收方，重组结果写入 ra 的输出流。
func NewReceiver(ra *reassembler.Reassembler) *Receiver {
	return &Receiver{ra: ra}
}

// Receive 处理一个来自对方发送方的消息。
//
// 提示：
//   - RST：给输出流标记错误；
//   - 还没收到 SYN 的段：忽略；
//   - 收到 SYN：记下 isn；
//   - checkpoint 取"下一个期望字节的绝对序号"。
func (r *Receiver) Receive(msg wire.SenderMessage) {
	panic("TODO: 实现 Receive")
}

// Send 生成回给对方发送方的消息（确认号 + 接收窗口）。
func (r *Receiver) Send() wire.ReceiverMessage {
	panic("TODO: 实现 Send")
}

// Reassembler 返回内部的重组器（供测试与组装使用）。
func (r *Receiver) Reassembler() *reassembler.Reassembler {
	return r.ra
}
