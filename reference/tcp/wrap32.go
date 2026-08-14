package tcp

// Wrap32 是一个"回绕的 32 位序号"：TCP 的序号空间是 32 位的，
// 到达 2^32-1 后回到 0，而且每条连接的序号不从 0 开始，
// 从一个随机的初始序号（ISN，Initial Sequence Number）开始。
//
// 于是同一条连接里有两种序号：
//
//	绝对序号：从 0 开始的 64 位下标（SYN 占 0，数据字节 i 占 i+1），永不回绕；
//	线上序号：线上传输的 32 位序号 = 绝对序号 + ISN（mod 2^32）。
//
// Wrap 把绝对序号翻译成线上序号，Unwrap 做反向翻译。
type Wrap32 uint32

// wrapBase 是序号空间的大小：2^32。
const wrapBase = uint64(1) << 32

// Wrap 把绝对序号 n 翻译成以 zeroPoint 为零点的线上序号。
func Wrap(n uint64, zeroPoint Wrap32) Wrap32 {
	// uint32 截断天然完成 mod 2^32；加法溢出同样自动回绕
	return Wrap32(uint32(n) + uint32(zeroPoint))
}

// Unwrap 做反向翻译：已知线上序号 w、零点 zeroPoint，
// 求出"对应的绝对序号"。但 32 位空间回绕，有无穷多个绝对序号都映射到 w
// （彼此相差 2^32 的整数倍），所以需要 checkpoint——一个"参考点"，
// 返回离它最近的那个绝对序号。
func (w Wrap32) Unwrap(zeroPoint Wrap32, checkpoint uint64) uint64 {
	offset := uint64(uint32(w) - uint32(zeroPoint)) // w 在一个周期内的位置
	// 与 checkpoint 同一周期、位置为 offset 的候选
	t := (checkpoint &^ (wrapBase - 1)) + offset

	best := t
	bestDist := absDiff(t, checkpoint)
	if t >= wrapBase { // 上一个周期的候选（不能为负）
		if d := absDiff(t-wrapBase, checkpoint); d < bestDist {
			best, bestDist = t-wrapBase, d
		}
	}
	if d := absDiff(t+wrapBase, checkpoint); d < bestDist { // 下一个周期的候选
		best = t + wrapBase
	}
	return best
}

// Add 返回线上序号加上 n 后的新序号（自动回绕）。
func (w Wrap32) Add(n uint32) Wrap32 {
	return Wrap32(uint32(w) + n)
}

func absDiff(a, b uint64) uint64 {
	if a > b {
		return a - b
	}
	return b - a
}
