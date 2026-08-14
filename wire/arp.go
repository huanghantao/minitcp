package wire

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// ARP（RFC 826）回答一个问题：
// "我只知道下一跳的 IP 地址，怎么知道把以太网帧发给哪个 MAC 地址？"
//
// 做法简单粗暴：向全链路广播问一句 "谁持有 IP X？请告诉我你的 MAC"，
// 持有者单播回复 "是我，我的 MAC 是 Y"。

// ARPMessageLen 是"以太网 + IPv4"组合的 ARP 消息长度（28 字节）。
const ARPMessageLen = 28

const (
	ARPHardwareTypeEthernet uint16 = 1 // 链路层协议是以太网
	ARPOpcodeRequest        uint16 = 1
	ARPOpcodeReply          uint16 = 2
)

// ARPMessage 是一条 ARP 请求或应答（只支持 以太网+IPv4 组合）。
type ARPMessage struct {
	HardwareType     uint16 // 恒为 ARPHardwareTypeEthernet
	ProtocolType     uint16 // 恒为 EtherTypeIPv4
	HardwareAddrSize uint8  // 恒为 6
	ProtocolAddrSize uint8  // 恒为 4
	Opcode           uint16 // 请求 or 应答

	SenderEthernet EthernetAddress
	SenderIP       IPv4Address
	TargetEthernet EthernetAddress // 请求时无意义（置零）
	TargetIP       IPv4Address
}

// Supported 报告这条消息是否是我们支持的组合（以太网 + IPv4）。
func (m ARPMessage) Supported() bool {
	return m.HardwareType == ARPHardwareTypeEthernet &&
		m.ProtocolType == EtherTypeIPv4 &&
		m.HardwareAddrSize == 6 &&
		m.ProtocolAddrSize == 4
}

// ParseARPMessage 解析一条 ARP 消息。
func ParseARPMessage(b []byte) (ARPMessage, error) {
	var m ARPMessage
	if len(b) < ARPMessageLen {
		return m, errors.New("arp message too short")
	}
	m.HardwareType = binary.BigEndian.Uint16(b[0:2])
	m.ProtocolType = binary.BigEndian.Uint16(b[2:4])
	m.HardwareAddrSize = b[4]
	m.ProtocolAddrSize = b[5]
	m.Opcode = binary.BigEndian.Uint16(b[6:8])
	copy(m.SenderEthernet[:], b[8:14])
	m.SenderIP = IPv4Address(binary.BigEndian.Uint32(b[14:18]))
	copy(m.TargetEthernet[:], b[18:24])
	m.TargetIP = IPv4Address(binary.BigEndian.Uint32(b[24:28]))
	return m, nil
}

// Serialize 把 ARP 消息变成字节串。
func (m ARPMessage) Serialize() []byte {
	out := make([]byte, ARPMessageLen)
	binary.BigEndian.PutUint16(out[0:2], m.HardwareType)
	binary.BigEndian.PutUint16(out[2:4], m.ProtocolType)
	out[4] = m.HardwareAddrSize
	out[5] = m.ProtocolAddrSize
	binary.BigEndian.PutUint16(out[6:8], m.Opcode)
	copy(out[8:14], m.SenderEthernet[:])
	binary.BigEndian.PutUint32(out[14:18], uint32(m.SenderIP))
	copy(out[18:24], m.TargetEthernet[:])
	binary.BigEndian.PutUint32(out[24:28], uint32(m.TargetIP))
	return out
}

func (m ARPMessage) String() string {
	if m.Opcode == ARPOpcodeRequest {
		return fmt.Sprintf("ARP request: who has %s? tell %s(%s)", m.TargetIP, m.SenderIP, m.SenderEthernet)
	}
	return fmt.Sprintf("ARP reply: %s is at %s (told to %s)", m.SenderIP, m.SenderEthernet, m.TargetIP)
}
