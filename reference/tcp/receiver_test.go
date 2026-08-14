package tcp

import (
	"testing"

	"minitcp/reference/reassembler"
	"minitcp/reference/stream"
	"minitcp/wire"
)

// 接收方测试辅助 ---------------------------------------------------------

type recvFixture struct {
	t   *testing.T
	rx  *Receiver
	isn uint32
}

func newRecvFixture(t *testing.T, capacity uint64, isn uint32) *recvFixture {
	t.Helper()
	return &recvFixture{t: t, rx: NewReceiver(reassembler.New(stream.New(capacity))), isn: isn}
}

// arrive 模拟一个段到达（seqno 用相对 isn 的偏移表示，off 0 即 isn 本身）
func (f *recvFixture) arrive(off int32, data string, syn, fin bool) {
	f.t.Helper()
	f.rx.Receive(wire.SenderMessage{
		Seqno:   uint32(Wrap32(f.isn).Add(uint32(off))),
		SYN:     syn,
		Payload: []byte(data),
		FIN:     fin,
	})
}

func (f *recvFixture) expectAck(wantRel uint64) { // 期望的确认号（相对 isn 的偏移）
	f.t.Helper()
	m := f.rx.Send()
	if !m.AcknoSet {
		f.t.Fatal("expected ackno to be set")
	}
	if want := uint32(Wrap(wantRel, Wrap32(f.isn))); m.Ackno != want {
		f.t.Fatalf("ackno = %d, want %d (isn+%d)", m.Ackno, want, wantRel)
	}
}

func (f *recvFixture) expectNoAck() {
	f.t.Helper()
	if f.rx.Send().AcknoSet {
		f.t.Fatal("expected no ackno")
	}
}

func (f *recvFixture) expectWindow(want uint16) {
	f.t.Helper()
	if got := f.rx.Send().WindowSize; got != want {
		f.t.Fatalf("window = %d, want %d", got, want)
	}
}

func (f *recvFixture) readAll(want string) {
	f.t.Helper()
	out := f.rx.Reassembler().Output()
	got := out.Read(out.BytesBuffered())
	if string(got) != want {
		f.t.Fatalf("ReadAll = %q, want %q", got, want)
	}
}

// readN 只读走 n 个字节
func (f *recvFixture) readN(n uint64, want string) {
	f.t.Helper()
	out := f.rx.Reassembler().Output()
	got := out.Read(n)
	if string(got) != want {
		f.t.Fatalf("Read(%d) = %q, want %q", n, got, want)
	}
}

func (f *recvFixture) expectClosed(want bool) {
	f.t.Helper()
	if got := f.rx.Reassembler().Output().IsClosed(); got != want {
		f.t.Fatalf("IsClosed = %v, want %v", got, want)
	}
}

// 连接建立 -------------------------------------------------------------

func TestRecvConnect(t *testing.T) {
	f := newRecvFixture(t, 4000, 2346)
	f.expectNoAck() // SYN 之前没有确认号可言
	f.arrive(0, "", true, false)
	f.expectAck(1) // SYN 占一个序号，确认号 = isn+1
	f.expectClosed(false)
}

func TestRecvSegmentBeforeSYNIgnored(t *testing.T) {
	f := newRecvFixture(t, 4000, 2346)
	f.expectNoAck()
	f.arrive(1, "hello", false, false) // SYN 之前的数据：忽略
	f.expectNoAck()
	f.readAll("")
	f.arrive(0, "", true, false)
	f.expectAck(1)
}

func TestRecvSYNWithPayload(t *testing.T) {
	f := newRecvFixture(t, 4000, 0)
	f.arrive(0, "Hello, CS144!", true, false)
	f.expectAck(14) // 1 个 SYN + 13 个字节
	f.readAll("Hello, CS144!")
	f.expectClosed(false)
}

// 数据传输 -------------------------------------------------------------

func TestRecvTransmit(t *testing.T) {
	f := newRecvFixture(t, 4000, 100)
	f.arrive(0, "", true, false)
	f.expectAck(1)
	f.arrive(1, "abc", false, false)
	f.expectAck(4)
	f.readAll("abc")
	f.arrive(4, "defg", false, false)
	f.expectAck(8)
	f.readAll("defg")
}

func TestRecvWindowReflectsCapacity(t *testing.T) {
	f := newRecvFixture(t, 10, 0)
	f.arrive(0, "", true, false)
	f.expectWindow(10)
	f.arrive(1, "abcd", false, false)
	f.expectWindow(6) // 缓冲了 4 个字节没读走
	f.expectAck(5)
	f.readN(2, "ab")
	f.expectWindow(8) // 读走 2 个，窗口回来 2 个
}

func TestRecvWindowClampedTo16Bits(t *testing.T) {
	f := newRecvFixture(t, 1<<20, 0)
	f.arrive(0, "", true, false)
	f.expectWindow(65535) // 容量再大，窗口字段也只有 16 位
}

// 乱序 -----------------------------------------------------------------

func TestRecvReorder(t *testing.T) {
	f := newRecvFixture(t, 4000, 0)
	f.arrive(0, "", true, false)
	f.arrive(4, "efgh", false, false) // 跳过了一个空洞
	f.expectAck(1)                    // 确认号停在空洞处
	f.readAll("")
	f.arrive(1, "bcd", false, false) // 补上空洞
	f.expectAck(8)
	f.readAll("bcdefgh")
}

// 关闭 -----------------------------------------------------------------

func TestRecvClose(t *testing.T) {
	f := newRecvFixture(t, 4000, 0)
	f.arrive(0, "", true, false)
	f.arrive(1, "abc", false, true) // FIN 捎在数据段上
	f.expectAck(5)                  // SYN + 3 字节 + FIN
	f.expectClosed(true)
	f.readAll("abc")
}

func TestRecvEmptyFIN(t *testing.T) {
	f := newRecvFixture(t, 4000, 0)
	f.arrive(0, "", true, false)
	f.arrive(1, "", false, true) // 空 FIN 段
	f.expectAck(2)
	f.expectClosed(true)
}

// 异常 -----------------------------------------------------------------

func TestRecvRST(t *testing.T) {
	f := newRecvFixture(t, 4000, 0)
	f.arrive(0, "", true, false)
	f.rx.Receive(wire.SenderMessage{RST: true})
	if !f.rx.Reassembler().Output().HasError() {
		t.Fatal("stream should have error after RST")
	}
	if !f.rx.Send().RST {
		t.Fatal("receiver message should carry RST after error")
	}
}
