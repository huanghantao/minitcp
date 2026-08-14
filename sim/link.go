package sim

import (
	"math/rand"

	"minitcp/wire"
)

// LinkConfig 描述一条直连链路的特性。
type LinkConfig struct {
	DelayMs  uint64  // 单向时延（毫秒）
	LossRate float64 // 丢包概率 [0,1)，0 表示不丢
	Seed     int64   // 随机种子（固定则行为完全确定）
}

// inflight 是链路上正在传输的一个段。
type inflight struct {
	deliverAt uint64
	to        *Peer
	seg       wire.TCPSegment
}

// Link 是直连两台 Peer 的一根"网线"：段从这头到那头要经历时延，
// 还可能随机丢失（丢了就靠 TCP 重传救回来）。
type Link struct {
	A, B    *Peer
	cfg     LinkConfig
	rng     *rand.Rand
	now     uint64
	pending []inflight
}

// NewLink 用 cfg 描述的特性连接 a 和 b。
func NewLink(a, b *Peer, cfg LinkConfig) *Link {
	return &Link{
		A:   a,
		B:   b,
		cfg: cfg,
		rng: rand.New(rand.NewSource(cfg.Seed)),
	}
}

// Now 返回链路时钟（毫秒）。
func (l *Link) Now() uint64 { return l.now }

// Step 让时间前进 ms 毫秒：推进两端的重传定时器、
// 搬运新产生的段（施加丢包与时延）、交付到期的段。
func (l *Link) Step(ms uint64) {
	l.now += ms
	l.A.Tick(ms)
	l.B.Tick(ms)
	l.pump()
	var remain []inflight
	for _, p := range l.pending {
		if p.deliverAt <= l.now {
			p.to.Receive(p.seg)
		} else {
			remain = append(remain, p)
		}
	}
	l.pending = remain
	l.pump() // 接收动作可能产生新的 ACK/数据
}

// pump 把两端 outbox 里的段搬进链路（随机丢弃一部分）。
func (l *Link) pump() {
	l.pumpOne(l.A, l.B)
	l.pumpOne(l.B, l.A)
}

func (l *Link) pumpOne(from, to *Peer) {
	for _, seg := range from.TakeSegments() {
		if l.rng.Float64() < l.cfg.LossRate {
			continue // 这个段丢在了路上
		}
		l.pending = append(l.pending, inflight{
			deliverAt: l.now + l.cfg.DelayMs,
			to:        to,
			seg:       seg,
		})
	}
}
