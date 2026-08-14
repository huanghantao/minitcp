package tcp

import (
	"math/rand"
	"testing"

	"minitcp/reference/stream"
	"minitcp/wire"
)

// 发送方测试辅助 ---------------------------------------------------------

type sendFixture struct {
	t      *testing.T
	sender *Sender
	out    []wire.SenderMessage
	isn    Wrap32
}

func newSendFixture(t *testing.T, isn uint32, rto uint64) *sendFixture {
	t.Helper()
	f := &sendFixture{t: t, isn: Wrap32(isn)}
	f.sender = NewSender(stream.New(65536), f.isn, rto)
	return f
}

func (f *sendFixture) transmit(msg wire.SenderMessage) { f.out = append(f.out, msg) }

// pushData 向输入流写数据并调用 Push（对应 CS144 的 Push{data} 步骤）
func (f *sendFixture) pushData(data string) {
	f.t.Helper()
	if data != "" {
		f.sender.Input().Push([]byte(data))
	}
	f.sender.Push(f.transmit)
}

// closeStream 关闭输入流并调用 Push（对应 CS144 的 Close{} 步骤）
func (f *sendFixture) closeStream() {
	f.t.Helper()
	f.sender.Input().Close()
	f.sender.Push(f.transmit)
}

// ack 模拟收到确认：Receive + Push（对应 CS144 的 AckReceived 步骤）
func (f *sendFixture) ack(relAckno uint64, win uint16) {
	f.t.Helper()
	f.sender.Receive(wire.ReceiverMessage{
		Ackno:      uint32(Wrap(relAckno, f.isn)),
		AcknoSet:   true,
		WindowSize: win,
	})
	f.sender.Push(f.transmit)
}

func (f *sendFixture) tick(ms uint64) {
	f.t.Helper()
	f.sender.Tick(ms, f.transmit)
}

// expectSegment 校验发出的下一个段（off 是相对 isn 的偏移，-1 表示不校验）
func (f *sendFixture) expectSegment(syn, fin bool, payload string, off int64) {
	f.t.Helper()
	if len(f.out) == 0 {
		f.t.Fatalf("expected a segment (syn=%v fin=%v payload=%q), got none", syn, fin, payload)
	}
	m := f.out[0]
	f.out = f.out[1:]
	if m.SYN != syn || m.FIN != fin || string(m.Payload) != payload {
		f.t.Fatalf("segment = (syn=%v fin=%v payload=%q), want (syn=%v fin=%v payload=%q)",
			m.SYN, m.FIN, m.Payload, syn, fin, payload)
	}
	if off >= 0 {
		if want := uint32(f.isn.Add(uint32(off))); m.Seqno != want {
			f.t.Fatalf("segment seqno = %d, want %d", m.Seqno, want)
		}
	}
}

func (f *sendFixture) expectNoSegment() {
	f.t.Helper()
	if len(f.out) != 0 {
		f.t.Fatalf("expected no segment, got %+v", f.out[0])
	}
}

func (f *sendFixture) expectInFlight(want uint64) {
	f.t.Helper()
	if got := f.sender.SequenceNumbersInFlight(); got != want {
		f.t.Fatalf("inFlight = %d, want %d", got, want)
	}
}

func (f *sendFixture) expectConsecRetx(want uint64) {
	f.t.Helper()
	if got := f.sender.ConsecutiveRetransmissions(); got != want {
		f.t.Fatalf("consecRetx = %d, want %d", got, want)
	}
}

// expectEmptySeqno 校验 MakeEmptyMessage 的序号（相对 isn 的偏移）
func (f *sendFixture) expectEmptySeqno(wantRel uint64) {
	f.t.Helper()
	m := f.sender.MakeEmptyMessage()
	if m.SeqLen() != 0 {
		f.t.Fatalf("MakeEmptyMessage is not empty: %+v", m)
	}
	if want := uint32(Wrap(wantRel, f.isn)); m.Seqno != want {
		f.t.Fatalf("empty message seqno = %d, want %d", m.Seqno, want)
	}
}

const testWindow = 137 // 与 CS144 的 DEFAULT_TEST_WINDOW 一致

// 建立连接（send_connect.cc）---------------------------------------------

func TestSendSYNAndRetransmit(t *testing.T) {
	const rto = 500
	f := newSendFixture(t, 12345, rto)
	f.pushData("") // 第一次 push：只发 SYN
	f.expectSegment(true, false, "", 0)
	f.expectNoSegment()
	f.expectEmptySeqno(1)
	f.expectInFlight(1)

	f.tick(rto - 1)
	f.expectNoSegment() // 还没到 RTO
	f.tick(1)
	f.expectSegment(true, false, "", 0) // 超时重传 SYN
	f.expectInFlight(1)

	f.tick(2*rto - 1)
	f.expectNoSegment() // RTO 已翻倍
	f.tick(1)
	f.expectSegment(true, false, "", 0)

	f.ack(1, testWindow) // 对方确认了 SYN
	f.expectNoSegment()
	f.expectInFlight(0)
	f.expectConsecRetx(0)
}

// 数据发送（send_transmit.cc）-------------------------------------------

func TestSendRespectsWindow(t *testing.T) {
	f := newSendFixture(t, 7, 1000)
	f.pushData("")
	f.expectSegment(true, false, "", 0)
	f.ack(1, 4)
	f.expectNoSegment() // 流里没数据，窗口开了也没东西可发
	f.pushData("abcdefg")
	f.expectSegment(false, false, "abcd", 1) // 窗口只有 4
	f.expectNoSegment()
}

func TestSendSplitsByMaxPayload(t *testing.T) {
	f := newSendFixture(t, 0, 1000)
	f.pushData("")
	f.expectSegment(true, false, "", 0)
	f.ack(1, 10000)
	// 一次推入 3000 字节，应按 1452 为上限切段
	big := make([]byte, 3000)
	for i := range big {
		big[i] = 'x'
	}
	f.sender.Input().Push(big)
	f.sender.Push(f.transmit)
	f.expectSegment(false, false, string(make([]byte, 0))+repeat('x', 1452), 1)
	f.expectSegment(false, false, repeat('x', 1452), 1+1452)
	f.expectSegment(false, false, repeat('x', 96), 1+2*1452)
	f.expectNoSegment()
}

func TestSendConsecutiveWithinWindow(t *testing.T) {
	f := newSendFixture(t, 0, 1000)
	f.pushData("")
	f.expectSegment(true, false, "", 0)
	f.ack(1, 5000)
	f.pushData("abcdef")
	f.expectSegment(false, false, "abcdef", 1)
	f.pushData("ghijkl")
	f.expectSegment(false, false, "ghijkl", 7)
	f.expectNoSegment()
	f.expectInFlight(12)
}

func repeat(b byte, n int) string {
	s := make([]byte, n)
	for i := range s {
		s[i] = b
	}
	return string(s)
}

// 重传（send_retx.cc）---------------------------------------------------

func TestSendRetxData(t *testing.T) {
	const rto = 100
	f := newSendFixture(t, 42, rto)
	f.pushData("")
	f.expectSegment(true, false, "", 0)
	f.ack(1, testWindow)
	f.pushData("abcd")
	f.expectSegment(false, false, "abcd", 1)
	f.tick(rto - 1)
	f.expectNoSegment()
	f.tick(1)
	f.expectSegment(false, false, "abcd", 1) // 重传最早的未确认段
	f.expectConsecRetx(1)

	f.ack(5, testWindow) // 确认到达：RTO 恢复、计数清零
	f.expectConsecRetx(0)
	f.expectInFlight(0)
	// 定时器已停：再过很久也不该有段
	f.tick(10 * rto)
	f.expectNoSegment()
}

func TestSendRetxGivesUpCounting(t *testing.T) {
	const rto = 100
	f := newSendFixture(t, 42, rto)
	f.pushData("")
	f.expectSegment(true, false, "", 0)
	// 连续重传：每次 RTO 翻倍
	for i := uint64(0); i < MaxRetxAttempts+2; i++ {
		f.tick((rto << i) - 1)
		f.expectNoSegment()
		f.tick(1)
		f.expectSegment(true, false, "", 0)
	}
	if f.sender.ConsecutiveRetransmissions() <= MaxRetxAttempts {
		t.Fatalf("consecRetx = %d, should exceed %d",
			f.sender.ConsecutiveRetransmissions(), MaxRetxAttempts)
	}
}

// 窗口（send_window.cc）-------------------------------------------------

func TestSendRandomWindows(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	for i := 0; i < 50; i++ {
		length := 5 + rng.Intn(95)
		f := newSendFixture(t, uint32(rng.Intn(1<<30)), 1000)
		f.pushData("")
		f.expectSegment(true, false, "", 0)
		f.ack(1, uint16(length))
		f.pushData(repeat('a', 2*length))
		f.expectSegment(false, false, repeat('a', length), 1) // 正好发满窗口
		f.expectNoSegment()
	}
}

func TestSendFINOccupiesWindowSpace(t *testing.T) {
	// 对应 CS144 "FIN flag occupies space in window"：窗口满了 FIN 就出不去
	f := newSendFixture(t, 0, 1000)
	f.pushData("")
	f.expectSegment(true, false, "", 0)
	f.ack(1, 7)
	f.pushData("1234567")
	f.expectSegment(false, false, "1234567", 1)
	f.expectNoSegment() // 窗口已满
	f.closeStream()
	f.expectNoSegment() // FIN 占一个序号，窗口没位置就发不出
	f.ack(8, 1)         // 数据全被确认，窗口开出 1 个位置
	f.expectSegment(false, true, "", 8)
	f.expectNoSegment()
}

func TestSendFINSentWhenWindowWidensWithoutNewAck(t *testing.T) {
	// 对应 CS144 part II：确认号没变、只是窗口变大，FIN 也能发
	f := newSendFixture(t, 0, 1000)
	f.pushData("")
	f.expectSegment(true, false, "", 0)
	f.ack(1, 7)
	f.pushData("1234567")
	f.expectSegment(false, false, "1234567", 1)
	f.closeStream()
	f.expectNoSegment()
	f.ack(1, 8) // 陈旧确认号 + 更大的窗口：room = 1+8-8 = 1
	f.expectSegment(false, true, "", 8)
	f.expectNoSegment()
}

func TestSendPiggybackFIN(t *testing.T) {
	// 对应 CS144 "Piggyback FIN in segment when space is available"
	f := newSendFixture(t, 0, 1000)
	f.pushData("")
	f.expectSegment(true, false, "", 0)
	f.ack(1, 3)
	f.sender.Input().Push([]byte("1234567"))
	f.sender.Input().Close()
	f.sender.Push(f.transmit)
	f.expectSegment(false, false, "123", 1) // FIN 需要 3+1 个位置，挤不下
	f.expectNoSegment()
	f.ack(1, 8)                             // 窗口开到 8：room = 1+8-4 = 5
	f.expectSegment(false, true, "4567", 4) // FIN 捎在数据段上
	f.expectNoSegment()
}

func TestSendWindowShrinks(t *testing.T) {
	f := newSendFixture(t, 0, 1000)
	f.pushData("")
	f.expectSegment(true, false, "", 0)
	f.ack(1, 3)
	f.pushData("1234567")
	f.expectSegment(false, false, "123", 1)
	f.expectNoSegment() // 窗口已满
	f.ack(2, 8)         // 部分确认（段 "123" 整体仍在途），窗口开到 8
	// room = 2+8-4 = 6，流里剩 "4567" 四个字节，未关闭所以没有 FIN
	f.expectSegment(false, false, "4567", 4)
	f.expectNoSegment()
}

// ACK 处理（send_ack.cc）-------------------------------------------------

func TestSendRepeatAckIgnored(t *testing.T) {
	f := newSendFixture(t, 0, 1000)
	f.pushData("")
	f.expectSegment(true, false, "", 0)
	f.ack(1, testWindow)
	f.pushData("a")
	f.expectSegment(false, false, "a", 1)
	f.expectNoSegment()
	// 重复确认 isn+1：不重置状态、不产生新段
	f.ack(1, testWindow)
	f.expectNoSegment()
	if f.sender.Input().HasError() {
		t.Fatal("stream should not have error")
	}
}

func TestSendOldAckIgnored(t *testing.T) {
	f := newSendFixture(t, 0, 1000)
	f.pushData("")
	f.expectSegment(true, false, "", 0)
	f.ack(1, testWindow)
	f.pushData("a")
	f.expectSegment(false, false, "a", 1)
	f.ack(2, testWindow)
	f.pushData("b")
	f.expectSegment(false, false, "b", 2)
	f.ack(1, testWindow) // 陈旧确认
	f.expectNoSegment()
}

func TestSendImpossibleAckIgnored(t *testing.T) {
	f := newSendFixture(t, 0, 1000)
	f.pushData("")
	f.expectSegment(true, false, "", 0)
	f.expectInFlight(1)
	f.ack(2, 1000) // 确认了还没发过的序号：忽略
	f.expectInFlight(1)
	if f.sender.Input().HasError() {
		t.Fatal("stream should not have error")
	}
}

func TestSendPartialAckKeepsSegmentInFlight(t *testing.T) {
	f := newSendFixture(t, 0, 1000)
	f.pushData("")
	f.expectSegment(true, false, "", 0)
	f.ack(1, 1024)
	f.pushData("abcdef")
	f.expectSegment(false, false, "abcdef", 1)
	f.expectInFlight(6)
	f.ack(3, 1024) // 只确认了段内前两个字节：整个段仍在途
	f.expectInFlight(6)
	f.ack(7, 1024) // 完全确认
	f.expectInFlight(0)
}

// 关闭（send_close.cc）---------------------------------------------------

func TestSendCloseWithData(t *testing.T) {
	f := newSendFixture(t, 0, 1000)
	f.pushData("")
	f.expectSegment(true, false, "", 0)
	f.ack(1, testWindow)
	f.sender.Input().Push([]byte("abc"))
	f.sender.Input().Close()
	f.sender.Push(f.transmit)
	f.expectSegment(false, true, "abc", 1) // FIN 捎在最后一个数据段上
	f.expectInFlight(4)
}

func TestSendFINRetransmit(t *testing.T) {
	const rto = 200
	f := newSendFixture(t, 9, rto)
	f.pushData("")
	f.expectSegment(true, false, "", 0)
	f.ack(1, testWindow)
	f.closeStream()
	f.expectSegment(false, true, "", 1)
	f.tick(rto)
	f.expectSegment(false, true, "", 1) // FIN 也要重传
	f.ack(2, testWindow)
	f.expectInFlight(0)
}

// 零窗口探测（send_extra.cc）---------------------------------------------

func TestSendZeroWindowProbing(t *testing.T) {
	const rto = 300
	f := newSendFixture(t, 0, rto)
	f.pushData("")
	f.expectSegment(true, false, "", 0)
	f.pushData("abc")
	f.expectNoSegment() // SYN 占满了初始窗口 1
	f.expectInFlight(1)

	f.ack(1, 0) // 窗口 0：按 1 处理，试探性发一个字节
	f.expectSegment(false, false, "a", 1)
	f.expectInFlight(1)
	f.closeStream()
	f.expectNoSegment() // FIN 也挤不进去

	// 零窗口下超时重传：RTO 不做指数退避，每次都隔 rto
	for i := 0; i < 5; i++ {
		f.tick(rto - 1)
		f.expectNoSegment()
		f.tick(1)
		f.expectSegment(false, false, "a", 1)
	}

	f.ack(2, 0) // "a" 被确认，窗口还是 0：继续一字节一字节探
	f.expectSegment(false, false, "b", 2)
	for i := 0; i < 2; i++ {
		f.tick(rto)
		f.expectSegment(false, false, "b", 2)
	}
	f.ack(3, 0)
	f.expectSegment(false, false, "c", 3)
	f.ack(4, 0) // 数据全确认完，窗口仍 0：FIN 终于可以发了
	f.expectSegment(false, true, "", 4)
	f.tick(rto)
	f.expectSegment(false, true, "", 4) // FIN 重传也不退避
}
