// Package netif 实现课程的第五个组件：NetworkInterface（网络接口）。
//
// 它是 IP 层（互联网层）和以太网层（链路层）之间的翻译官：
//
//	往外发：拿到一个 IP 数据报和下一跳 IP，查 ARP 缓存得到下一跳的 MAC，
//	        包成以太网帧发出；不知道 MAC 就先广播 ARP 请求、把数据报排队。
//	往里收：收到以太网帧，是 IPv4 就交给上层，是 ARP 就学习/应答。
//
// 真实世界里它对应你电脑里的网卡驱动 + ARP 模块。
package netif

import (
	"minitcp/wire"
)

// ARP 相关的两个时间常数（毫秒）：
const (
	// ARPEntryTTLms 是 ARP 缓存条目的寿命：学到的映射 30 秒后过期。
	ARPEntryTTLms = 30 * 1000
	// ARPRetryIntervalMs 是对同一目标重发 ARP 请求的最小间隔：5 秒。
	ARPRetryIntervalMs = 5 * 1000
)

// OutputPort 是网络接口的"物理出口"：帧最终通过它发到链路上。
// 由使用方实现（测试里是收集帧的假端口，实验里是共享链路模拟器）。
type OutputPort interface {
	Transmit(sender *Interface, frame wire.EthernetFrame)
}

// arpEntry 是一条 ARP 缓存：IP → MAC 的映射及其过期时刻。
type arpEntry struct {
	eth    wire.EthernetAddress
	expiry uint64
}

// pendingQueue 是"等 ARP 结果"的数据报队列（按下一跳 IP 分组）。
type pendingQueue struct {
	datagrams   []wire.IPv4Datagram
	lastARP     uint64 // 上次发 ARP 请求的时刻
	arpInFlight bool   // 是否已发过 ARP 请求
}

// Interface 是一个网络接口：一个 MAC 地址 + 一个 IP 地址 + 一个出口。
//
// 时间由外部驱动：所有"过了多久"都靠 Tick 推进，不读真实时钟，
// 这样测试是确定性的。
type Interface struct {
	name string
	port OutputPort
	eth  wire.EthernetAddress
	ip   wire.IPv4Address

	received []wire.IPv4Datagram // 收到待上层取走的 IP 数据报

	arpCache map[wire.IPv4Address]arpEntry
	waiting  map[wire.IPv4Address]*pendingQueue

	now uint64 // 当前时刻（毫秒，从 0 开始由 Tick 推进）
}

// New 创建一个网络接口。
func New(name string, port OutputPort, eth wire.EthernetAddress, ip wire.IPv4Address) *Interface {
	return &Interface{
		name:     name,
		port:     port,
		eth:      eth,
		ip:       ip,
		arpCache: make(map[wire.IPv4Address]arpEntry),
		waiting:  make(map[wire.IPv4Address]*pendingQueue),
	}
}

// Name 返回接口名（调试用）。
func (i *Interface) Name() string { return i.name }

// EthernetAddress 返回接口的 MAC 地址。
func (i *Interface) EthernetAddress() wire.EthernetAddress { return i.eth }

// IPAddress 返回接口的 IP 地址。
func (i *Interface) IPAddress() wire.IPv4Address { return i.ip }

// SendDatagram 发送一个 IP 数据报到下一跳（nextHop 是下一跳的 IP）。
// 若已知下一跳的 MAC，直接包帧发出；否则先把数据报排队，必要时发 ARP 请求。
func (i *Interface) SendDatagram(d wire.IPv4Datagram, nextHop wire.IPv4Address) {
	if entry, ok := i.arpCache[nextHop]; ok && i.now < entry.expiry {
		i.transmitIPv4Frame(d, entry.eth)
		return
	}
	// 不知道下一跳的 MAC：排队等 ARP 结果
	q := i.waiting[nextHop]
	if q == nil {
		q = &pendingQueue{}
		i.waiting[nextHop] = q
	}
	q.datagrams = append(q.datagrams, d)
	// 5 秒内不重复发 ARP 请求
	if !q.arpInFlight || i.now-q.lastARP >= ARPRetryIntervalMs {
		i.sendARPRequest(nextHop)
		q.lastARP = i.now
		q.arpInFlight = true
	}
}

// RecvFrame 处理收到的以太网帧。
func (i *Interface) RecvFrame(f wire.EthernetFrame) {
	// 不是发给我们的帧（目的既不是我，也不是广播）：忽略
	if f.Header.Dst != i.eth && !f.Header.Dst.IsBroadcast() {
		return
	}
	switch f.Header.Type {
	case wire.EtherTypeIPv4:
		if d, err := wire.ParseIPv4Datagram(f.Payload); err == nil {
			i.received = append(i.received, d)
		}
	case wire.EtherTypeARP:
		m, err := wire.ParseARPMessage(f.Payload)
		if err != nil || !m.Supported() {
			return
		}
		// 无论请求还是应答，发送方的映射都值得学习
		i.learn(m.SenderIP, m.SenderEthernet)
		// 问的是我们持有的 IP：单播回复我们的 MAC
		if m.Opcode == wire.ARPOpcodeRequest && m.TargetIP == i.ip {
			i.sendARPReply(m.SenderIP, m.SenderEthernet)
		}
	}
}

// Tick 推进接口时钟 ms 毫秒，并清理过期的 ARP 缓存。
func (i *Interface) Tick(ms uint64) {
	i.now += ms
	for ip, e := range i.arpCache {
		if i.now >= e.expiry {
			delete(i.arpCache, ip)
		}
	}
}

// DrainReceived 取走所有已收到的 IP 数据报（返回后内部队列清空）。
func (i *Interface) DrainReceived() []wire.IPv4Datagram {
	out := i.received
	i.received = nil
	return out
}

// learn 记录一条 IP → MAC 映射，并把等它的数据报全部发出。
func (i *Interface) learn(ip wire.IPv4Address, eth wire.EthernetAddress) {
	i.arpCache[ip] = arpEntry{eth: eth, expiry: i.now + ARPEntryTTLms}
	if q, ok := i.waiting[ip]; ok {
		for _, d := range q.datagrams {
			i.transmitIPv4Frame(d, eth)
		}
		delete(i.waiting, ip)
	}
}

// transmitIPv4Frame 把 IP 数据报包成以太网帧发给 dstEth。
func (i *Interface) transmitIPv4Frame(d wire.IPv4Datagram, dstEth wire.EthernetAddress) {
	i.port.Transmit(i, wire.EthernetFrame{
		Header: wire.EthernetHeader{
			Dst:  dstEth,
			Src:  i.eth,
			Type: wire.EtherTypeIPv4,
		},
		Payload: d.Serialize(),
	})
}

// makeARP 构造一条ARP消息（请求/应答共用）。
func (i *Interface) makeARP(opcode uint16, targetIP wire.IPv4Address, targetEth wire.EthernetAddress) wire.ARPMessage {
	return wire.ARPMessage{
		HardwareType:     wire.ARPHardwareTypeEthernet,
		ProtocolType:     wire.EtherTypeIPv4,
		HardwareAddrSize: 6,
		ProtocolAddrSize: 4,
		Opcode:           opcode,
		SenderEthernet:   i.eth,
		SenderIP:         i.ip,
		TargetEthernet:   targetEth,
		TargetIP:         targetIP,
	}
}

// sendARPRequest 广播询问：谁持有 targetIP？
func (i *Interface) sendARPRequest(targetIP wire.IPv4Address) {
	m := i.makeARP(wire.ARPOpcodeRequest, targetIP, wire.EthernetAddress{})
	i.port.Transmit(i, wire.EthernetFrame{
		Header: wire.EthernetHeader{
			Dst:  wire.BroadcastEthernetAddress,
			Src:  i.eth,
			Type: wire.EtherTypeARP,
		},
		Payload: m.Serialize(),
	})
}

// sendARPReply 单播回复：targetIP 的持有者是我们，MAC 是 i.eth。
func (i *Interface) sendARPReply(targetIP wire.IPv4Address, targetEth wire.EthernetAddress) {
	m := i.makeARP(wire.ARPOpcodeReply, targetIP, targetEth)
	i.port.Transmit(i, wire.EthernetFrame{
		Header: wire.EthernetHeader{
			Dst:  targetEth,
			Src:  i.eth,
			Type: wire.EtherTypeARP,
		},
		Payload: m.Serialize(),
	})
}
