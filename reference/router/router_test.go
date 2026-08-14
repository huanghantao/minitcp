package router

import (
	"testing"

	"minitcp/reference/netif"
	"minitcp/sim"
	"minitcp/wire"
)

// 测试辅助 -------------------------------------------------------------

// collectPort 收集接口发出的帧
type collectPort struct {
	frames []wire.EthernetFrame
}

func (p *collectPort) Transmit(_ *netif.Interface, f wire.EthernetFrame) {
	p.frames = append(p.frames, f)
}

func dgram(src, dst string, ttl uint8, payload string) wire.IPv4Datagram {
	return wire.IPv4Datagram{
		Header: wire.IPv4Header{
			TTL:      ttl,
			Protocol: 200, // 随便一个协议号
			Src:      wire.MustParseIPv4Address(src),
			Dst:      wire.MustParseIPv4Address(dst),
		},
		Payload: []byte(payload),
	}
}

// ipv4FrameTo 构造发给指定 MAC 的 IPv4 帧（把数据报"打进"接口）
func ipv4FrameTo(dstEth wire.EthernetAddress, d wire.IPv4Datagram) wire.EthernetFrame {
	return wire.EthernetFrame{
		Header: wire.EthernetHeader{
			Dst:  dstEth,
			Src:  wire.MustParseEthernetAddress("02:11:11:11:11:11"),
			Type: wire.EtherTypeIPv4,
		},
		Payload: d.Serialize(),
	}
}

// lastARPRequestTarget 取出收集到的最后一个 ARP 请求询问的 IP
func lastARPRequestTarget(t *testing.T, p *collectPort) wire.IPv4Address {
	t.Helper()
	if len(p.frames) == 0 {
		t.Fatal("no frames emitted")
	}
	f := p.frames[len(p.frames)-1]
	if f.Header.Type != wire.EtherTypeARP {
		t.Fatalf("last frame is not ARP: %s", f)
	}
	m, err := wire.ParseARPMessage(f.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if m.Opcode != wire.ARPOpcodeRequest {
		t.Fatalf("last ARP is not a request: %s", m)
	}
	return m.TargetIP
}

// 最长前缀匹配 -----------------------------------------------------------

func TestLongestPrefixMatch(t *testing.T) {
	// 路由器有两个接口、三条路由：
	//   10.0.0.0/8   → 接口0，下一跳 172.16.0.1
	//   10.1.0.0/16  → 接口1，下一跳 172.17.0.1（更精确！）
	//   0.0.0.0/0    → 接口0，下一跳 172.16.0.254（默认路由）
	r := New()
	port0, port1 := &collectPort{}, &collectPort{}
	if0 := netif.New("r0", port0,
		wire.MustParseEthernetAddress("02:00:00:00:00:10"), wire.MustParseIPv4Address("172.16.0.2"))
	if1 := netif.New("r1", port1,
		wire.MustParseEthernetAddress("02:00:00:00:00:11"), wire.MustParseIPv4Address("172.17.0.2"))
	r.AddInterface(if0)
	r.AddInterface(if1)
	h1 := wire.MustParseIPv4Address("172.16.0.1")
	h2 := wire.MustParseIPv4Address("172.17.0.1")
	h3 := wire.MustParseIPv4Address("172.16.0.254")
	r.AddRoute(uint32(wire.MustParseIPv4Address("10.0.0.0")), 8, &h1, 0)
	r.AddRoute(uint32(wire.MustParseIPv4Address("10.1.0.0")), 16, &h2, 1)
	r.AddRoute(0, 0, &h3, 0)

	inject := func(dst string) {
		d := dgram("1.1.1.1", dst, 64, "x")
		if0.RecvFrame(ipv4FrameTo(if0.EthernetAddress(), d))
	}

	// 10.1.2.3 命中 /16（接口1）：应向 172.17.0.1 发 ARP
	inject("10.1.2.3")
	r.Route()
	if got := lastARPRequestTarget(t, port1); got != h2 {
		t.Fatalf("10.1.2.3 routed to %s on if1, want %s", got, h2)
	}

	// 10.2.3.4 只命中 /8（接口0）：应向 172.16.0.1 发 ARP
	inject("10.2.3.4")
	r.Route()
	if got := lastARPRequestTarget(t, port0); got != h1 {
		t.Fatalf("10.2.3.4 routed to %s on if0, want %s", got, h1)
	}

	// 8.8.8.8 只命中默认路由（接口0）：应向 172.16.0.254 发 ARP
	inject("8.8.8.8")
	r.Route()
	if got := lastARPRequestTarget(t, port0); got != h3 {
		t.Fatalf("8.8.8.8 routed to %s on if0, want %s", got, h3)
	}
}

// 无路由则丢弃 -----------------------------------------------------------

func TestNoRouteDrops(t *testing.T) {
	r := New()
	port0 := &collectPort{}
	if0 := netif.New("r0", port0,
		wire.MustParseEthernetAddress("02:00:00:00:00:20"), wire.MustParseIPv4Address("172.16.0.2"))
	r.AddInterface(if0)
	// 一条很窄的路由：只覆盖 10.1.2.0/24，直连
	r.AddRoute(uint32(wire.MustParseIPv4Address("10.1.2.0")), 24, nil, 0)

	if0.RecvFrame(ipv4FrameTo(if0.EthernetAddress(), dgram("1.1.1.1", "9.9.9.9", 64, "x")))
	r.Route()
	if len(port0.frames) != 0 {
		t.Fatalf("datagram without route should be dropped, got frame %s", port0.frames[0])
	}
}

// TTL 处理 ---------------------------------------------------------------

func TestTTLDecremented(t *testing.T) {
	// 直连路由 + 预先解决好 ARP，检查转发后 TTL = 原值 - 1
	r := New()
	seg := sim.NewMedium[*netif.Interface]("seg", 1, 0, 0)
	routerIf := netif.New("r0", seg,
		wire.MustParseEthernetAddress("02:00:00:00:00:30"), wire.MustParseIPv4Address("10.0.0.1"))
	dstIf := netif.New("h0", seg,
		wire.MustParseEthernetAddress("02:00:00:00:00:31"), wire.MustParseIPv4Address("10.0.0.2"))
	seg.Attach(routerIf)
	seg.Attach(dstIf)
	r.AddInterface(routerIf)
	r.AddRoute(uint32(wire.MustParseIPv4Address("10.0.0.0")), 24, nil, 0)

	routerIf.RecvFrame(ipv4FrameTo(routerIf.EthernetAddress(), dgram("1.1.1.1", "10.0.0.2", 64, "ping")))
	// 跑几轮：ARP 请求/应答 → 转发
	for i := 0; i < 5; i++ {
		seg.Tick(10)
		r.Route()
	}
	got := dstIf.DrainReceived()
	if len(got) != 1 {
		t.Fatalf("dst received %d datagrams, want 1", len(got))
	}
	if got[0].Header.TTL != 63 {
		t.Fatalf("TTL = %d, want 63", got[0].Header.TTL)
	}
	if string(got[0].Payload) != "ping" {
		t.Fatalf("payload = %q", got[0].Payload)
	}
}

func TestTTLExpiredDrops(t *testing.T) {
	r := New()
	seg := sim.NewMedium[*netif.Interface]("seg", 1, 0, 0)
	routerIf := netif.New("r0", seg,
		wire.MustParseEthernetAddress("02:00:00:00:00:40"), wire.MustParseIPv4Address("10.0.0.1"))
	dstIf := netif.New("h0", seg,
		wire.MustParseEthernetAddress("02:00:00:00:00:41"), wire.MustParseIPv4Address("10.0.0.2"))
	seg.Attach(routerIf)
	seg.Attach(dstIf)
	r.AddInterface(routerIf)
	r.AddRoute(uint32(wire.MustParseIPv4Address("10.0.0.0")), 24, nil, 0)

	// TTL=1：路由器减到 0，直接丢弃（连 ARP 请求都不该发）
	routerIf.RecvFrame(ipv4FrameTo(routerIf.EthernetAddress(), dgram("1.1.1.1", "10.0.0.2", 1, "ping")))
	for i := 0; i < 5; i++ {
		seg.Tick(10)
		r.Route()
	}
	if n := len(dstIf.DrainReceived()); n != 0 {
		t.Fatalf("TTL-expired datagram should be dropped, dst got %d", n)
	}
}

// 跨网段端到端 -----------------------------------------------------------

func TestRouteBetweenTwoSegments(t *testing.T) {
	// 拓扑：hostA -- seg1 -- router -- seg2 -- hostB
	seg1 := sim.NewMedium[*netif.Interface]("seg1", 1, 0, 0)
	seg2 := sim.NewMedium[*netif.Interface]("seg2", 2, 0, 0)

	hostA := netif.New("hostA", seg1,
		wire.MustParseEthernetAddress("02:00:00:00:0a:01"), wire.MustParseIPv4Address("192.168.1.10"))
	hostB := netif.New("hostB", seg2,
		wire.MustParseEthernetAddress("02:00:00:00:0b:01"), wire.MustParseIPv4Address("10.0.2.10"))

	r := New()
	r0 := netif.New("r0", seg1,
		wire.MustParseEthernetAddress("02:00:00:00:10:01"), wire.MustParseIPv4Address("192.168.1.1"))
	r1 := netif.New("r1", seg2,
		wire.MustParseEthernetAddress("02:00:00:00:20:01"), wire.MustParseIPv4Address("10.0.2.1"))
	seg1.Attach(hostA)
	seg1.Attach(r0)
	seg2.Attach(r1)
	seg2.Attach(hostB)
	r.AddInterface(r0)
	r.AddInterface(r1)
	r.AddRoute(uint32(wire.MustParseIPv4Address("192.168.1.0")), 24, nil, 0)
	r.AddRoute(uint32(wire.MustParseIPv4Address("10.0.2.0")), 24, nil, 1)

	// hostA 发给另一个网段的 hostB：下一跳是默认网关 192.168.1.1
	hostA.SendDatagram(
		dgram("192.168.1.10", "10.0.2.10", 64, "across the router"),
		wire.MustParseIPv4Address("192.168.1.1"))

	for i := 0; i < 10; i++ {
		seg1.Tick(10)
		seg2.Tick(10)
		r.Route()
	}

	got := hostB.DrainReceived()
	if len(got) != 1 {
		t.Fatalf("hostB received %d datagrams, want 1", len(got))
	}
	if string(got[0].Payload) != "across the router" {
		t.Fatalf("payload = %q", got[0].Payload)
	}
	if got[0].Header.TTL != 63 {
		t.Fatalf("TTL = %d, want 63 (router should decrement)", got[0].Header.TTL)
	}
	// hostA 不应收到任何东西
	if n := len(hostA.DrainReceived()); n != 0 {
		t.Fatalf("hostA should receive nothing, got %d", n)
	}
}
