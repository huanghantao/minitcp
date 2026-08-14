package sim

import (
	"math/rand"

	"minitcp/wire"
)

// Iface 是 sim 需要的网络接口最小接口。
// reference/netif.Interface 和 lab/netif.Interface 都天然满足它。
type Iface interface {
	comparable // Medium 需要比较接口实例来排除发送者
	Name() string
	SendDatagram(d wire.IPv4Datagram, nextHop wire.IPv4Address)
	RecvFrame(f wire.EthernetFrame)
	Tick(ms uint64)
	DrainReceived() []wire.IPv4Datagram
}

// Medium 是一个共享以太网段（想象成一台交换机/一条总线）：
// 任何接口发到段上的帧，段上其他所有接口都会收到。
//
// 它是泛型：既能装 reference 实现的接口，也能装 lab 实现的接口。
// 通过可选的丢包/损坏率，可以模拟一条"不靠谱的链路"。
type Medium[I Iface] struct {
	name        string
	ifaces      []I
	lossRate    float64 // 帧丢失概率 [0,1)
	corruptRate float64 // 帧损坏概率 [0,1)（随机翻转载荷一个字节）
	rng         *rand.Rand
	// Stats 记录链路上的传输情况，供实验和测试断言
	Stats MediumStats
}

// MediumStats 统计链路上发生过的事。
type MediumStats struct {
	FramesSent      uint64 // 成功交付的帧数
	FramesLost      uint64 // 被丢掉的帧数
	FramesCorrupted uint64 // 被损坏的帧数
}

// NewMedium 创建一个共享网段。lossRate/corruptRate 传 0 表示完美链路。
func NewMedium[I Iface](name string, seed int64, lossRate, corruptRate float64) *Medium[I] {
	return &Medium[I]{
		name:        name,
		lossRate:    lossRate,
		corruptRate: corruptRate,
		rng:         rand.New(rand.NewSource(seed)),
	}
}

// Attach 把一个网络接口接到这个网段上。
func (m *Medium[I]) Attach(i I) {
	m.ifaces = append(m.ifaces, i)
}

// Transmit 实现 netif.OutputPort：把帧交付给段上除发送者外的所有接口。
func (m *Medium[I]) Transmit(sender I, frame wire.EthernetFrame) {
	for _, i := range m.ifaces {
		if i == sender {
			continue
		}
		if m.rng.Float64() < m.lossRate {
			m.Stats.FramesLost++
			continue
		}
		f := frame
		if len(f.Payload) > 0 && m.rng.Float64() < m.corruptRate {
			// 损坏载荷中的一个字节（对端的校验和会发现并丢弃）
			f.Payload = append([]byte(nil), frame.Payload...)
			f.Payload[m.rng.Intn(len(f.Payload))] ^= 0xff
			m.Stats.FramesCorrupted++
		}
		i.RecvFrame(f)
		m.Stats.FramesSent++
	}
}

// Tick 推进段上所有接口的时钟。
func (m *Medium[I]) Tick(ms uint64) {
	for _, i := range m.ifaces {
		i.Tick(ms)
	}
}
