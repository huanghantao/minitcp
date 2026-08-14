# Week 8：端到端②——穿越自己的路由器（毕业周）

> 本周你将：
> - 用 `sim.Host` + `sim.Medium` 搭出「两台主机隔一台路由器」的完整世界，跑绿 `TestTCPOverRouter`；
> - 读懂 UDP 隧道：把我们的以太网帧装进 UDP 包，让协议栈跑进真实 Docker 网络；
> - 亲手跑通 `make exp03`：hostA 的数据穿过**我们自己写的路由器**到达 hostB 再回来；
> - 在 10% 丢包 + 100ms 延迟的恶劣链路上，亲眼看你的超时重传救回整条连接；
> - 拿到毕业清单：我们造了什么、还差什么、下一步去哪。

---

## 上周我们做到了哪

Week 7 结束时，你的两台主机已经能用一根「会丢包的网线」直连传 48KB：段格式、校验和、超时重传全部上场。但那只是**一根线**的世界——真实互联网里，几乎没有两台机器是直连的，中间永远隔着路由器。

而路由器我们早就写好了（Week 6）。本周的问题是：**TCP 的两端能不能隔着我们自己写的路由器，照样可靠地传数据？**

答案是本周要亲手验证的两件事：

1. **模拟世界里**：`TestTCPOverRouter`——32KB 随机数据、两个会丢帧会损坏的网段、一台你写的路由器；
2. **真实世界里**：exp03 实验——把协议栈塞进 Docker 容器，用 UDP 隧道当「网线」，在真实网络上跑我们自己的 ARP、路由、TCP。

## 本周没有新 lab 组件（最后一次）

和 Week 7 一样，本周不写新的协议组件。你的任务是**组装、跑通、看懂、总结**：

- `sim/host.go`（30 行的「主机」胶水）和 `sim/medium.go`（共享网段）是仅有的两个新面孔；
- `tunnel/udpwire.go` 和 `cmd/` 下两个二进制是课程写好的「发射架」，你的协议栈是要发射的火箭；
- 毕业周的压轴戏是 exp03 实验和全书总结。

## 本周地图

| 章节 | 内容 | 动手量 |
|---|---|---|
| Day 1 | `sim.Host` 的 PumpNet 逐行讲；`sim.Medium` 共享网段；`TestTCPOverRouter` 逐段讲 | 跑绿 `go test ./lab/e2e/ -run TestTCPOverRouter -v` |
| Day 2 | UDP 隧道原理；`cmd/minitcp-host` 与 `cmd/minitcp-router` 怎么组装协议栈 | `make smoke` 本地冒烟（不用 Docker） |
| Day 3 | exp03 完美链路；两层地址（overlay vs 隧道）讲透；读 hostA 的 SYN/SYN-ACK/ACK/FIN 日志 | `make exp03`，可选 tcpdump 抓 UDP |
| Day 4 | `make exp03-lossy`：10% 丢包 + 100ms 延迟下的重传实况 | 对比两种模式的日志，数重传 |
| Day 5 | 毕业总结：我们造了什么 / 还差什么；下一步去哪 | 三项毕业练习 |

## 战场预览

本周你**只读不写**的文件：

- `sim/host.go`、`sim/medium.go`（注释非常详细）；
- `tunnel/udpwire.go`（60 行，本周最值回票价的阅读）；
- `cmd/minitcp-host/main.go`、`cmd/minitcp-router/main.go`（看真实程序怎么组装你的组件）；
- `experiments/exp03-minitcp-tun/`（run.sh、docker-compose.yml、Dockerfile、smoke_local.sh）。

验收命令（本周逐天解锁）：

```bash
go test ./lab/e2e/ -run TestTCPOverRouter -v   # Day 1：模拟世界通关
make smoke                                      # Day 2：本地冒烟（不用 Docker）
make exp03                                      # Day 3：完美链路（需要 Docker）
make exp03-lossy                                # Day 4：恶劣链路（需要 Docker）
```

> 📌 **划重点：** `TestTCPOverRouter` 用的同样是你自己的 `lab/` 组件。它绿的那一刻，你七周写的每一行代码——从 ByteStream 到 Router——第一次在同一个场景里全员上岗。

👉 **[第 29 章（Day 1）：完整协议栈合体——Host 与 Medium](./01-Day1-完整协议栈合体-Host与Medium.md)**
