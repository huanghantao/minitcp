package wire

// Checksum 实现 RFC 1071 定义的 "Internet Checksum"：
// 把数据按 16 位大端字相加（反码运算，进位回卷），最后取反。
// IP 首部、TCP/UDP 段都用它。
//
// 使用方式：新建一个 Checksum，陆续 Add 数据块，最后调用 Value。
// 一个方便的性质：校验和本身也参与求和时，正确的数据算出来 Value() == 0。
type Checksum struct {
	sum     uint32 // 累加和（可能大于 16 位，Value 时回卷）
	odd     bool   // 上一个数据块长度为奇数时，暂存了一个字节
	pending byte   // 奇数长度遗留的高字节
}

// NewChecksum 创建一个校验和计算器，initial 是预先计入的和（例如伪首部）。
func NewChecksum() *Checksum {
	return &Checksum{}
}

// AddUint16 计入一个 16 位字（主机序，函数内部按大端解释）。
func (c *Checksum) AddUint16(v uint16) {
	c.sum += uint32(v)
}

// AddUint32 计入一个 32 位双字（拆成两个大端 16 位字）。
func (c *Checksum) AddUint32(v uint32) {
	c.sum += v >> 16
	c.sum += v & 0xffff
}

// Add 计入一段字节流。字节按大端两两组成 16 位字；
// 若长度为奇数，最后一个字节作为高字节、低字节补 0。
func (c *Checksum) Add(data []byte) {
	i := 0
	// 如果之前有遗留字节，先和本次第一个字节配对
	if c.odd && len(data) > 0 {
		c.sum += uint32(c.pending)<<8 | uint32(data[0])
		c.odd = false
		i = 1
	}
	for ; i+1 < len(data); i += 2 {
		c.sum += uint32(data[i])<<8 | uint32(data[i+1])
	}
	if i < len(data) { // 剩一个尾巴字节，先存起来
		c.pending = data[i]
		c.odd = true
	}
}

// Value 把累计和回卷成 16 位并取反，得到最终校验和。
func (c *Checksum) Value() uint16 {
	sum := c.sum
	if c.odd {
		sum += uint32(c.pending) << 8
	}
	for sum > 0xffff {
		sum = (sum & 0xffff) + (sum >> 16)
	}
	return ^uint16(sum)
}

// InternetChecksum 一次性计算若干字节块的校验和。
func InternetChecksum(chunks ...[]byte) uint16 {
	c := NewChecksum()
	for _, ch := range chunks {
		c.Add(ch)
	}
	return c.Value()
}
