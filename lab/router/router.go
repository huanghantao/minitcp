// Package router 是 Week 6 的战场：Router（路由器）。
//
// 路由器有多个网络接口，每个接口连着不同的网段。它的工作：
// 从某个接口收到 IP 数据报后，查路由表决定"从哪个接口、发给哪个下一跳"，
// 并把 TTL 减 1（减完是 0 就丢弃）。查表遵循最长前缀匹配：
// 匹配到的前缀越长，路由越精确。
//
// 测试：go test ./lab/router/
package router

import (
	"minitcp/lab/netif"
	"minitcp/wire"
)

// Router 是一台最长前缀匹配路由器。
//
// 状态提示：接口列表；路由表（每条：前缀、前缀长度、可选的下一跳、接口号）。
// 想想：怎么组织路由表才能让"最长前缀匹配"又好写又快？
type Router struct {
	// TODO: 添加你需要的字段
}

// New 创建一台没有接口、没有路由表的路由器。
func New() *Router {
	return &Router{}
}

// AddInterface 给路由器装一个网络接口，返回接口编号。
func (r *Router) AddInterface(iface *netif.Interface) int {
	panic("TODO: 实现 AddInterface")
}

// Interface 按编号取接口。
func (r *Router) Interface(n int) *netif.Interface {
	panic("TODO: 实现 Interface")
}

// AddRoute 添加一条路由：目的地址落在 prefix/prefixLen 网段内的数据报，
// 从 ifNum 接口转发给 nextHop（nextHop 为 nil 表示直连，直接发给目的地址）。
//
// 提示：注意 prefixLen 可以是 0（默认路由 0.0.0.0/0，匹配一切），
// 这时对 mask 的移位操作要特判（对 uint32 左移 32 位是未定义行为）。
func (r *Router) AddRoute(prefix uint32, prefixLen uint8, nextHop *wire.IPv4Address, ifNum int) {
	panic("TODO: 实现 AddRoute")
}

// Route 把所有接口上排队的数据报各处理一次：查表、TTL 减 1、转发。
// 没有匹配路由或 TTL 耗尽的数据报直接丢弃。
func (r *Router) Route() {
	panic("TODO: 实现 Route")
}
