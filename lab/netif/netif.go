// Package netif 是 Week 5 的战场：NetworkInterface（网络接口）。
//
// IP 层和以太网层之间的翻译官：
//
//	往外发：拿到 IP 数据报和下一跳 IP，查 ARP 缓存得到 MAC，包成以太网帧发出；
//	        不知道 MAC 就先广播 ARP 请求、把数据报排队（5 秒内不重复询问）。
//	往里收：收到以太网帧，是 IPv4 就交给上层队列，是 ARP 就学习映射/应答请求。
//	ARP 缓存 30 秒过期。
//
// 测试：go test ./lab/netif/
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

// OutputPort 是网络接口的"物理出口"：帧最终通过它发到链路上（课程提供实现）。
type OutputPort interface {
	Transmit(sender *Interface, frame wire.EthernetFrame)
}

// Interface 是一个网络接口：一个 MAC 地址 + 一个 IP 地址 + 一个出口。
//
// 时间由外部驱动：所有"过了多久"都靠 Tick 推进，不读真实时钟。
//
// 状态提示：ARP 缓存（IP→MAC+过期时刻）、按下一跳分组的待发送数据报队列、
// 每个目标上次发 ARP 请求的时刻、已收到待取走的数据报、当前时刻……
type Interface struct {
	name string
	port OutputPort
	eth  wire.EthernetAddress
	ip   wire.IPv4Address
	// TODO: 添加你需要的其他字段
}

// New 创建一个网络接口。
func New(name string, port OutputPort, eth wire.EthernetAddress, ip wire.IPv4Address) *Interface {
	return &Interface{
		name: name,
		port: port,
		eth:  eth,
		ip:   ip,
		// TODO: 初始化你的字段
	}
}

// Name 返回接口名（调试用）。
func (i *Interface) Name() string { return i.name }

// EthernetAddress 返回接口的 MAC 地址。
func (i *Interface) EthernetAddress() wire.EthernetAddress { return i.eth }

// IPAddress 返回接口的 IP 地址。
func (i *Interface) IPAddress() wire.IPv4Address { return i.ip }

// SendDatagram 发送一个 IP 数据报到下一跳（nextHop 是下一跳的 IP）。
func (i *Interface) SendDatagram(d wire.IPv4Datagram, nextHop wire.IPv4Address) {
	panic("TODO: 实现 SendDatagram")
}

// RecvFrame 处理收到的以太网帧。
//
// 提示：
//   - 目的 MAC 既不是我、也不是广播的帧：忽略；
//   - IPv4 帧：解析后进入接收队列；
//   - ARP 帧：学习发送方映射（请求和应答都学），冲刷对应的等待队列；
//     若请求问的是我的 IP，单播回复我的 MAC。
func (i *Interface) RecvFrame(f wire.EthernetFrame) {
	panic("TODO: 实现 RecvFrame")
}

// Tick 推进接口时钟 ms 毫秒，并清理过期的 ARP 缓存。
func (i *Interface) Tick(ms uint64) {
	panic("TODO: 实现 Tick")
}

// DrainReceived 取走所有已收到的 IP 数据报（返回后内部队列清空）。
func (i *Interface) DrainReceived() []wire.IPv4Datagram {
	panic("TODO: 实现 DrainReceived")
}
