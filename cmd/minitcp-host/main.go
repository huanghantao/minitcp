// minitcp-host 是 Week 8 实验的主角：一台跑我们自己协议栈的"主机"。
//
// 它不是模拟——它通过 UDP 隧道连到真实的 Docker 网络里，
// 用我们写的 ByteStream/Reassembler/TCP/NetworkInterface 处理每一个字节。
//
// 两种模式：
//
//	send：把 -payload 发给对端，收回回声并校验（实验的"客户端"）
//	echo：把收到的数据原样写回（实验的"服务端"）
package main

import (
	"bytes"
	"flag"
	"log"
	"os"
	"time"

	"minitcp/reference/netif"
	"minitcp/reference/reassembler"
	"minitcp/reference/stream"
	"minitcp/reference/tcp"
	"minitcp/sim"
	"minitcp/tunnel"
	"minitcp/wire"
)

func main() {
	var (
		mode       = flag.String("mode", "echo", "echo | send")
		listen     = flag.String("listen", ":5000", "UDP 隧道监听地址")
		peerAddr   = flag.String("peer", "", "UDP 隧道对端地址 host:port")
		ip         = flag.String("ip", "", "本机的 overlay IP（如 192.168.1.10）")
		gateway    = flag.String("gateway", "", "默认网关的 overlay IP")
		mac        = flag.String("mac", "", "本机的 overlay MAC")
		localPort  = flag.Int("local-port", 12345, "本机 TCP 端口")
		remoteIP   = flag.String("remote-ip", "", "对端的 overlay IP（send 模式必填）")
		remotePort = flag.Int("remote-port", 80, "对端 TCP 端口")
		payload    = flag.String("payload", "hello minitcp", "send 模式要发送的数据")
		rto        = flag.Uint64("rto", 200, "初始重传超时（毫秒）")
		verbose    = flag.Bool("v", false, "打印每一个 TCP 段")
	)
	flag.Parse()

	if *peerAddr == "" || *ip == "" || *gateway == "" || *mac == "" {
		log.Fatal("必须指定 -peer -ip -gateway -mac")
	}

	// ---- 组装协议栈（全部是我们在课程里写的组件）----
	const capacity = 1 << 20
	in := stream.New(capacity)
	out := stream.New(capacity)
	sender := tcp.NewSender(in, tcp.Wrap32(42), *rto)
	receiver := tcp.NewReceiver(reassembler.New(out))

	localIP := wire.MustParseIPv4Address(*ip)
	gwIP := wire.MustParseIPv4Address(*gateway)
	eth := wire.MustParseEthernetAddress(*mac)

	var remoteIPWire wire.IPv4Address
	var rport uint16
	if *mode == "send" {
		if *remoteIP == "" {
			log.Fatal("send 模式必须指定 -remote-ip")
		}
		remoteIPWire = wire.MustParseIPv4Address(*remoteIP)
		rport = uint16(*remotePort)
	}
	peer := sim.NewPeer(localIP, uint16(*localPort), remoteIPWire, rport, in, sender, receiver, out)

	// ---- 接上网线（UDP 隧道）----
	w, err := tunnel.NewUDPWire(*listen, *peerAddr)
	if err != nil {
		log.Fatalf("隧道建立失败: %v", err)
	}
	defer w.Close()
	port := &framePort{w: w}
	iface := netif.New("eth0", port, eth, localIP)

	log.Printf("minitcp 主机上线: ip=%s mac=%s gateway=%s mode=%s", localIP, eth, gwIP, *mode)

	// ---- 应用逻辑状态 ----
	want := []byte(*payload)
	var got []byte
	started := false
	closed := false
	closeAt := time.Time{}
	deadline := time.Now().Add(120 * time.Second)

	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		// 收：隧道里的以太网帧 → 网络接口
		for {
			b, ok := w.TryRecv()
			if !ok {
				break
			}
			if f, err := wire.ParseEthernetFrame(b); err == nil {
				iface.RecvFrame(f)
			}
		}
		iface.Tick(5)
		peer.Tick(5)

		// IP 层 → TCP 层
		for _, d := range iface.DrainReceived() {
			if d.Header.Protocol != wire.ProtocolTCP {
				continue
			}
			seg, err := wire.ParseTCPSegment(d.Payload, d.Header.Src, d.Header.Dst)
			if err != nil {
				continue
			}
			if *verbose {
				log.Printf("<< %s", seg)
			}
			peer.Receive(seg)
		}

		// 应用
		switch *mode {
		case "send":
			if !started {
				peer.Write(want)
				peer.Close()
				started = true
				log.Printf("发送 %d 字节，等待回声……", len(want))
			}
			if n := peer.BytesBuffered(); n > 0 {
				got = append(got, peer.Read(n)...)
			}
			if peer.Finished() {
				if bytes.Equal(got, want) {
					log.Printf("SUCCESS: 收到回声 %d 字节，与发送完全一致 ✓", len(got))
					os.Exit(0)
				}
				log.Fatalf("FAIL: 回声与发送不一致（got %d bytes, want %d）", len(got), len(want))
			}
		case "echo":
			if n := peer.BytesBuffered(); n > 0 {
				data := peer.Read(n)
				log.Printf("回声 %d 字节", len(data))
				peer.Write(data)
			}
			if !closed && peer.Finished() {
				peer.Close()
				closed = true
				closeAt = time.Now()
				log.Printf("对端已关闭，回显完毕，再见")
			}
			if closed && time.Since(closeAt) > 3*time.Second {
				os.Exit(0)
			}
		}

		// TCP 层 → IP 层 → 网卡
		for _, seg := range peer.TakeSegments() {
			if *verbose {
				log.Printf(">> %s", seg)
			}
			d := wire.IPv4Datagram{
				Header: wire.IPv4Header{
					TTL:      64,
					Protocol: wire.ProtocolTCP,
					Src:      localIP,
					Dst:      peer.RemoteIP,
				},
				Payload: seg.Serialize(),
			}
			iface.SendDatagram(d, gwIP)
		}

		if time.Now().After(deadline) {
			log.Fatalf("超时：120 秒内未完成（got %d/%d bytes）", len(got), len(want))
		}
	}
}

// framePort 把网络接口的出口绑到 UDP 隧道上。
type framePort struct {
	w *tunnel.UDPWire
}

func (p *framePort) Transmit(_ *netif.Interface, f wire.EthernetFrame) {
	_ = p.w.Send(f.Serialize())
}
