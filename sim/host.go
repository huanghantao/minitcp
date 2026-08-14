package sim

import (
	"minitcp/wire"
)

// Host 是一台"完整的主机"：TCP 协议栈（Peer）+ 网络接口 + IP 地址。
// 它把 TCP 层和 IP 层粘起来：
//
//	出方向：Peer 产出的 TCP 段 → 包进 IPv4 数据报 → 交给网络接口发给默认网关
//	入方向：网络接口收到的 IPv4 数据报 → 解出 TCP 段 → 交给 Peer
type Host[I Iface] struct {
	IP      wire.IPv4Address
	Gateway wire.IPv4Address // 默认网关（简化：所有出站流量都发给网关）
	Peer    *Peer
	Iface   I
}

// NewHost 组装一台主机。peer 的 LocalIP 应与 iface 的 IP 一致。
func NewHost[I Iface](ip, gateway wire.IPv4Address, peer *Peer, iface I) *Host[I] {
	return &Host[I]{IP: ip, Gateway: gateway, Peer: peer, Iface: iface}
}

// PumpNet 在 TCP 层和 IP 层之间搬运一次数据：
// 先收下行的数据报（可能触发 ACK），再把待发的段发出去。
func (h *Host[I]) PumpNet() {
	for _, d := range h.Iface.DrainReceived() {
		if d.Header.Protocol != wire.ProtocolTCP {
			continue
		}
		seg, err := wire.ParseTCPSegment(d.Payload, d.Header.Src, d.Header.Dst)
		if err != nil {
			continue // 校验和不对：丢弃（对方会重传）
		}
		h.Peer.Receive(seg)
	}
	for _, seg := range h.Peer.TakeSegments() {
		d := wire.IPv4Datagram{
			Header: wire.IPv4Header{
				TTL:      64,
				Protocol: wire.ProtocolTCP,
				Src:      h.IP,
				Dst:      h.Peer.RemoteIP,
			},
			Payload: seg.Serialize(),
		}
		h.Iface.SendDatagram(d, h.Gateway)
	}
}

// Tick 推进主机的时钟（TCP 重传定时器 + 网络接口的 ARP 计时器）。
func (h *Host[I]) Tick(ms uint64) {
	h.Peer.Tick(ms)
	h.Iface.Tick(ms)
}
