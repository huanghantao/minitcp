package reassembler

import (
	"math/rand"
	"testing"

	"minitcp/reference/stream"
)

// 测试辅助 -------------------------------------------------------------

type fixture struct {
	t  *testing.T
	ra *Reassembler
}

func newFixture(t *testing.T, capacity uint64) *fixture {
	t.Helper()
	return &fixture{t: t, ra: New(stream.New(capacity))}
}

func (f *fixture) insert(idx uint64, data string, isLast bool) {
	f.t.Helper()
	f.ra.Insert(idx, []byte(data), isLast)
}

func (f *fixture) expectPushed(want uint64) {
	f.t.Helper()
	if got := f.ra.Output().BytesPushed(); got != want {
		f.t.Fatalf("BytesPushed() = %d, want %d", got, want)
	}
}

func (f *fixture) expectPending(want uint64) {
	f.t.Helper()
	if got := f.ra.BytesPending(); got != want {
		f.t.Fatalf("BytesPending() = %d, want %d", got, want)
	}
}

func (f *fixture) readAll(want string) {
	f.t.Helper()
	out := f.ra.Output()
	got := out.Read(out.BytesBuffered())
	if string(got) != want {
		f.t.Fatalf("ReadAll = %q, want %q", got, want)
	}
}

func (f *fixture) expectFinished(want bool) {
	f.t.Helper()
	if got := f.ra.Output().IsFinished(); got != want {
		f.t.Fatalf("IsFinished() = %v, want %v", got, want)
	}
}

// 单个碎片 -------------------------------------------------------------

func TestSingleImmediateWrite(t *testing.T) {
	f := newFixture(t, 100)
	f.insert(0, "hello", false)
	f.expectPushed(5)
	f.expectPending(0)
	f.readAll("hello")
}

func TestSingleEmptyLast(t *testing.T) {
	f := newFixture(t, 100)
	f.insert(0, "", true) // 空碎片 + 结束标记：流立即结束
	f.expectFinished(true)
}

func TestSingleLastWithData(t *testing.T) {
	f := newFixture(t, 100)
	f.insert(0, "abc", true)
	f.expectPushed(3)
	f.expectFinished(false) // 还有字节没读走，不算完结
	f.readAll("abc")
	f.expectFinished(true)
}

// 容量窗口（对应 CS144 reassembler_cap.cc）------------------------------

func TestCapAllWithinCapacity(t *testing.T) {
	f := newFixture(t, 2)
	f.insert(0, "ab", false)
	f.expectPushed(2)
	f.expectPending(0)
	f.readAll("ab")
	f.insert(2, "cd", false)
	f.expectPushed(4)
	f.readAll("cd")
	f.insert(4, "ef", false)
	f.expectPushed(6)
	f.readAll("ef")
}

func TestCapInsertBeyondCapacityDiscarded(t *testing.T) {
	f := newFixture(t, 2)
	f.insert(0, "ab", false)
	f.expectPushed(2)
	// 输出流已满（buffered=2），"cd" 存不下，整个丢弃
	f.insert(2, "cd", false)
	f.expectPushed(2)
	f.expectPending(0)
	f.readAll("ab")
	// 读走之后有了容量，重传的 "cd" 被接受
	f.insert(2, "cd", false)
	f.expectPushed(4)
	f.expectPending(0)
	f.readAll("cd")
}

func TestCapOverlappingRepeats(t *testing.T) {
	f := newFixture(t, 1)
	f.insert(0, "ab", false) // 容量 1，只收进 "a"
	f.expectPushed(1)
	f.expectPending(0)
	f.insert(0, "ab", false) // 重复插入：已写入的部分直接忽略
	f.expectPushed(1)
	f.readAll("a")
	f.insert(0, "abc", false) // 现在窗口是 [1,2)，收下 "b"
	f.expectPushed(2)
	f.readAll("b")
}

func TestCapBeyondCapacityDifferentData(t *testing.T) {
	f := newFixture(t, 2)
	f.insert(1, "b", false)
	f.expectPushed(0)
	f.expectPending(1)
	f.insert(2, "bX", false) // 完全在窗口之外，丢弃
	f.expectPushed(0)
	f.expectPending(1)
	f.insert(0, "a", false) // 补上空洞，"ab" 写入
	f.expectPushed(2)
	f.expectPending(0)
	f.readAll("ab")
	f.insert(1, "bc", false) // 下标 1 已被读走，只剩 "c"@2 有效
	f.expectPushed(3)
	f.expectPending(0)
	f.readAll("c")
}

func TestCapLastBeyondCapacity(t *testing.T) {
	f := newFixture(t, 2)
	f.insert(1, "bc", true) // "c"@2 超出容量被丢弃，但"流在 3 结束"被记住
	f.expectPushed(0)
	f.expectPending(1)
	f.insert(0, "a", false)
	f.expectPushed(2)
	f.expectPending(0)
	f.readAll("ab")
	f.expectFinished(false) // 流还缺 "c"，不能完结
	f.insert(1, "bc", true) // 重传补齐 "c"
	f.expectPushed(3)
	f.readAll("c")
	f.expectFinished(true)
}

func TestCapLastFullyBeyondThenEmptyLast(t *testing.T) {
	f := newFixture(t, 2)
	f.insert(1, "b", false)
	f.insert(0, "a", false)
	f.expectPushed(2)
	f.insert(2, "c", true) // 容量已满，整个丢弃
	f.expectFinished(false)
	f.insert(0, "abc", true) // 同样存不下
	f.expectFinished(false)
	f.insert(3, "", true) // 空碎片只报告结束位置
	f.expectFinished(false)
	f.readAll("ab")
	f.insert(2, "c", true) // 有容量了，重传成功
	f.readAll("c")
	f.expectFinished(true)
}

// 重复碎片 -------------------------------------------------------------

func TestDupNoDoubleCounting(t *testing.T) {
	f := newFixture(t, 100)
	f.insert(0, "ab", false)
	f.expectPushed(2)
	// 重复的已写入数据：不影响任何计数
	f.insert(0, "ab", false)
	f.expectPushed(2)
	f.expectPending(0)
	f.readAll("ab")

	// 暂存区的重复：pending 不重复计数
	f.insert(4, "ef", false)
	f.expectPending(2)
	f.insert(4, "ef", false)
	f.expectPending(2)
	f.insert(2, "cd", false)
	f.expectPushed(6)
	f.expectPending(0)
	f.readAll("cdef")
}

// 空洞 -----------------------------------------------------------------

func TestHolesFilledLater(t *testing.T) {
	f := newFixture(t, 100)
	f.insert(1, "b", false)
	f.expectPushed(0)
	f.expectPending(1)
	f.readAll("")
	f.insert(3, "d", false)
	f.expectPending(2)
	f.insert(0, "a", false) // 填上第一个空洞，"ab" 冲出
	f.expectPushed(2)
	f.expectPending(1)
	f.readAll("ab")
	f.insert(2, "c", false) // 全部补齐
	f.expectPushed(4)
	f.expectPending(0)
	f.readAll("cd")
}

// 重叠碎片 -------------------------------------------------------------

func TestOverlapAssembledUnread(t *testing.T) {
	f := newFixture(t, 1000)
	f.insert(0, "a", false)
	f.insert(0, "ab", false) // 与已写入（未读）部分重叠：扩展为 "ab"
	f.expectPushed(2)
	f.readAll("ab")
}

func TestOverlapAssembledRead(t *testing.T) {
	f := newFixture(t, 1000)
	f.insert(0, "a", false)
	f.readAll("a")
	f.insert(0, "ab", false) // 下标 0 已被读走，只剩 "b"@1 有效
	f.readAll("b")
	f.expectPushed(2)
}

func TestOverlapFillsHole(t *testing.T) {
	f := newFixture(t, 1000)
	f.insert(1, "b", false)
	f.readAll("")
	f.insert(0, "ab", false) // 与暂存的 "b" 重叠，正好接上
	f.readAll("ab")
	f.expectPending(0)
	f.expectPushed(2)
}

func TestOverlapKeepsExistingBytes(t *testing.T) {
	// 冲突时先到先得：暂存区里已有的字节不被后来者覆盖
	f := newFixture(t, 1000)
	f.insert(1, "b", false)
	f.insert(0, "aX", false) // "X"@1 与暂存的 "b"@1 冲突，保留 "b"
	f.expectPushed(2)
	f.readAll("ab")
}

func TestOverlapMany(t *testing.T) {
	// 一系列互相重叠的碎片，最终拼成完整流
	f := newFixture(t, 1000)
	f.insert(4, "efg", false)
	f.insert(0, "abcd", false) // 正好接上暂存的 "efg"，七个字节一起冲出
	f.insert(2, "cdef", false) // 全部重叠，无新信息
	f.expectPushed(7)
	f.expectPending(0)
	f.insert(7, "hij", true)
	f.expectPushed(10)
	f.readAll("abcdefghij")
	f.expectFinished(true)
}

// 顺序到达 -------------------------------------------------------------

func TestSequentialChunks(t *testing.T) {
	f := newFixture(t, 1<<20)
	want := ""
	for i := 0; i < 100; i++ {
		chunk := string([]byte{byte('a' + i%26), byte('0' + i%10)})
		f.insert(uint64(2*i), chunk, i == 99)
		want += chunk
	}
	f.expectPushed(200)
	f.readAll(want)
	f.expectFinished(true)
}

// 乱序 + 重叠的综合压力测试（对应 CS144 reassembler_win.cc）------------

func TestWinShuffledOverlapping(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	const nsegs = 64
	const maxSegLen = 512

	for rep := 0; rep < 4; rep++ {
		// 构造一串首尾互相重叠的碎片，覆盖完整数据
		type seg struct {
			off uint64
			s   string
		}
		var segs []seg
		var offset uint64
		var data []byte
		for i := 0; i < nsegs; i++ {
			size := 1 + uint64(rng.Intn(maxSegLen-1))
			back := offset
			if back > 1023 {
				back = 1023
			}
			overlap := uint64(0)
			if back > 0 {
				overlap = 1 + uint64(rng.Intn(int(back)))
			}
			start := offset - overlap
			// 生成直到 offset+size 的数据
			for uint64(len(data)) < offset+size {
				data = append(data, byte(rng.Intn(256)))
			}
			segs = append(segs, seg{start, string(data[start : offset+size])})
			offset += size
		}
		rng.Shuffle(len(segs), func(i, j int) { segs[i], segs[j] = segs[j], segs[i] })

		f := newFixture(t, nsegs*maxSegLen)
		for i, sg := range segs {
			f.insert(sg.off, sg.s, uint64(len(data)) == sg.off+uint64(len(sg.s)))
			_ = i
		}
		f.expectPushed(uint64(len(data)))
		f.readAll(string(data))
		f.expectFinished(true)
	}
}
