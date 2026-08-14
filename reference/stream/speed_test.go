package stream

import (
	"testing"
	"time"
)

// TestSpeed 对应 CS144 的 byte_stream_speed_test：
// 大容量下高速推入/取走，实现不能出现病态的平方级开销。
func TestSpeed(t *testing.T) {
	const capacity = 1 << 20     // 1MB 容量
	const total = 200 * capacity // 总共过手 200MB
	s := New(capacity)
	chunk := make([]byte, 1<<16) // 64KB 一块
	start := time.Now()
	remaining := uint64(total)
	for remaining > 0 {
		n := s.Push(chunk)
		if n == 0 { // 满了就读走一块再继续
			s.Read(uint64(len(chunk)))
			continue
		}
		remaining -= uint64(n)
		s.Read(s.BytesBuffered())
	}
	elapsed := time.Since(start)
	t.Logf("moved %d MB in %v (%.1f MB/s)", total>>20, elapsed, float64(total)/(1<<20)/elapsed.Seconds())
	if elapsed > 10*time.Second {
		t.Fatalf("too slow: %v", elapsed)
	}
}
