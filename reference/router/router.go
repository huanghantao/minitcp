// Package router 实现课程的第六个组件：Router（路由器）。
//
// 路由器有多个网络接口，每个接口连着不同的网段。它的工作：
// 从某个接口收到 IP 数据报后，查路由表决定"从哪个接口、发给哪个下一跳"，
// 并把 TTL 减 1。查表遵循最长前缀匹配（longest-prefix match）：
// 匹配到的前缀越长，路由越精确。
package router

import (
	"sort"

	"minitcp/reference/netif"
	"minitcp/wire"
)

// route 是一条路由表项：
//
//	prefix/prefixLen  匹配目标网段（如 192.168.1.0/24）
//	nextHop           下一跳 IP；nil 表示目标网段直连在本接口上（目的地址即下一跳）
//	ifNum             从哪个接口转出去
type route struct {
	prefix    uint32 // 已按掩码截断的网络前缀
	mask      uint32
	prefixLen uint8
	nextHop   *wire.IPv4Address
	ifNum     int
}

// matches 报告目的地址 dst 是否命中本表项。
func (rt route) matches(dst uint32) bool {
	return rt.prefixLen > 0 && dst&rt.mask == rt.prefix ||
		rt.prefixLen == 0 // 0.0.0.0/0 匹配一切（默认路由）
}

// Router 是一台最长前缀匹配路由器。
type Router struct {
	ifaces []*netif.Interface
	routes []route // 始终按前缀长度从长到短排序，第一个命中即最优
}

// New 创建一台没有接口、没有路由表的路由器。
func New() *Router {
	return &Router{}
}

// AddInterface 给路由器装一个网络接口，返回接口编号。
func (r *Router) AddInterface(iface *netif.Interface) int {
	r.ifaces = append(r.ifaces, iface)
	return len(r.ifaces) - 1
}

// Interface 按编号取接口。
func (r *Router) Interface(n int) *netif.Interface {
	return r.ifaces[n]
}

// AddRoute 添加一条路由：目的地址落在 prefix/prefixLen 网段内的数据报，
// 从 ifNum 接口转发给 nextHop（nextHop 为 nil 表示直连，直接发给目的地址）。
func (r *Router) AddRoute(prefix uint32, prefixLen uint8, nextHop *wire.IPv4Address, ifNum int) {
	var mask uint32
	if prefixLen > 0 {
		mask = ^uint32(0) << (32 - prefixLen)
	}
	rt := route{
		prefix:    prefix & mask,
		mask:      mask,
		prefixLen: prefixLen,
		nextHop:   nextHop,
		ifNum:     ifNum,
	}
	r.routes = append(r.routes, rt)
	// 保持按前缀长度降序（插入排序，稳定）
	sort.SliceStable(r.routes, func(a, b int) bool {
		return r.routes[a].prefixLen > r.routes[b].prefixLen
	})
}

// Route 把所有接口上排队的数据报各处理一次：查表、TTL 减 1、转发。
// 没有匹配路由或 TTL 耗尽的数据报直接丢弃（真实路由器还会回 ICMP，本实验省略）。
func (r *Router) Route() {
	for _, iface := range r.ifaces {
		for _, dgram := range iface.DrainReceived() {
			r.forward(dgram)
		}
	}
}

// forward 转发一个数据报。
func (r *Router) forward(d wire.IPv4Datagram) {
	// TTL 减 1；减完是 0 就丢弃
	if d.Header.TTL <= 1 {
		return
	}
	d.Header.TTL--

	rt := r.lookup(uint32(d.Header.Dst))
	if rt == nil {
		return // 无路由，丢弃
	}
	nextHop := d.Header.Dst
	if rt.nextHop != nil {
		nextHop = *rt.nextHop
	}
	r.ifaces[rt.ifNum].SendDatagram(d, nextHop)
}

// lookup 最长前缀匹配：routes 已按前缀降序，第一个命中的就是最优解。
func (r *Router) lookup(dst uint32) *route {
	for i := range r.routes {
		if r.routes[i].matches(dst) {
			return &r.routes[i]
		}
	}
	return nil
}
