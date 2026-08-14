package netif

import (
	"bytes"
	"testing"

	"minitcp/wire"
)

// 测试辅助 -------------------------------------------------------------

// fakePort 收集接口发出的所有帧
type fakePort struct {
	frames []wire.EthernetFrame
}

func (p *fakePort) Transmit(_ *Interface, f wire.EthernetFrame) {
	p.frames = append(p.frames, f)
}

type ifFixture struct {
	t     *testing.T
	port  *fakePort
	iface *Interface
	eth   wire.EthernetAddress
	ip    wire.IPv4Address
}

func newIFFixture(t *testing.T, eth, ip string) *ifFixture {
	t.Helper()
	port := &fakePort{}
	e := wire.MustParseEthernetAddress(eth)
	a := wire.MustParseIPv4Address(ip)
	return &ifFixture{t: t, port: port, iface: New("eth0", port, e, a), eth: e, ip: a}
}

func makeDatagram(src, dst string) wire.IPv4Datagram {
	return wire.IPv4Datagram{
		Header: wire.IPv4Header{
			TTL:      64,
			Protocol: wire.ProtocolTCP,
			Src:      wire.MustParseIPv4Address(src),
			Dst:      wire.MustParseIPv4Address(dst),
		},
		Payload: []byte("hello"),
	}
}

func makeARPFrame(srcEth wire.EthernetAddress, dstEth wire.EthernetAddress, m wire.ARPMessage) wire.EthernetFrame {
	return wire.EthernetFrame{
		Header:  wire.EthernetHeader{Dst: dstEth, Src: srcEth, Type: wire.EtherTypeARP},
		Payload: m.Serialize(),
	}
}

func arpMsg(opcode uint16, senderEth wire.EthernetAddress, senderIP, targetIP string, targetEth wire.EthernetAddress) wire.ARPMessage {
	return wire.ARPMessage{
		HardwareType:     wire.ARPHardwareTypeEthernet,
		ProtocolType:     wire.EtherTypeIPv4,
		HardwareAddrSize: 6,
		ProtocolAddrSize: 4,
		Opcode:           opcode,
		SenderEthernet:   senderEth,
		SenderIP:         wire.MustParseIPv4Address(senderIP),
		TargetEthernet:   targetEth,
		TargetIP:         wire.MustParseIPv4Address(targetIP),
	}
}

// expectFrame 校验发出的下一帧（与 want 逐字节比较序列化结果）
func (f *ifFixture) expectFrame(want wire.EthernetFrame) {
	f.t.Helper()
	if len(f.port.frames) == 0 {
		f.t.Fatalf("expected a frame %s, got none", want)
	}
	got := f.port.frames[0]
	f.port.frames = f.port.frames[1:]
	if !bytes.Equal(got.Serialize(), want.Serialize()) {
		f.t.Fatalf("frame mismatch:\n got %s\nwant %s", got, want)
	}
}

func (f *ifFixture) expectNoFrame() {
	f.t.Helper()
	if len(f.port.frames) != 0 {
		f.t.Fatalf("expected no frame, got %s", f.port.frames[0])
	}
}

// expectARPRequest 校验下一帧是询问 targetIP 的 ARP 广播请求
func (f *ifFixture) expectARPRequest(targetIP string) {
	f.t.Helper()
	want := makeARPFrame(f.eth, wire.BroadcastEthernetAddress,
		arpMsg(wire.ARPOpcodeRequest, f.eth, f.ip.String(), targetIP, wire.EthernetAddress{}))
	f.expectFrame(want)
}

// expectIPv4Frame 校验下一帧是发给 dstEth 的 IPv4 数据报
func (f *ifFixture) expectIPv4Frame(dstEth wire.EthernetAddress, d wire.IPv4Datagram) {
	f.t.Helper()
	want := wire.EthernetFrame{
		Header:  wire.EthernetHeader{Dst: dstEth, Src: f.eth, Type: wire.EtherTypeIPv4},
		Payload: d.Serialize(),
	}
	f.expectFrame(want)
}

// 典型 ARP 流程 -----------------------------------------------------------

func TestTypicalARPWorkflow(t *testing.T) {
	f := newIFFixture(t, "02:00:00:00:00:01", "4.3.2.1")
	targetEth := wire.MustParseEthernetAddress("02:aa:bb:cc:dd:01")

	d := makeDatagram("5.6.7.8", "13.12.11.10")
	f.iface.SendDatagram(d, wire.MustParseIPv4Address("192.168.0.1"))
	f.expectARPRequest("192.168.0.1") // 不知道 MAC，先广播问
	f.expectNoFrame()

	f.iface.Tick(800)
	f.expectNoFrame() // 光等不会有动静

	// ARP 应答到达：排队的数据报立刻发出
	f.iface.RecvFrame(makeARPFrame(targetEth, f.eth,
		arpMsg(wire.ARPOpcodeReply, targetEth, "192.168.0.1", "4.3.2.1", f.eth)))
	f.expectIPv4Frame(targetEth, d)
	f.expectNoFrame()

	// 收到一个给我们的 IPv4 帧：进入接收队列
	reply := makeDatagram("13.12.11.10", "5.6.7.8")
	f.iface.RecvFrame(wire.EthernetFrame{
		Header:  wire.EthernetHeader{Dst: f.eth, Src: targetEth, Type: wire.EtherTypeIPv4},
		Payload: reply.Serialize(),
	})
	got := f.iface.DrainReceived()
	if len(got) != 1 || !bytes.Equal(got[0].Payload, reply.Payload) {
		t.Fatalf("received datagrams = %+v", got)
	}
	f.expectNoFrame()

	// 发给别人的帧：直接忽略
	anotherEth := wire.MustParseEthernetAddress("02:ff:ff:ff:ff:01")
	f.iface.RecvFrame(wire.EthernetFrame{
		Header:  wire.EthernetHeader{Dst: anotherEth, Src: targetEth, Type: wire.EtherTypeIPv4},
		Payload: reply.Serialize(),
	})
	if n := len(f.iface.DrainReceived()); n != 0 {
		t.Fatalf("frame to other address should be ignored, got %d datagrams", n)
	}
}

// 应答 ARP 请求 -----------------------------------------------------------

func TestReplyToARPRequest(t *testing.T) {
	f := newIFFixture(t, "02:00:00:00:00:02", "5.5.5.5")
	remoteEth := wire.MustParseEthernetAddress("02:aa:bb:cc:dd:02")

	// 问的是别人的 IP：不理
	f.iface.RecvFrame(makeARPFrame(remoteEth, wire.BroadcastEthernetAddress,
		arpMsg(wire.ARPOpcodeRequest, remoteEth, "10.0.1.1", "7.7.7.7", wire.EthernetAddress{})))
	f.expectNoFrame()

	// 问的是我们的 IP：单播回复
	f.iface.RecvFrame(makeARPFrame(remoteEth, wire.BroadcastEthernetAddress,
		arpMsg(wire.ARPOpcodeRequest, remoteEth, "10.0.1.1", "5.5.5.5", wire.EthernetAddress{})))
	f.expectFrame(makeARPFrame(f.eth, remoteEth,
		arpMsg(wire.ARPOpcodeReply, f.eth, "5.5.5.5", "10.0.1.1", remoteEth)))
	f.expectNoFrame()
}

// 从 ARP 请求里也能学习映射 -----------------------------------------------

func TestLearnFromARPRequest(t *testing.T) {
	f := newIFFixture(t, "02:00:00:00:00:03", "5.5.5.5")
	remoteEth := wire.MustParseEthernetAddress("02:aa:bb:cc:dd:03")

	f.iface.RecvFrame(makeARPFrame(remoteEth, wire.BroadcastEthernetAddress,
		arpMsg(wire.ARPOpcodeRequest, remoteEth, "10.0.1.1", "5.5.5.5", wire.EthernetAddress{})))
	f.expectFrame(makeARPFrame(f.eth, remoteEth,
		arpMsg(wire.ARPOpcodeReply, f.eth, "5.5.5.5", "10.0.1.1", remoteEth)))

	// 已经学到 10.0.1.1 的 MAC：再发数据报不必 ARP
	d := makeDatagram("5.5.5.5", "10.0.1.1")
	f.iface.SendDatagram(d, wire.MustParseIPv4Address("10.0.1.1"))
	f.expectIPv4Frame(remoteEth, d)
	f.expectNoFrame()
}

// ARP 请求 5 秒内不重复 ---------------------------------------------------

func TestPendingMappingLastsFiveSeconds(t *testing.T) {
	f := newIFFixture(t, "02:00:00:00:00:04", "1.2.3.4")
	nextHop := wire.MustParseIPv4Address("10.0.0.1")

	f.iface.SendDatagram(makeDatagram("5.6.7.8", "13.12.11.10"), nextHop)
	f.expectARPRequest("10.0.0.1")
	f.expectNoFrame()

	f.iface.Tick(4990)
	f.iface.SendDatagram(makeDatagram("17.17.17.17", "18.18.18.18"), nextHop)
	f.expectNoFrame() // 5 秒内不重复问

	f.iface.Tick(20) // 总共过去 5010ms
	f.iface.SendDatagram(makeDatagram("42.41.40.39", "13.12.11.10"), nextHop)
	f.expectARPRequest("10.0.0.1") // 该重新问了
	f.expectNoFrame()
}

// ARP 缓存 30 秒过期 -------------------------------------------------------

func TestActiveMappingLastsThirtySeconds(t *testing.T) {
	f := newIFFixture(t, "02:00:00:00:00:05", "4.3.2.1")
	targetEth := wire.MustParseEthernetAddress("02:aa:bb:cc:dd:05")
	nextHop := wire.MustParseIPv4Address("192.168.0.1")

	d := makeDatagram("5.6.7.8", "13.12.11.10")
	f.iface.SendDatagram(d, nextHop)
	f.expectARPRequest("192.168.0.1")
	f.iface.RecvFrame(makeARPFrame(targetEth, f.eth,
		arpMsg(wire.ARPOpcodeReply, targetEth, "192.168.0.1", "4.3.2.1", f.eth)))
	f.expectIPv4Frame(targetEth, d)

	// 10 秒、20 秒：缓存有效，直接发
	f.iface.Tick(10000)
	d2 := makeDatagram("5.6.7.8", "13.12.11.11")
	f.iface.SendDatagram(d2, nextHop)
	f.expectIPv4Frame(targetEth, d2)
	f.iface.Tick(10000)
	d3 := makeDatagram("5.6.7.8", "13.12.11.12")
	f.iface.SendDatagram(d3, nextHop)
	f.expectIPv4Frame(targetEth, d3)

	// 31 秒：缓存过期，重新 ARP
	f.iface.Tick(11000)
	d4 := makeDatagram("5.6.7.8", "13.12.11.13")
	f.iface.SendDatagram(d4, nextHop)
	f.expectARPRequest("192.168.0.1")
	f.expectNoFrame()

	// 新应答把排队数据报发到新 MAC
	newEth := wire.MustParseEthernetAddress("02:aa:bb:cc:dd:55")
	f.iface.RecvFrame(makeARPFrame(newEth, f.eth,
		arpMsg(wire.ARPOpcodeReply, newEth, "192.168.0.1", "4.3.2.1", f.eth)))
	f.expectIPv4Frame(newEth, d4)
	f.expectNoFrame()
}

// 不同 IP 的映射互不影响 ---------------------------------------------------

func TestDifferentMappingsIndependent(t *testing.T) {
	f := newIFFixture(t, "02:00:00:00:00:06", "10.0.0.1")
	eth1 := wire.MustParseEthernetAddress("02:aa:bb:cc:dd:11")
	eth2 := wire.MustParseEthernetAddress("02:aa:bb:cc:dd:22")

	// 通过两条 ARP 请求学到两条映射（每条都会引来我们的应答）
	f.iface.RecvFrame(makeARPFrame(eth1, wire.BroadcastEthernetAddress,
		arpMsg(wire.ARPOpcodeRequest, eth1, "10.0.0.100", "10.0.0.1", wire.EthernetAddress{})))
	f.expectFrame(makeARPFrame(f.eth, eth1,
		arpMsg(wire.ARPOpcodeReply, f.eth, "10.0.0.1", "10.0.0.100", eth1)))
	f.iface.RecvFrame(makeARPFrame(eth2, wire.BroadcastEthernetAddress,
		arpMsg(wire.ARPOpcodeRequest, eth2, "10.0.0.200", "10.0.0.1", wire.EthernetAddress{})))
	f.expectFrame(makeARPFrame(f.eth, eth2,
		arpMsg(wire.ARPOpcodeReply, f.eth, "10.0.0.1", "10.0.0.200", eth2)))

	// 两条映射都可用，各走各的 MAC
	d1 := makeDatagram("10.0.0.1", "10.0.0.100")
	f.iface.SendDatagram(d1, wire.MustParseIPv4Address("10.0.0.100"))
	f.expectIPv4Frame(eth1, d1)
	d2 := makeDatagram("10.0.0.1", "10.0.0.200")
	f.iface.SendDatagram(d2, wire.MustParseIPv4Address("10.0.0.200"))
	f.expectIPv4Frame(eth2, d2)
	f.expectNoFrame()

	// 第一条过期后，只有它要重新 ARP；第二条不受影响
	f.iface.Tick(ARPEntryTTLms + 1)
	d3 := makeDatagram("10.0.0.1", "10.0.0.100")
	f.iface.SendDatagram(d3, wire.MustParseIPv4Address("10.0.0.100"))
	f.expectARPRequest("10.0.0.100")
	d4 := makeDatagram("10.0.0.1", "10.0.0.200")
	f.iface.SendDatagram(d4, wire.MustParseIPv4Address("10.0.0.200"))
	f.expectARPRequest("10.0.0.200") // 第二条也过期了（同时学到的）
	f.expectNoFrame()
}
