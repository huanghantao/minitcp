# 🧪 minitcp 网络实验

教程里的"实操环节"都住在这里。每个实验自带 `run.sh` 一键脚本和
`docker-compose.yml`，跑完自动清理。

| 实验 | 一句话 | 对应周 |
|---|---|---|
| `exp01-first-contact` | 两台容器第一次说话：tcpdump 亲眼看 ARP 请求/应答 → ICMP 往返 | Week 1、5 |
| `exp02-netem-loss` | `tc netem` 注入 100ms 延迟 + 5% 丢包：`ss -ti` 看真实 TCP 的重传与拥塞窗口 | Week 4、7 |
| `exp03-minitcp-tun` | **跑你自己的协议栈**：hostA →（我们写的路由器）→ hostB，回声校验 | Week 8 |

## 它们分别验证什么

- **exp01** 验证链路层的直觉：ping 之前必须先解决"MAC 地址是谁"——这就是 Week 5 你要写的 ARP。
- **exp02** 验证传输层的直觉：丢包→重传、拥塞窗口收缩——这就是 Week 4 你要写的超时重传。
- **exp03** 把整门课串起来：容器里跑的不是内核 TCP/IP，而是 `reference/` 里的
  ByteStream → Reassembler → TCPSender/Receiver → NetworkInterface(ARP) → Router。
  UDP 隧道只负责搬运以太网帧，协议本身全是我们的代码。

## 常用命令

```bash
make exp01          # 等价于 bash experiments/exp01-first-contact/run.sh
make exp02
make exp03          # 完美链路
make exp03-lossy    # 10% 丢包 + 100ms 延迟
make smoke          # 不进 Docker：本机 UDP 隧道快速冒烟（host—router—host）
```

## 镜像说明

基础镜像默认走 `public.ecr.aws`（Docker Hub 镜像站）。能直连 Docker Hub 的话：

```bash
cd experiments/exp03-minitcp-tun
docker compose build --build-arg GO_IMAGE=golang:1.24-bookworm \
                      --build-arg BASE_IMAGE=debian:bookworm-slim
```
