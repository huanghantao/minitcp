package wire

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// TCPSegment 是 TCP 段的线上格式——一个真实的 TCP 首部（20 字节，无选项）+ 载荷：
//
//	0              16              24               31
//	|       source port     |      dest port        |
//	|               sequence number                 |
//	|            acknowledgment number              |
//	|offset|      |UAPRSF   |        window         |   offset=首部长度(以4字节为单位)
//	|       checksum        |    urgent pointer     |   flags 用到 ACK/RST/SYN/FIN 四位
//	|                  payload ...                  |
//
// 校验和覆盖 伪首部（源/目的 IP、协议号、TCP 长度）+ 整个 TCP 段，
// 所以解析和序列化都需要知道两端的 IP 地址。
type TCPSegment struct {
	SrcPort uint16
	DstPort uint16

	Sender   SenderMessage
	Receiver ReceiverMessage

	// 校验和需要的伪首部信息：两端的 IP 地址。
	// 解析时由 ParseTCPSegment 记录，序列化时用于重算校验和。
	SrcIP IPv4Address
	DstIP IPv4Address
}

// TCPMinHeaderLen 是无选项 TCP 首部长度（20 字节）。
const TCPMinHeaderLen = 20

// TCP 标志位（首部第 13 字节）
const (
	tcpFlagACK uint8 = 0x10
	tcpFlagRST uint8 = 0x04
	tcpFlagSYN uint8 = 0x02
	tcpFlagFIN uint8 = 0x01
)

// ParseTCPSegment 解析一个 TCP 段，并验证校验和（需要告知两端的 IP 以构造伪首部）。
func ParseTCPSegment(b []byte, srcIP, dstIP IPv4Address) (TCPSegment, error) {
	var seg TCPSegment
	// 校验和验证：对 伪首部+整个段 求和，结果应为 0
	c := pseudoHeaderChecksum(srcIP, dstIP, ProtocolTCP, len(b))
	c.Add(b)
	if c.Value() != 0 {
		return seg, errors.New("tcp checksum mismatch")
	}
	if len(b) < TCPMinHeaderLen {
		return seg, errors.New("tcp segment too short")
	}
	seg.SrcIP, seg.DstIP = srcIP, dstIP
	seg.SrcPort = binary.BigEndian.Uint16(b[0:2])
	seg.DstPort = binary.BigEndian.Uint16(b[2:4])
	seg.Sender.Seqno = binary.BigEndian.Uint32(b[4:8])
	seg.Receiver.Ackno = binary.BigEndian.Uint32(b[8:12])
	dataOffset := int(b[12]>>4) * 4
	flags := b[13]
	if dataOffset < TCPMinHeaderLen {
		return seg, fmt.Errorf("bad tcp data offset %d", dataOffset)
	}
	if dataOffset > len(b) {
		return seg, fmt.Errorf("tcp data offset %d beyond segment length %d", dataOffset, len(b))
	}
	seg.Receiver.AcknoSet = flags&tcpFlagACK != 0 // 没置 ACK 位，确认号字段无意义
	seg.Sender.RST = flags&tcpFlagRST != 0
	seg.Receiver.RST = seg.Sender.RST
	seg.Sender.SYN = flags&tcpFlagSYN != 0
	seg.Sender.FIN = flags&tcpFlagFIN != 0
	seg.Receiver.WindowSize = binary.BigEndian.Uint16(b[14:16])
	// b[16:18] 是校验和本身，b[18:20] 是 urgent pointer（忽略）
	seg.Sender.Payload = append([]byte(nil), b[dataOffset:]...)
	return seg, nil
}

// Serialize 把段变成字节串，校验和自动计算（用 SrcIP/DstIP 构造伪首部）。
func (s TCPSegment) Serialize() []byte {
	out := make([]byte, TCPMinHeaderLen, TCPMinHeaderLen+len(s.Sender.Payload))
	binary.BigEndian.PutUint16(out[0:2], s.SrcPort)
	binary.BigEndian.PutUint16(out[2:4], s.DstPort)
	binary.BigEndian.PutUint32(out[4:8], s.Sender.Seqno)
	if s.Receiver.AcknoSet {
		binary.BigEndian.PutUint32(out[8:12], s.Receiver.Ackno)
	}
	out[12] = uint8(TCPMinHeaderLen/4) << 4 // data offset = 5
	var flags uint8
	if s.Receiver.AcknoSet {
		flags |= tcpFlagACK
	}
	if s.Sender.RST || s.Receiver.RST {
		flags |= tcpFlagRST
	}
	if s.Sender.SYN {
		flags |= tcpFlagSYN
	}
	if s.Sender.FIN {
		flags |= tcpFlagFIN
	}
	out[13] = flags
	binary.BigEndian.PutUint16(out[14:16], s.Receiver.WindowSize)
	// out[16:18] 校验和先留 0；out[18:20] urgent pointer 恒 0
	out = append(out, s.Sender.Payload...)
	c := pseudoHeaderChecksum(s.SrcIP, s.DstIP, ProtocolTCP, len(out))
	c.Add(out)
	binary.BigEndian.PutUint16(out[16:18], c.Value())
	return out
}

func (s TCPSegment) String() string {
	flags := ""
	if s.Sender.SYN {
		flags += "SYN "
	}
	if s.Sender.FIN {
		flags += "FIN "
	}
	if s.Sender.RST {
		flags += "RST "
	}
	if s.Receiver.AcknoSet {
		flags += fmt.Sprintf("ACK=%d ", s.Receiver.Ackno)
	}
	return fmt.Sprintf("tcp %d -> %d seq=%d %s(%d bytes payload, win %d)",
		s.SrcPort, s.DstPort, s.Sender.Seqno, flags, len(s.Sender.Payload), s.Receiver.WindowSize)
}
