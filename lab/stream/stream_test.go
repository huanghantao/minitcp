package stream

import (
	"math/rand"
	"testing"
)

// 测试辅助：期望接下来能读出 want 这些字节（通过 Read 取走）
func expectRead(t *testing.T, s *ByteStream, want string) {
	t.Helper()
	got := s.Read(uint64(len(want)))
	if string(got) != want {
		t.Fatalf("Read() = %q, want %q", got, want)
	}
}

func TestBasics(t *testing.T) {
	s := New(15)

	// 初始状态：没关闭、没结束、什么都不能读
	if s.IsFinished() || s.IsClosed() || s.BytesBuffered() != 0 {
		t.Fatal("fresh stream should be open and empty")
	}

	// 推入一些字节
	if n := s.Push([]byte("cat")); n != 3 {
		t.Fatalf("Push accepted %d bytes, want 3", n)
	}
	if s.IsFinished() || s.IsClosed() {
		t.Fatal("stream should not be finished or closed after push")
	}
	if s.BytesBuffered() != 3 || s.BytesPushed() != 3 || s.BytesPopped() != 0 {
		t.Fatal("counters wrong after push")
	}

	// Peek 不取走字节
	if got := s.Peek(); string(got) != "cat" {
		t.Fatalf("Peek() = %q", got)
	}
	if s.BytesBuffered() != 3 {
		t.Fatal("Peek should not consume")
	}

	// Pop 取走字节
	s.Pop(1)
	if got := s.Peek(); string(got) != "at" {
		t.Fatalf("Peek() after Pop = %q", got)
	}
	if s.BytesBuffered() != 2 || s.BytesPopped() != 1 {
		t.Fatal("counters wrong after pop")
	}

	// 关闭后不能再"完成"——还有字节没取走
	s.Close()
	if !s.IsClosed() {
		t.Fatal("should be closed")
	}
	if s.IsFinished() {
		t.Fatal("closed but bytes remain: should not be finished")
	}

	// 取走剩余字节后，流完结
	expectRead(t, s, "at")
	if !s.IsFinished() {
		t.Fatal("all bytes consumed after close: should be finished")
	}
}

func TestCloseEmptyStream(t *testing.T) {
	s := New(3)
	s.Close()
	// 空流关闭后立刻完结
	if !s.IsFinished() {
		t.Fatal("closed empty stream should be finished")
	}
}

func TestCapacity(t *testing.T) {
	s := New(3)

	// 容量只有 3，推 5 个只能进 3 个
	if n := s.Push([]byte("abcde")); n != 3 {
		t.Fatalf("Push accepted %d, want 3", n)
	}
	if s.AvailableCapacity() != 0 {
		t.Fatal("capacity should be exhausted")
	}
	if n := s.Push([]byte("xy")); n != 0 {
		t.Fatalf("Push to full stream accepted %d, want 0", n)
	}

	// 取走 2 个，腾出 2 个位置
	s.Pop(2)
	if s.AvailableCapacity() != 2 {
		t.Fatalf("AvailableCapacity = %d, want 2", s.AvailableCapacity())
	}
	if n := s.Push([]byte("xy")); n != 2 {
		t.Fatalf("Push accepted %d, want 2", n)
	}

	// 关闭后依然可以推入剩余容量（关闭只是"不再会有新数据"的声明，
	// 但 CS144 语义里 close 之后 push 是允许的边界情况；关键是内容正确）
	s.Close()
	expectRead(t, s, "cxy")
	if !s.IsFinished() {
		t.Fatal("should be finished")
	}
	if s.BytesPushed() != 5 || s.BytesPopped() != 5 {
		t.Fatalf("pushed=%d popped=%d, want 5/5", s.BytesPushed(), s.BytesPopped())
	}
}

func TestOneWrite(t *testing.T) {
	// 一次性写入，一次性读净
	s := New(11)
	s.Push([]byte("hello world"))
	s.Close()
	if s.BytesBuffered() != 11 {
		t.Fatalf("buffered = %d", s.BytesBuffered())
	}
	expectRead(t, s, "hello world")
	if !s.IsFinished() {
		t.Fatal("should be finished")
	}
}

func TestTwoWrites(t *testing.T) {
	s := New(6)
	s.Push([]byte("abcd"))
	if n := s.Push([]byte("efgh")); n != 2 { // 只剩 2 个容量
		t.Fatalf("second Push accepted %d, want 2", n)
	}
	s.Close()
	expectRead(t, s, "abcdef")
	if !s.IsFinished() {
		t.Fatal("should be finished")
	}
}

func TestManyWritesSmallCapacity(t *testing.T) {
	// 容量为 1：写一个字节、读一个字节，交替前进
	const n = 1000
	s := New(1)
	for i := 0; i < n; i++ {
		b := []byte{byte('a' + i%26)}
		if got := s.Push(b); got != 1 {
			t.Fatalf("round %d: Push accepted %d, want 1", i, got)
		}
		got := s.Read(1)
		if string(got) != string(b) {
			t.Fatalf("round %d: Read() = %q, want %q", i, got, b)
		}
	}
	if s.BytesPushed() != n || s.BytesPopped() != n {
		t.Fatalf("pushed=%d popped=%d", s.BytesPushed(), s.BytesPopped())
	}
}

func TestStressRandom(t *testing.T) {
	// 随机写、随机读，全程核对内容，模拟真实读写节奏
	rng := rand.New(rand.NewSource(42))
	const capacity = 101
	s := New(capacity)

	var want []byte // 还没被读走的字节
	totalW, totalR := 0, 0
	for i := 0; i < 500; i++ {
		// 随机写一段
		wlen := rng.Intn(50)
		chunk := make([]byte, wlen)
		for j := range chunk {
			chunk[j] = byte(rng.Intn(256))
		}
		accepted := s.Push(chunk)
		want = append(want, chunk[:accepted]...)
		totalW += accepted

		// 随机读一段
		rlen := uint64(rng.Intn(50))
		got := s.Read(rlen)
		for j, b := range got {
			if b != want[j] {
				t.Fatalf("round %d: content mismatch at offset %d", i, j)
			}
		}
		want = want[len(got):]
		totalR += len(got)

		if int(s.BytesBuffered()) != len(want) {
			t.Fatalf("round %d: buffered=%d, want %d", i, s.BytesBuffered(), len(want))
		}
	}
	s.Close()
	rest := s.Read(s.BytesBuffered())
	for j, b := range rest {
		if b != want[j] {
			t.Fatal("final content mismatch")
		}
	}
	if !s.IsFinished() {
		t.Fatal("should be finished")
	}
	if uint64(totalW) != s.BytesPushed() || uint64(totalR+len(rest)) != s.BytesPopped() {
		t.Fatal("total counters wrong")
	}
}

func TestError(t *testing.T) {
	s := New(10)
	if s.HasError() {
		t.Fatal("no error initially")
	}
	s.SetError()
	if !s.HasError() {
		t.Fatal("error should be set")
	}
}
