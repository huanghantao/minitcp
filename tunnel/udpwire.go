// Package tunnel 提供"用 UDP 包承载以太网帧"的虚拟链路。
//
// 我们写的协议栈生活在用户态，没法直接往真实网卡上发帧。
// 于是用一条 UDP 点到点隧道当"网线"：每个以太网帧序列化后
// 装进一个 UDP 包发给对端容器，对端解出来交给协议栈。
// 这样 ARP、路由、TCP 全都是我们自己的代码在跑，UDP 只是搬运工。
//
// 因为隧道跑在真实的 Docker 网络上，可以用 tc netem 给隧道
// 注入丢包和延迟——于是能亲眼看到我们的 TCP 如何对抗恶劣网络。
package tunnel

import (
	"net"
	"time"
)

// UDPWire 是一条点到点的 UDP"网线"，两端各绑一个地址。
type UDPWire struct {
	conn *net.UDPConn
	peer *net.UDPAddr
	buf  []byte
}

// NewUDPWire 在 listen 上监听（如 ":5000"），对端是 peer（如 "172.31.0.2:5000"）。
func NewUDPWire(listen, peer string) (*UDPWire, error) {
	la, err := net.ResolveUDPAddr("udp", listen)
	if err != nil {
		return nil, err
	}
	pa, err := net.ResolveUDPAddr("udp", peer)
	if err != nil {
		return nil, err
	}
	conn, err := net.ListenUDP("udp", la)
	if err != nil {
		return nil, err
	}
	return &UDPWire{conn: conn, peer: pa, buf: make([]byte, 1<<16)}, nil
}

// Send 把一段字节（通常是一个序列化后的以太网帧）发给对端。
func (w *UDPWire) Send(b []byte) error {
	_, err := w.conn.WriteToUDP(b, w.peer)
	return err
}

// TryRecv 尝试收一个包：等待至多 2 毫秒，有数据返回 (数据, true)，
// 超时返回 (nil, false)。这 2 毫秒同时充当主循环的节拍。
func (w *UDPWire) TryRecv() ([]byte, bool) {
	_ = w.conn.SetReadDeadline(time.Now().Add(2 * time.Millisecond))
	n, _, err := w.conn.ReadFromUDP(w.buf)
	if err != nil {
		return nil, false // 超时或其他错误都按"暂无数据"处理
	}
	out := make([]byte, n)
	copy(out, w.buf[:n])
	return out, true
}

// Close 关闭隧道。
func (w *UDPWire) Close() error {
	return w.conn.Close()
}
