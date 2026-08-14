package wire

import (
	"bytes"
	"testing"
)

func TestInternetChecksumRFC1071(t *testing.T) {
	// RFC 1071 里的经典例子
	data := []byte{0x00, 0x01, 0xf2, 0x03, 0xf4, 0xf5, 0xf6, 0xf7}
	if got := InternetChecksum(data); got != 0x220d {
		t.Fatalf("InternetChecksum = %#04x, want 0x220d", got)
	}
}

func TestInternetChecksumOddLength(t *testing.T) {
	// 奇数长度：最后一个字节当作高字节、低字节补 0
	odd := InternetChecksum([]byte{0x01, 0x02, 0x03})
	even := InternetChecksum([]byte{0x01, 0x02, 0x03, 0x00})
	if odd != even {
		t.Fatalf("odd-length handling wrong: %#04x != %#04x", odd, even)
	}
}

func TestChecksumVerifyProperty(t *testing.T) {
	// 把校验和本身放回去再算，结果应为 0（接收方就是这样验证的）
	data := []byte("hello, minitcp")
	sum := InternetChecksum(data)
	withSum := append(append([]byte(nil), data...), byte(sum>>8), byte(sum))
	if got := InternetChecksum(withSum); got != 0 {
		t.Fatalf("checksum verify = %#04x, want 0", got)
	}
}

func TestEthernetAddress(t *testing.T) {
	a := MustParseEthernetAddress("02:11:22:33:44:55")
	if a.String() != "02:11:22:33:44:55" {
		t.Fatalf("String() = %s", a.String())
	}
	if _, err := ParseEthernetAddress("not-a-mac"); err == nil {
		t.Fatal("expected error for bad mac")
	}
	if !BroadcastEthernetAddress.IsBroadcast() {
		t.Fatal("broadcast address not recognized")
	}
}

func TestEthernetFrameRoundTrip(t *testing.T) {
	f := EthernetFrame{
		Header: EthernetHeader{
			Dst:  MustParseEthernetAddress("aa:bb:cc:dd:ee:ff"),
			Src:  MustParseEthernetAddress("02:00:00:00:00:01"),
			Type: EtherTypeIPv4,
		},
		Payload: []byte("payload bytes"),
	}
	got, err := ParseEthernetFrame(f.Serialize())
	if err != nil {
		t.Fatal(err)
	}
	if got.Header != f.Header || !bytes.Equal(got.Payload, f.Payload) {
		t.Fatalf("round trip mismatch: %+v", got)
	}
	if _, err := ParseEthernetFrame([]byte{1, 2, 3}); err == nil {
		t.Fatal("expected error for short frame")
	}
}

func TestIPv4Address(t *testing.T) {
	a := MustParseIPv4Address("192.168.0.1")
	if a.String() != "192.168.0.1" {
		t.Fatalf("String() = %s", a.String())
	}
	if uint32(a) != 0xc0a80001 {
		t.Fatalf("numeric = %#x", uint32(a))
	}
	if _, err := ParseIPv4Address("300.1.2.3"); err == nil {
		t.Fatal("expected error")
	}
}

func TestIPv4DatagramRoundTrip(t *testing.T) {
	d := IPv4Datagram{
		Header: IPv4Header{
			ID:       0x1234,
			TTL:      64,
			Protocol: ProtocolTCP,
			Src:      MustParseIPv4Address("10.0.0.1"),
			Dst:      MustParseIPv4Address("10.0.0.2"),
		},
		Payload: []byte("tcp segment goes here"),
	}
	b := d.Serialize()
	got, err := ParseIPv4Datagram(b)
	if err != nil {
		t.Fatal(err)
	}
	if got.Header.Checksum == 0 {
		t.Fatal("checksum not filled in")
	}
	// 比较时把校验和字段清零（原报文里它是零值，序列化时才被算出来）
	got.Header.Checksum = 0
	if got.Header != d.Header || !bytes.Equal(got.Payload, d.Payload) {
		t.Fatalf("round trip mismatch:\n got %+v\nwant %+v", got, d)
	}
	// 篡改一个字节后校验和必须报错
	b[9] ^= 0xff
	if _, err := ParseIPv4Datagram(b); err == nil {
		t.Fatal("corrupted datagram accepted")
	}
}

func TestARPMessageRoundTrip(t *testing.T) {
	m := ARPMessage{
		HardwareType:     ARPHardwareTypeEthernet,
		ProtocolType:     EtherTypeIPv4,
		HardwareAddrSize: 6,
		ProtocolAddrSize: 4,
		Opcode:           ARPOpcodeRequest,
		SenderEthernet:   MustParseEthernetAddress("02:00:00:00:00:01"),
		SenderIP:         MustParseIPv4Address("192.168.0.1"),
		TargetIP:         MustParseIPv4Address("192.168.0.2"),
	}
	if !m.Supported() {
		t.Fatal("message should be supported")
	}
	got, err := ParseARPMessage(m.Serialize())
	if err != nil {
		t.Fatal(err)
	}
	if got != m {
		t.Fatalf("round trip mismatch:\n got %+v\nwant %+v", got, m)
	}
}

func TestTCPSegmentRoundTrip(t *testing.T) {
	srcIP := MustParseIPv4Address("10.0.0.1")
	dstIP := MustParseIPv4Address("10.0.0.2")
	seg := TCPSegment{
		SrcPort: 12345,
		DstPort: 80,
		Sender: SenderMessage{
			Seqno:   0xdeadbeef,
			SYN:     true,
			Payload: []byte("hello"),
		},
		Receiver: ReceiverMessage{
			Ackno:      42,
			AcknoSet:   true,
			WindowSize: 4096,
		},
		SrcIP: srcIP,
		DstIP: dstIP,
	}
	b := seg.Serialize()
	got, err := ParseTCPSegment(b, srcIP, dstIP)
	if err != nil {
		t.Fatal(err)
	}
	if got.SrcPort != seg.SrcPort || got.DstPort != seg.DstPort {
		t.Fatalf("ports mismatch: %+v", got)
	}
	if got.Sender.Seqno != seg.Sender.Seqno || !got.Sender.SYN || got.Sender.FIN || got.Sender.RST {
		t.Fatalf("sender message mismatch: %+v", got.Sender)
	}
	if !bytes.Equal(got.Sender.Payload, seg.Sender.Payload) {
		t.Fatalf("payload mismatch: %q", got.Sender.Payload)
	}
	if !got.Receiver.AcknoSet || got.Receiver.Ackno != 42 || got.Receiver.WindowSize != 4096 {
		t.Fatalf("receiver message mismatch: %+v", got.Receiver)
	}
	// 用错的 IP 解析（伪首部不对）必须失败
	// （注意：校验和是加法，源/目的互换求和不变，所以这里要换一个真正不同的地址）
	wrongIP := MustParseIPv4Address("10.0.0.3")
	if _, err := ParseTCPSegment(b, wrongIP, dstIP); err == nil {
		t.Fatal("segment accepted with wrong pseudo-header")
	}
	// 篡改载荷必须失败
	b[len(b)-1] ^= 0x01
	if _, err := ParseTCPSegment(b, srcIP, dstIP); err == nil {
		t.Fatal("corrupted segment accepted")
	}
}

func TestTCPSegmentNoACK(t *testing.T) {
	srcIP := MustParseIPv4Address("1.1.1.1")
	dstIP := MustParseIPv4Address("2.2.2.2")
	seg := TCPSegment{
		Sender:   SenderMessage{Seqno: 7, SYN: true},
		Receiver: ReceiverMessage{AcknoSet: false, WindowSize: 1000},
		SrcIP:    srcIP,
		DstIP:    dstIP,
	}
	got, err := ParseTCPSegment(seg.Serialize(), srcIP, dstIP)
	if err != nil {
		t.Fatal(err)
	}
	if got.Receiver.AcknoSet {
		t.Fatal("AcknoSet should be false when ACK flag not set")
	}
}

func TestSeqLen(t *testing.T) {
	cases := []struct {
		msg  SenderMessage
		want uint64
	}{
		{SenderMessage{}, 0},
		{SenderMessage{SYN: true}, 1},
		{SenderMessage{FIN: true}, 1},
		{SenderMessage{Payload: []byte("abc")}, 3},
		{SenderMessage{SYN: true, Payload: []byte("abc"), FIN: true}, 5},
	}
	for _, c := range cases {
		if got := c.msg.SeqLen(); got != c.want {
			t.Fatalf("%+v.SeqLen() = %d, want %d", c.msg, got, c.want)
		}
	}
}
