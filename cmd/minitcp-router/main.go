// minitcp-router 是 Week 8 实验的路由器：跑我们自己写的 Router。
//
// 它有两张"网卡"（两条 UDP 隧道），分别连着两个网段，
// 用我们实现的 NetworkInterface(ARP) + Router(最长前缀匹配)
// 在两个网段之间转发 overlay IPv4 数据报。
package main

import (
	"flag"
	"log"
	"time"

	"minitcp/reference/netif"
	"minitcp/reference/router"
	"minitcp/tunnel"
	"minitcp/wire"
)

type legConfig struct {
	listen string
	peer   string
	ip     string
	mac    string
	prefix string
	plen   uint8
}

func main() {
	var (
		listen1 = flag.String("listen1", ":5000", "网段1 隧道监听地址")
		peer1   = flag.String("peer1", "", "网段1 隧道对端地址")
		ip1     = flag.String("ip1", "", "接口1 的 overlay IP")
		mac1    = flag.String("mac1", "", "接口1 的 overlay MAC")
		listen2 = flag.String("listen2", ":5001", "网段2 隧道监听地址")
		peer2   = flag.String("peer2", "", "网段2 隧道对端地址")
		ip2     = flag.String("ip2", "", "接口2 的 overlay IP")
		mac2    = flag.String("mac2", "", "接口2 的 overlay MAC")
		verbose = flag.Bool("v", false, "打印转发的数据报")
	)
	flag.Parse()

	legs := [2]legConfig{
		{listen: *listen1, peer: *peer1, ip: *ip1, mac: *mac1},
		{listen: *listen2, peer: *peer2, ip: *ip2, mac: *mac2},
	}

	r := router.New()
	var ifaces []*netif.Interface
	var wires []*tunnel.UDPWire
	for i, leg := range legs {
		w, err := tunnel.NewUDPWire(leg.listen, leg.peer)
		if err != nil {
			log.Fatalf("隧道 %d 建立失败: %v", i, err)
		}
		defer w.Close()
		iface := netif.New(
			"eth"+string(rune('0'+i)),
			&framePort{w: w},
			wire.MustParseEthernetAddress(leg.mac),
			wire.MustParseIPv4Address(leg.ip),
		)
		ifNum := r.AddInterface(iface)
		// 直连路由：本接口网段的数据报从本接口直接发给目的地址
		prefix := uint32(wire.MustParseIPv4Address(leg.ip)) & 0xffffff00
		r.AddRoute(prefix, 24, nil, ifNum)
		ifaces = append(ifaces, iface)
		wires = append(wires, w)
		log.Printf("接口 eth%d 上线: ip=%s mac=%s peer=%s", i, wire.MustParseIPv4Address(leg.ip), leg.mac, leg.peer)
	}

	log.Printf("minitcp 路由器上线，开始转发")

	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for range ticker.C {
		for i, w := range wires {
			for {
				b, ok := w.TryRecv()
				if !ok {
					break
				}
				if f, err := wire.ParseEthernetFrame(b); err == nil {
					if *verbose {
						log.Printf("eth%d 收到帧: %s", i, f)
					}
					ifaces[i].RecvFrame(f)
				}
			}
			ifaces[i].Tick(5)
		}
		r.Route()
	}
}

// framePort 把网络接口的出口绑到 UDP 隧道上。
type framePort struct {
	w *tunnel.UDPWire
}

func (p *framePort) Transmit(_ *netif.Interface, f wire.EthernetFrame) {
	_ = p.w.Send(f.Serialize())
}
