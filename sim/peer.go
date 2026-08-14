// Package sim 是课程提供的"网络模拟器"基础设施。
//
// 你的协议栈（发送方、接收方、网络接口、路由器）是生活在真空里的：
// 它们只跟消息和字节打交道。sim 负责给它们一个"世界"：
//
//	Peer   —— 把 TCP 发送方+接收方粘成一条连接的一端（应用在这里读写数据）
//	Link   —— 直连两台 Peer 的"网线"，可以有时延、会丢包（Week 7 用）
//	Medium —— 共享以太网段：一个接口发出的帧，同网段所有接口都收得到（Week 5、6、8 用）
//	Host   —— 一台完整的主机：TCP 协议栈 + 网络接口 + IP 地址（Week 8 用）
//
// 所有组件的"时间"都靠 Tick 显式推进，随机数用固定种子，
// 所以模拟是完全确定性的——测试可以精确重现每一次丢包。
package sim

import "minitcp/wire"

// ByteStream 是 sim 需要的字节流最小接口。
// reference/stream.ByteStream 和 lab/stream.ByteStream 都天然满足它。
type ByteStream interface {
	Push([]byte) int
	Close()
	IsClosed() bool
	Read(uint64) []byte
	IsFinished() bool
	BytesBuffered() uint64
	HasError() bool
	SetError()
}

// Sender 是 sim 需要的 TCP 发送方最小接口。
type Sender interface {
	Push(transmit func(wire.SenderMessage))
	Tick(ms uint64, transmit func(wire.SenderMessage))
	Receive(msg wire.ReceiverMessage)
	MakeEmptyMessage() wire.SenderMessage
	SequenceNumbersInFlight() uint64
	ConsecutiveRetransmissions() uint64
}

// Receiver 是 sim 需要的 TCP 接收方最小接口。
type Receiver interface {
	Receive(msg wire.SenderMessage)
	Send() wire.ReceiverMessage
}

// maxConsecutiveRetx 是连续重传次数上限，超过即放弃连接（发 RST）。
const maxConsecutiveRetx = 8

// Peer 是"一条 TCP 连接的一端"：应用通过它 Write/Read，
// 网络通过它 Receive/TakeSegments 收发 TCP 段。
//
// 它把三块东西粘在一起：
//   - in：应用 → 发送方的字节流（应用写入，发送方读走）
//   - out：接收方 → 应用的字节流（接收方重组，应用读走）
//   - sender/receiver：你实现的 TCP 收发双方
type Peer struct {
	LocalIP    wire.IPv4Address
	LocalPort  uint16
	RemoteIP   wire.IPv4Address
	RemotePort uint16 // 为 0 表示"还没学到对端"（服务端在收到 SYN 时学习）

	in       ByteStream
	out      ByteStream
	sender   Sender
	receiver Receiver

	outbox  []wire.TCPSegment
	aborted bool
}

// NewPeer 组装一个 Peer。remotePort 传 0 表示对端未知（服务端模式）。
func NewPeer(localIP wire.IPv4Address, localPort uint16,
	remoteIP wire.IPv4Address, remotePort uint16,
	in ByteStream, sender Sender, receiver Receiver, out ByteStream) *Peer {
	return &Peer{
		LocalIP:    localIP,
		LocalPort:  localPort,
		RemoteIP:   remoteIP,
		RemotePort: remotePort,
		in:         in,
		sender:     sender,
		receiver:   receiver,
		out:        out,
	}
}

// ---- 应用侧 ----

// Write 把应用数据写入发送流，并驱动发送方尽量发送。返回接受的字节数。
func (p *Peer) Write(data []byte) int {
	n := p.in.Push(data)
	p.sender.Push(p.collect)
	return n
}

// Close 关闭发送流（应用没数据要发了），驱动发送方发出 FIN。
func (p *Peer) Close() {
	p.in.Close()
	p.sender.Push(p.collect)
}

// Read 从接收流读出至多 n 个字节。
func (p *Peer) Read(n uint64) []byte {
	return p.out.Read(n)
}

// BytesBuffered 返回接收流里可读的字节数。
func (p *Peer) BytesBuffered() uint64 { return p.out.BytesBuffered() }

// Finished 报告接收流是否完结（对方 FIN 且数据已读尽）。
func (p *Peer) Finished() bool { return p.out.IsFinished() }

// HasError 报告连接是否出过错（RST 或放弃）。
func (p *Peer) HasError() bool { return p.in.HasError() || p.out.HasError() }

// ---- 网络侧 ----

// Receive 交付一个收到的 TCP 段。
func (p *Peer) Receive(seg wire.TCPSegment) {
	if p.aborted {
		return
	}
	// 服务端模式：从第一个段里学到对端是谁
	if p.RemotePort == 0 {
		p.RemoteIP, p.RemotePort = seg.SrcIP, seg.SrcPort
	}
	p.receiver.Receive(seg.Sender)
	p.sender.Receive(seg.Receiver)

	before := len(p.outbox)
	p.sender.Push(p.collect) // 窗口可能打开了，尽量多发
	if seg.Sender.SeqLen() > 0 && len(p.outbox) == before {
		// 收到了占序号的段（SYN/数据/FIN）却没有数据可捎带：回一个纯 ACK
		p.collect(p.sender.MakeEmptyMessage())
	}
}

// Tick 推进时钟 ms 毫秒，驱动重传定时器。
func (p *Peer) Tick(ms uint64) {
	if p.aborted {
		return
	}
	p.sender.Tick(ms, p.collect)
	if p.sender.ConsecutiveRetransmissions() > maxConsecutiveRetx {
		// 重传太多次：放弃连接，告知对端 RST
		p.aborted = true
		p.in.SetError()
		p.out.SetError()
		p.collect(p.sender.MakeEmptyMessage())
	}
}

// TakeSegments 取走所有待发出的 TCP 段。
func (p *Peer) TakeSegments() []wire.TCPSegment {
	out := p.outbox
	p.outbox = nil
	return out
}

// collect 把一个 SenderMessage 包成完整 TCP 段放进 outbox，
// 捎上接收方此刻的确认号和窗口。
func (p *Peer) collect(m wire.SenderMessage) {
	if p.RemotePort == 0 {
		return // 还不知道对端是谁，发不出去
	}
	p.outbox = append(p.outbox, wire.TCPSegment{
		SrcPort:  p.LocalPort,
		DstPort:  p.RemotePort,
		Sender:   m,
		Receiver: p.receiver.Send(),
		SrcIP:    p.LocalIP,
		DstIP:    p.RemoteIP,
	})
}
