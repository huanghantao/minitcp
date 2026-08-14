package wire

import (
	"encoding/binary"
	"errors"
	"fmt"
	"net"
)

// EthernetAddress 是 48 位以太网地址（链路层地址，日常说的 MAC 地址）。
type EthernetAddress [6]byte

// BroadcastEthernetAddress 是广播地址 ff:ff:ff:ff:ff:ff，
// 发往它的帧会被同一链路（网段）上的所有接口接收。
var BroadcastEthernetAddress = EthernetAddress{0xff, 0xff, 0xff, 0xff, 0xff, 0xff}

// ParseEthernetAddress 解析 "02:11:22:33:44:55" 形式的地址。
func ParseEthernetAddress(s string) (EthernetAddress, error) {
	var addr EthernetAddress
	mac, err := net.ParseMAC(s)
	if err != nil {
		return addr, fmt.Errorf("invalid Ethernet address %q: %w", s, err)
	}
	if len(mac) != 6 {
		return addr, fmt.Errorf("invalid Ethernet address %q: want 6 bytes", s)
	}
	copy(addr[:], mac)
	return addr, nil
}

// MustParseEthernetAddress 同 ParseEthernetAddress，失败时 panic。供测试使用。
func MustParseEthernetAddress(s string) EthernetAddress {
	addr, err := ParseEthernetAddress(s)
	if err != nil {
		panic(err)
	}
	return addr
}

func (a EthernetAddress) String() string {
	return net.HardwareAddr(a[:]).String()
}

func (a EthernetAddress) IsBroadcast() bool {
	return a == BroadcastEthernetAddress
}

func (a EthernetAddress) IsZero() bool {
	return a == EthernetAddress{}
}

// 以太网帧类型号（EtherType），记录帧里装的是什么协议的数据。
const (
	EtherTypeIPv4 uint16 = 0x0800 // IPv4 数据报
	EtherTypeARP  uint16 = 0x0806 // ARP 消息
)

// EthernetHeaderLen 是以太网首部长度：目的地址(6) + 源地址(6) + 类型(2)。
const EthernetHeaderLen = 14

// EthernetHeader 是以太网帧首部。
type EthernetHeader struct {
	Dst  EthernetAddress // 目的地址
	Src  EthernetAddress // 源地址
	Type uint16          // EtherType
}

// EthernetFrame 是一个以太网帧：首部 + 载荷。
type EthernetFrame struct {
	Header  EthernetHeader
	Payload []byte
}

// ParseEthernetFrame 把线上收到的一串字节解析成帧。
func ParseEthernetFrame(b []byte) (EthernetFrame, error) {
	var f EthernetFrame
	if len(b) < EthernetHeaderLen {
		return f, errors.New("ethernet frame too short")
	}
	copy(f.Header.Dst[:], b[0:6])
	copy(f.Header.Src[:], b[6:12])
	f.Header.Type = binary.BigEndian.Uint16(b[12:14])
	f.Payload = append([]byte(nil), b[EthernetHeaderLen:]...)
	return f, nil
}

// Serialize 把帧变成要发到线上的一串字节。
func (f EthernetFrame) Serialize() []byte {
	out := make([]byte, 0, EthernetHeaderLen+len(f.Payload))
	out = append(out, f.Header.Dst[:]...)
	out = append(out, f.Header.Src[:]...)
	out = binary.BigEndian.AppendUint16(out, f.Header.Type)
	out = append(out, f.Payload...)
	return out
}

func (f EthernetFrame) String() string {
	return fmt.Sprintf("ethernet %s -> %s (type 0x%04x, %d bytes payload)",
		f.Header.Src, f.Header.Dst, f.Header.Type, len(f.Payload))
}
