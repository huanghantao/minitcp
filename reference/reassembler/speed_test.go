package reassembler

import (
	"testing"
	"time"

	"minitcp/reference/stream"
)

// TestSpeed 对应 CS144 的 reassembler_speed_test：
// 大量顺序碎片快速重组，不能出现病态的平方级开销。
func TestSpeed(t *testing.T) {
	const total = 64 << 20 // 64MB
	const segLen = 1452    // 模拟真实 TCP 段大小
	ra := New(stream.New(1 << 22))
	seg := make([]byte, segLen)
	start := time.Now()
	out := ra.Output()
	for i := uint64(0); i*segLen < total; i++ {
		n := uint64(segLen)
		if remain := total - i*segLen; remain < n { // 最后一个不满 1452 的碎片
			n = remain
		}
		ra.Insert(i*segLen, seg[:n], false)
		// 输出流容量有限，模拟读方随时读走，窗口才能继续向前
		if out.BytesBuffered() > 1<<21 {
			out.Read(out.BytesBuffered())
		}
	}
	out.Read(out.BytesBuffered())
	ra.Insert(total, nil, true)
	elapsed := time.Since(start)
	t.Logf("reassembled %d MB in %v (%.1f MB/s)", total>>20, elapsed, float64(total)/(1<<20)/elapsed.Seconds())
	if elapsed > 10*time.Second {
		t.Fatalf("too slow: %v", elapsed)
	}
	if !out.IsFinished() {
		t.Fatal("stream should be finished")
	}
}
