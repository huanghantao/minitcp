package wire

import (
	"encoding/binary"
	"errors"
	"fmt"
	"net/netip"
)

// IPv4Address 是 32 位 IPv4 地址。用整数表示是为了强调：
// IP 地址在协议里就是一个 32 位的数，"192.168.0.1" 只是给人看的写法。
type IPv4Address uint32

// ParseIPv4Address 解析 "192.168.0.1" 形式的点分十进制地址。
func ParseIPv4Address(s string) (IPv4Address, error) {
	a, err := netip.ParseAddr(s)
	if err != nil {
		return 0, fmt.Errorf("invalid IPv4 address %q: %w", s, err)
	}
	if !a.Is4() {
		return 0, fmt.Errorf("not an IPv4 address: %q", s)
	}
	b := a.As4()
	return IPv4Address(binary.BigEndian.Uint32(b[:])), nil
}

// MustParseIPv4Address 同 ParseIPv4Address，失败时 panic。供测试使用。
func MustParseIPv4Address(s string) IPv4Address {
	a, err := ParseIPv4Address(s)
	if err != nil {
		panic(err)
	}
	return a
}

func (a IPv4Address) String() string {
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], uint32(a))
	return netip.AddrFrom4(b).String()
}

// ProtocolTCP 是 IP 首部 protocol 字段表示 TCP 的值。
const ProtocolTCP uint8 = 6

// IPv4HeaderLen 是不带选项的 IPv4 首部长度（20 字节，即 5 个 32 位字）。
const IPv4HeaderLen = 20

// IPv4Header 是 IPv4 数据报首部（不支持选项，首部长度恒为 20 字节）。
//
// 线上字节布局（大端）：
//
//	0        4   5    6        8              16               31
//	| version| IHL|   TOS     |      total length              |
//	|           ID              |flags|    fragment offset     |
//	|     TTL      |  protocol  |        header checksum       |
//	|                    source address                        |
//	|                 destination address                      |
type IPv4Header struct {
	TypeOfService  uint8 // 服务类型（本实验恒为 0）
	ID             uint16
	DontFragment   bool   // DF 标志位
	MoreFragments  bool   // MF 标志位
	FragmentOffset uint16 // 分片偏移（本实验不产生分片，恒为 0）
	TTL            uint8  // 生存时间：每经过一个路由器减 1，减到 0 就丢弃
	Protocol       uint8  // 载荷是什么协议（TCP=6）
	Checksum       uint16 // 首部校验和（序列化时自动重算）
	Src            IPv4Address
	Dst            IPv4Address
}

// IPv4Datagram 是一个 IPv4 数据报：首部 + 载荷。
type IPv4Datagram struct {
	Header  IPv4Header
	Payload []byte
}

// ParseIPv4Datagram 解析一个 IPv4 数据报，并验证首部校验和。
func ParseIPv4Datagram(b []byte) (IPv4Datagram, error) {
	var d IPv4Datagram
	if len(b) < IPv4HeaderLen {
		return d, errors.New("ipv4 datagram too short")
	}
	if InternetChecksum(b[:IPv4HeaderLen]) != 0 {
		return d, errors.New("ipv4 header checksum mismatch")
	}
	version := b[0] >> 4
	if version != 4 {
		return d, fmt.Errorf("not an IPv4 datagram (version=%d)", version)
	}
	ihl := int(b[0] & 0x0f)
	if ihl != IPv4HeaderLen/4 {
		return d, fmt.Errorf("ipv4 options not supported (IHL=%d)", ihl)
	}
	h := &d.Header
	h.TypeOfService = b[1]
	totalLen := int(binary.BigEndian.Uint16(b[2:4]))
	h.ID = binary.BigEndian.Uint16(b[4:6])
	fo := binary.BigEndian.Uint16(b[6:8])
	h.DontFragment = fo&(1<<14) != 0
	h.MoreFragments = fo&(1<<13) != 0
	h.FragmentOffset = fo & 0x1fff
	h.TTL = b[8]
	h.Protocol = b[9]
	h.Checksum = binary.BigEndian.Uint16(b[10:12])
	h.Src = IPv4Address(binary.BigEndian.Uint32(b[12:16]))
	h.Dst = IPv4Address(binary.BigEndian.Uint32(b[16:20]))
	if totalLen < IPv4HeaderLen || totalLen > len(b) {
		return d, fmt.Errorf("bad ipv4 total length %d (buffer %d bytes)", totalLen, len(b))
	}
	d.Payload = append([]byte(nil), b[IPv4HeaderLen:totalLen]...)
	return d, nil
}

// Serialize 把数据报变成字节串。总长度和首部校验和会自动填好，
// 所以修改过任何首部字段（比如路由器把 TTL 减 1）后直接序列化即可。
func (d IPv4Datagram) Serialize() []byte {
	out := make([]byte, IPv4HeaderLen, IPv4HeaderLen+len(d.Payload))
	h := d.Header
	out[0] = 4<<4 | uint8(IPv4HeaderLen/4) // version=4, IHL=5
	out[1] = h.TypeOfService
	binary.BigEndian.PutUint16(out[2:4], uint16(IPv4HeaderLen+len(d.Payload)))
	binary.BigEndian.PutUint16(out[4:6], h.ID)
	var fo uint16
	if h.DontFragment {
		fo |= 1 << 14
	}
	if h.MoreFragments {
		fo |= 1 << 13
	}
	fo |= h.FragmentOffset & 0x1fff
	binary.BigEndian.PutUint16(out[6:8], fo)
	out[8] = h.TTL
	out[9] = h.Protocol
	// out[10:12] 先留 0，算完校验和再填
	binary.BigEndian.PutUint32(out[12:16], uint32(h.Src))
	binary.BigEndian.PutUint32(out[16:20], uint32(h.Dst))
	binary.BigEndian.PutUint16(out[10:12], InternetChecksum(out[:IPv4HeaderLen]))
	return append(out, d.Payload...)
}

func (d IPv4Datagram) String() string {
	return fmt.Sprintf("ipv4 %s -> %s (proto %d, ttl %d, %d bytes payload)",
		d.Header.Src, d.Header.Dst, d.Header.Protocol, d.Header.TTL, len(d.Payload))
}

// pseudoHeaderChecksum 计算 TCP 校验和的"伪首部"部分：
// 源 IP(4) + 目的 IP(4) + 0(1) + 协议号(1) + TCP 长度(2)。
// TCP 校验和 = checksum(伪首部 || TCP 段)，目的是让 TCP 能察觉到
// "这个段被投错了地址/协议"这类 IP 层的错误。
func pseudoHeaderChecksum(src, dst IPv4Address, protocol uint8, tcpLength int) *Checksum {
	c := NewChecksum()
	c.AddUint32(uint32(src))
	c.AddUint32(uint32(dst))
	c.AddUint16(uint16(protocol)) // 高字节是 0
	c.AddUint16(uint16(tcpLength))
	return c
}
