package tcp

// RetransmissionTimer 是 TCP 发送方的重传定时器（课程提供的现成组件）。
//
// 工作方式：发出一个段后启动；每过 1ms 累计一次；累计到 RTO
// （Retransmission Timeout，重传超时时间）就判定"超时"，发送方重传
// 最早的未确认段，并把 RTO 翻倍（指数退避——网络越堵，问得越克制）。
// 收到新的确认后，RTO 恢复初始值并重新计时。
type RetransmissionTimer struct {
	initialRTO uint64 // 初始 RTO（毫秒）
	rto        uint64 // 当前 RTO（可能已被指数退避放大）
	elapsed    uint64 // 距上次重置经过的毫秒数
	active     bool
}

// NewRetransmissionTimer 创建定时器，initialRTO 单位毫秒。
func NewRetransmissionTimer(initialRTO uint64) *RetransmissionTimer {
	return &RetransmissionTimer{initialRTO: initialRTO, rto: initialRTO}
}

// Start 启动（或重启）定时器。
func (t *RetransmissionTimer) Start() {
	t.active = true
	t.elapsed = 0
}

// Stop 停止定时器。
func (t *RetransmissionTimer) Stop() {
	t.active = false
	t.elapsed = 0
}

// Tick 告诉定时器时间过去了 ms 毫秒。
func (t *RetransmissionTimer) Tick(ms uint64) {
	if t.active {
		t.elapsed += ms
	}
}

// Expired 报告是否已超时（累计时间达到当前 RTO）。
func (t *RetransmissionTimer) Expired() bool {
	return t.active && t.elapsed >= t.rto
}

// Reset 清零累计时间（RTO 不变）。
func (t *RetransmissionTimer) Reset() {
	t.elapsed = 0
}

// DoubleRTO 把当前 RTO 翻倍（指数退避）并清零累计时间。
func (t *RetransmissionTimer) DoubleRTO() {
	t.rto *= 2
	t.elapsed = 0
}

// RestoreRTO 把 RTO 恢复为初始值并清零累计时间。
func (t *RetransmissionTimer) RestoreRTO() {
	t.rto = t.initialRTO
	t.elapsed = 0
}
