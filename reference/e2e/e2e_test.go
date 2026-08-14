// Package e2e 是端到端测试：把前面几周做的所有组件组装起来，
// 验证"两台主机真的能通过我们的协议栈可靠地传数据"。
//
//	TestTCPOverLossyLink  —— Week 7：两台主机用一根会丢包的网线直连
//	TestTCPOverRouter     —— Week 8：两台主机在不同网段，隔着我们自己写的路由器
package e2e

import (
	"bytes"
	"math/rand"
	"testing"

	"minitcp/reference/netif"
	"minitcp/reference/reassembler"
	"minitcp/reference/router"
	"minitcp/reference/stream"
	"minitcp/reference/tcp"
	"minitcp/sim"
	"minitcp/wire"
)

// makePeer 用指定组件组装连接的一端（capacity 是两条字节流的容量）
func makePeer(localIP string, localPort uint16, remoteIP string, remotePort uint16,
	isn uint32, rto uint64, capacity uint64) *sim.Peer {
	in := stream.New(capacity)
	out := stream.New(capacity)
	sender := tcp.NewSender(in, tcp.Wrap32(isn), rto)
	receiver := tcp.NewReceiver(reassembler.New(out))
	return sim.NewPeer(
		wire.MustParseIPv4Address(localIP), localPort,
		wire.MustParseIPv4Address(remoteIP), remotePort,
		in, sender, receiver, out)
}

// Week 7：两台主机直连，链路有时延、会丢包 -----------------------------

func TestTCPOverLossyLink(t *testing.T) {
	const capacity = 1 << 16 // 64KB
	client := makePeer("10.0.0.1", 12345, "10.0.0.2", 80, 42, 100, capacity)
	server := makePeer("10.0.0.2", 80, "0.0.0.0", 0, 137, 100, capacity) // 服务端对端未知，等 SYN

	// 生成 48KB 随机数据
	rng := rand.New(rand.NewSource(99))
	data := make([]byte, 48*1024)
	rng.Read(data)

	link := sim.NewLink(client, server, sim.LinkConfig{
		DelayMs:  10,
		LossRate: 0.05, // 5% 丢包：重传机制必须出手
		Seed:     7,
	})

	// 客户端把数据全部写入并关闭
	if n := client.Write(data); n != len(data) {
		t.Fatalf("client wrote %d of %d bytes", n, len(data))
	}
	client.Close()

	// 跑模拟直到服务端收完（或步数耗尽）
	var got []byte
	finished := false
	for step := 0; step < 20000; step++ {
		link.Step(10)
		if b := server.Read(server.BytesBuffered()); len(b) > 0 {
			got = append(got, b...)
		}
		if server.Finished() {
			finished = true
			break
		}
	}
	if !finished {
		t.Fatalf("transfer did not finish (got %d of %d bytes)", len(got), len(data))
	}
	if !bytes.Equal(got, data) {
		t.Fatal("data corrupted in transfer")
	}
	if link.Now() == 0 {
		t.Fatal("link clock did not advance")
	}
	t.Logf("transfer finished at t=%dms", link.Now())
}

// Week 7 补充：完美链路上的三次握手应该干净利落 -------------------------

func TestTCPHandshakeFlags(t *testing.T) {
	const capacity = 1 << 16
	client := makePeer("10.0.0.1", 12345, "10.0.0.2", 80, 42, 100, capacity)
	server := makePeer("10.0.0.2", 80, "0.0.0.0", 0, 137, 100, capacity)
	link := sim.NewLink(client, server, sim.LinkConfig{DelayMs: 5, Seed: 1})

	client.Write([]byte("hi"))
	// 第一步：客户端的 SYN 发出去
	segs := client.TakeSegments()
	if len(segs) != 1 || !segs[0].Sender.SYN {
		t.Fatalf("client should emit exactly one SYN, got %+v", segs)
	}
	// 交付给服务端：服务端应回 SYN+ACK（一个段里同时带 SYN 和对客户端 SYN 的确认）
	for _, s := range segs {
		server.Receive(s)
	}
	reply := server.TakeSegments()
	if len(reply) != 1 || !reply[0].Sender.SYN || !reply[0].Receiver.AcknoSet {
		t.Fatalf("server should emit SYN+ACK, got %+v", reply)
	}
	if want := uint32(tcp.Wrap32(42).Add(1)); reply[0].Receiver.Ackno != want {
		t.Fatalf("SYN-ACK ackno = %d, want %d", reply[0].Receiver.Ackno, want)
	}
	// 交付给客户端：客户端回 ACK，然后数据上路
	for _, s := range reply {
		client.Receive(s)
	}
	third := client.TakeSegments()
	if len(third) == 0 {
		t.Fatal("client should send ACK/data after handshake")
	}
	if !third[0].Receiver.AcknoSet {
		t.Fatal("client's segment should carry ACK")
	}
	_ = link
}

// Week 8：两台主机隔着路由器 ---------------------------------------------

func TestTCPOverRouter(t *testing.T) {
	const capacity = 1 << 16
	// 拓扑：client(192.168.1.10) -- seg1 -- router -- seg2 -- server(10.0.2.10)
	seg1 := sim.NewMedium[*netif.Interface]("seg1", 11, 0.02, 0.01) // 2% 丢帧，1% 损坏
	seg2 := sim.NewMedium[*netif.Interface]("seg2", 22, 0.02, 0.01)

	clientPeer := makePeer("192.168.1.10", 12345, "10.0.2.10", 80, 42, 100, capacity)
	serverPeer := makePeer("10.0.2.10", 80, "0.0.0.0", 0, 137, 100, capacity)

	clientIf := netif.New("client-eth0", seg1,
		wire.MustParseEthernetAddress("02:00:00:00:0a:10"), wire.MustParseIPv4Address("192.168.1.10"))
	serverIf := netif.New("server-eth0", seg2,
		wire.MustParseEthernetAddress("02:00:00:00:0b:10"), wire.MustParseIPv4Address("10.0.2.10"))
	client := sim.NewHost(wire.MustParseIPv4Address("192.168.1.10"),
		wire.MustParseIPv4Address("192.168.1.1"), clientPeer, clientIf)
	server := sim.NewHost(wire.MustParseIPv4Address("10.0.2.10"),
		wire.MustParseIPv4Address("10.0.2.1"), serverPeer, serverIf)

	r := router.New()
	r0 := netif.New("router-eth0", seg1,
		wire.MustParseEthernetAddress("02:00:00:00:10:01"), wire.MustParseIPv4Address("192.168.1.1"))
	r1 := netif.New("router-eth1", seg2,
		wire.MustParseEthernetAddress("02:00:00:00:20:01"), wire.MustParseIPv4Address("10.0.2.1"))
	r.AddInterface(r0)
	r.AddInterface(r1)
	seg1.Attach(clientIf)
	seg1.Attach(r0)
	seg2.Attach(r1)
	seg2.Attach(serverIf)
	r.AddRoute(uint32(wire.MustParseIPv4Address("192.168.1.0")), 24, nil, 0)
	r.AddRoute(uint32(wire.MustParseIPv4Address("10.0.2.0")), 24, nil, 1)

	rng := rand.New(rand.NewSource(5))
	data := make([]byte, 32*1024)
	rng.Read(data)
	if n := client.Peer.Write(data); n != len(data) {
		t.Fatalf("client wrote %d of %d", n, len(data))
	}
	client.Peer.Close()

	var got []byte
	finished := false
	for step := 0; step < 40000; step++ {
		client.Tick(10)
		server.Tick(10)
		r0.Tick(10)
		r1.Tick(10)
		client.PumpNet()
		server.PumpNet()
		r.Route()
		if b := server.Peer.Read(server.Peer.BytesBuffered()); len(b) > 0 {
			got = append(got, b...)
		}
		if server.Peer.Finished() {
			finished = true
			break
		}
	}
	if !finished {
		t.Fatalf("transfer did not finish (got %d of %d bytes)", len(got), len(data))
	}
	if !bytes.Equal(got, data) {
		t.Fatal("data corrupted across router")
	}
	t.Logf("seg1: %+v", seg1.Stats)
	t.Logf("seg2: %+v", seg2.Stats)
}
