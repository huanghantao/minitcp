package tcp

import (
	"math"
	"testing"
)

func TestWrap(t *testing.T) {
	if got := Wrap(0, Wrap32(19)); got != Wrap32(19) {
		t.Fatalf("Wrap(0, 19) = %d", got)
	}
	if got := Wrap(1, Wrap32(19)); got != Wrap32(20) {
		t.Fatalf("Wrap(1, 19) = %d", got)
	}
	// 回绕：2^32-1 之后回到 0
	if got := Wrap(math.MaxUint32, Wrap32(19)); got != Wrap32(18) {
		t.Fatalf("Wrap(2^32-1, 19) = %d, want 18", got)
	}
	if got := Wrap(math.MaxUint32+1, Wrap32(19)); got != Wrap32(19) {
		t.Fatalf("Wrap(2^32, 19) = %d, want 19", got)
	}
}

func TestUnwrap(t *testing.T) {
	const max32 = uint64(math.MaxUint32)
	cases := []struct {
		w          Wrap32
		zero       Wrap32
		checkpoint uint64
		want       uint64
	}{
		{Wrap32(1), Wrap32(0), 0, 1},
		{Wrap32(1), Wrap32(0), max32, (1 << 32) + 1},
		{Wrap32(math.MaxUint32 - 1), Wrap32(0), 3 * (1 << 32), 3*(1<<32) - 2},
		{Wrap32(math.MaxUint32 - 10), Wrap32(0), 3 * (1 << 32), 3*(1<<32) - 11},
		{Wrap32(math.MaxUint32), Wrap32(10), 3 * (1 << 32), 3*(1<<32) - 11},
		{Wrap32(math.MaxUint32), Wrap32(0), 0, max32},
		{Wrap32(16), Wrap32(16), 0, 0},
		{Wrap32(15), Wrap32(16), 0, max32},
		{Wrap32(0), Wrap32(math.MaxInt32), 0, uint64(math.MaxInt32) + 2},
		{Wrap32(math.MaxUint32), Wrap32(math.MaxInt32), 0, 1 << 31},
	}
	for _, c := range cases {
		if got := c.w.Unwrap(c.zero, c.checkpoint); got != c.want {
			t.Fatalf("Wrap32(%d).Unwrap(%d, %d) = %d, want %d",
				uint32(c.w), uint32(c.zero), c.checkpoint, got, c.want)
		}
	}
}

func TestWrapUnwrapRoundTrip(t *testing.T) {
	// 任意绝对序号，wrap 再 unwrap（checkpoint 取自身）必须回到自身
	const max32 = uint64(math.MaxUint32)
	for _, n := range []uint64{0, 1, max32 - 1, max32, max32 + 1, max32 + 2, 2*max32 - 1, 2 * max32, 2*max32 + 1, 3 * max32} {
		got := Wrap(n, Wrap32(19)).Unwrap(Wrap32(19), n)
		if got != n {
			t.Fatalf("round trip(%d) = %d", n, got)
		}
	}
}

func TestAdd(t *testing.T) {
	if got := Wrap32(math.MaxUint32).Add(2); got != Wrap32(1) {
		t.Fatalf("(2^32-1)+2 = %d, want 1", got)
	}
}
