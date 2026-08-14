// Package tcp 是 Week 3 和 Week 4 的战场：
//
//	Week 3: Wrap32（回绕序号）+ Receiver（接收方）
//	Week 4: Sender（发送方）+ 重传定时器的使用
//
// 测试：
//
//	go test ./lab/tcp/ -run 'TestWrap|TestUnwrap|TestAdd'   # Week 3 前半
//	go test ./lab/tcp/ -run TestRecv                          # Week 3 后半
//	go test ./lab/tcp/ -run TestSend                          # Week 4
package tcp

// Wrap32 是一个"回绕的 32 位序号"：TCP 的序号空间是 32 位的，
// 到达 2^32-1 后回到 0，而且每条连接的序号不从 0 开始，
// 从一个随机的初始序号（ISN）开始。
//
// 于是同一条连接里有两种序号：
//
//	绝对序号：从 0 开始的 64 位下标（SYN 占 0，数据字节 i 占 i+1），永不回绕；
//	线上序号：线上传输的 32 位序号 = 绝对序号 + ISN（mod 2^32）。
type Wrap32 uint32

// Wrap 把绝对序号 n 翻译成以 zeroPoint 为零点的线上序号。
//
// 提示：Go 的 uint32 截断和溢出回绕恰好就是 mod 2^32 运算。
func Wrap(n uint64, zeroPoint Wrap32) Wrap32 {
	panic("TODO: 实现 Wrap")
}

// Unwrap 做反向翻译：有无穷多个绝对序号都映射到同一个线上序号
// （彼此相差 2^32 的整数倍），checkpoint 是"参考点"，
// 返回离它最近的那个绝对序号。
func (w Wrap32) Unwrap(zeroPoint Wrap32, checkpoint uint64) uint64 {
	panic("TODO: 实现 Unwrap")
}

// Add 返回线上序号加上 n 后的新序号（自动回绕）。
func (w Wrap32) Add(n uint32) Wrap32 {
	panic("TODO: 实现 Add")
}
