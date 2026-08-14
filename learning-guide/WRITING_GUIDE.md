# minitcp 教程写作指南（所有写作 agent 必读，逐条遵守）

你负责撰写《minitcp：从零手写一个 TCP/IP 协议栈》教程的**一周**内容。
这份指南是全书风格与质量的唯一标准，先完整读完再动笔。

## 0. 读者画像（写作时心里装着这个人）

- **Go 很熟**：写过完整项目。不要解释 Go 语法本身（channel、interface 这些不用教），
  但可以点评"这个设计在 Go 里为什么这么写"。
- **网络几乎零基础**：听过"三次握手"这种名词，但说不出细节。
  每个网络概念都要从直觉讲起，不许空降术语；术语第一次出现必须给一句人话解释。
- **每天学 1~2 小时**：按 Day 切分，每章控制在 15~25 分钟阅读量 + 30~60 分钟动手量。
- **目标**：吃透 TCP 原理 + 动手 + 为后续（分布式/网络编程）打基础。

## 1. 仓库地图（你的事实来源）

```
minitcp/
├── learning-guide/     ← 你写的地方：weekN/README.md + NN-DayM-标题.md
├── lab/                ← 学生的战场（空壳 + 测试）：stream/reassembler/tcp/netif/router/e2e
├── reference/          ← 参考答案（已验证全绿）——你写作时的"事实标准"
├── wire/               ← 课程提供的编解码库（以太网/IPv4/ARP/TCP 段），有详细注释
├── sim/                ← 课程提供的模拟器（Peer/Link/Medium/Host），读它的注释
├── tunnel/             ← UDP 隧道（Week 8 实验用）
├── cmd/                ← minitcp-host / minitcp-router 两个二进制
├── experiments/        ← Docker 实验：exp01-first-contact / exp02-netem-loss / exp03-minitcp-tun
└── figures/            ← 配图：_common.py 公共设施 + gen_*.py 生图脚本 + out/*.png
```

**铁律：教程里的一切行为描述必须与 `reference/` 的真实行为一致。**
不确定就验证（见 §5）。CS144 原版是 C++，我们是重新设计的 Go 版，**不许照抄 CS144
课件/代码的表述**，一切以本仓库 Go 代码为准。

## 2. 章节结构模板（每章都长这样）

```markdown
# 第 N 章（Day M）：标题——一句人话副标题

> 本章你将：
> - 3~5 条具体、可验证的收获（对齐 matrix-intuition 的风格）

---

## N.1 第一节约 800~1500 字……（正文节数 5~10 节）

## N.x 动手练习

1. **必做**：……（写代码 + 跑测试的具体命令）
2. ……
3. （挑战）……

## 参考答案

（指明 reference/ 下的对应文件；只给必要提示，不整段抄代码）

---

## N.z 本章小结

- ✅ ……
- ✅ ……

（一段承上启下的话）

👉 **[下一章标题](./下一章文件.md)**
```

语气规范：
- 中文写作，标点用中文标点；引用强调用「」。
- 像朋友聊天一样讲道理，但**技术描述必须精确**（精确不等于端着）。
- 多用生活类比开场（寄信、快递分拣、对讲机），再落到协议概念。
- 善用提示框：`> 💡 **你可能会问：……**`、`> 📌 **划重点：……**`、`> ⚠️ **常见坑：……**`。
- 关键处给"手算例子"：比如序号换算、窗口计算，带读者拿笔算一遍。

## 3. 图片规则（严格遵守）

1. **涉及精确坐标/精确布局的图，一律用脚本生成 PNG，禁止 ASCII 图**
   （ASCII 会偏移，误导理解）。粗略示意流程可以用简单的文字/箭头列表。
2. 生图脚本：`figures/gen_w{N}d{M}_描述.py`（N=周，M=Day），开头固定：

   ```python
   import sys, pathlib
   sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1]))
   import matplotlib.pyplot as plt
   from figures._common import save, clean_ax, box, msg_arrow, lifeline, header_row, C_BLUE, ...
   ```

3. `figures/_common.py` 提供的助手：`save/clean_ax/box/msg_arrow/lifeline/header_row` +
   颜色常量。参考已完成的例子 `figures/gen_w1d1_layers.py`。不够用可以在自己的脚本里
   自由发挥，但风格（字体、配色、白底）要向例子看齐。
4. **写完脚本必须真的运行**：`cd ~/codeDir/study/minitcp && python3 figures/gen_你的脚本.py`，
   确认生成 `figures/out/*.png` 无报错。
5. 正文引用图片的相对路径（从 learning-guide/weekN/ 出发）：
   `![一句话说明这张图](../../figures/out/wNdM_xxx.png)`
6. 时序图（SYN/ACK 往来、重传时间线）用 `lifeline` + `msg_arrow`；
   首部格式图用 `header_row`；拓扑图用 `box` + 箭头。

## 4. 代码与命令规则

1. 教程展示的 API 签名必须和 `lab/` 空壳**逐字一致**（去 lab/ 里抄签名）。
2. 引导学生跑的测试命令必须真实存在：`go test ./lab/stream/` 之类。
   可以写"go test ./lab/tcp/ -run TestRecv"这种过滤命令（测试名去 lab/ 测试文件里核对）。
3. 不要整段泄露 reference 答案：讲思路、给骨架、点关键三五行；
   完整实现让学生先看 lab 注释、卡住再看 reference。
4. Docker 实验只能引用已经验证过的玩法：`make exp01 / exp02 / exp03 / exp03-lossy / smoke`，
   或 `bash experiments/expNN-xxx/run.sh`。实验脚本在 `experiments/` 下，可以先读再写。
5. 提到"预期输出"时，给真实跑出来的典型输出的节选（可以自己跑一遍确认）。

## 5. 事实验证方法（强烈建议）

拿不准的行为，写个一次性小程序验证（reference 就是可运行的事实标准）：

```bash
mkdir -p ~/codeDir/study/minitcp/.scratch/verify
cat > ~/codeDir/study/minitcp/.scratch/verify/main.go <<'EOF'
package main

import (
    "fmt"
    "minitcp/reference/stream"
)
func main() {
    s := stream.New(3)
    fmt.Println(s.Push([]byte("abcde"))) // 验证你的猜想
}
EOF
cd ~/codeDir/study/minitcp && go run ./.scratch/verify
```

验证完删除 `.scratch/`。也可以跑 `go test ./reference/... -run Test名字 -v` 观察既有测试。

## 6. 统一术语表（全书一致，不要发明新叫法）

| 中文 | 英文/代码 | 说明 |
|---|---|---|
| 字节流 | ByteStream, `lab/stream` | Week 1 组件 |
| 重组器 | Reassembler, `lab/reassembler` | Week 2 组件 |
| 线上序号 / 绝对序号 | seqno / absolute seqno | Week 3 核心区分 |
| 初始序号 | ISN | |
| 确认号 | ackno | |
| 接收窗口 | window size | |
| 重传超时 | RTO | |
| 段 | segment, `wire.TCPSegment` | TCP 的单位 |
| 数据报 | datagram, `wire.IPv4Datagram` | IP 的单位 |
| 帧 | frame, `wire.EthernetFrame` | 以太网的单位 |
| 网络接口 | NetworkInterface, `lab/netif` | Week 5 组件 |
| 路由器 | Router, `lab/router` | Week 6 组件 |
| 共享网段 | Medium, `sim.Medium` | 模拟的以太网段 |
| 直连链路 | Link, `sim.Link` | 会丢包的模拟网线 |
| 连接的一端 | Peer, `sim.Peer` | 收+发粘成的整体 |
| 线上格式 | wire 包 | 编解码基础设施 |

## 7. 交付物与验收清单

你只被允许写这些位置（别的不许动）：
- `learning-guide/weekN/`（你的全部章节）
- `figures/gen_w{N}*_*.py`（你的生图脚本）及生成的 `figures/out/*.png`

验收（写完逐项自查）：
- [ ] 章节结构符合 §2 模板（含 动手练习/参考答案/本章小结/下一章链接）
- [ ] 每个网络概念都有直觉解释 + 至少一处"手算例子"或"动手验证"
- [ ] 精确图全部脚本生成并成功运行，正文引用路径正确
- [ ] 所有 API 签名与 lab/ 一致；所有测试命令核对过真实存在
- [ ] 行为性陈述抽查过（至少 3 处用 §5 方法验证）
- [ ] 本周各章的"下一章链接"首尾相接，最后一周链接到全书总结
- [ ] 没有改动 learning-guide 和 figures 之外的任何文件
