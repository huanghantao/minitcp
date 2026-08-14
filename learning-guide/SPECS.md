# minitcp 每周内容规格（SPECS）

每个写作 agent 只写自己那一周。章名格式：`NN-DayM-标题.md`（NN 两位序号）。
每周第一篇文章固定是 `README.md`（本周导读：本周地图、你将实现什么、和上周的衔接）。

---

## Week 1：两台电脑怎么通信 + 字节流 ByteStream

对应 CS144 checkpoint 0。读者第一次接触网络，概念密度低、直觉密度高。

- `README.md` 本周导读
- `01-Day1-两台电脑怎么通信-分层模型.md`
  - 从"你想给隔壁房间的电脑发一句你好"讲起：信件打包类比 → 四层模型
  - 用现成图 `w1d1_layers.png`（已生成），讲清"每层只跟对方同层逻辑对话"
  - 预告本课程要造的每一层分别在哪周实现
- `02-Day2-网络三大难题-丢包乱序延迟.md`
  - 用"不靠谱的快递员"讲丢包/乱序/重复/延迟；TCP 要解决它们
  - 引出"字节流"抽象：应用看到的就是一条有序的管子
  - 图建议：gen_w1d2_unreliable.png（快递员把包裹乱序/弄丢的示意，用 box+箭头）
- `03-Day3-代码实战-ByteStream.md`
  - lab/stream：逐方法讲清 Push/Pop/Peek/Read/Close/IsFinished/容量语义
  - 手算例子：capacity=3 时 push "abcde" 只进 3 个；pop 后腾出位置
  - 测试：`go test ./lab/stream/`；常见坑（比如 IsFinished 要同时满足关闭+读空）
- `04-Day4-动手实验-第一次抓包.md`
  - exp01 完整走一遍（命令+真实输出节选）：ARP 表从空到学会
  - 用 Go 的 net 包写一个 30 行的"访问网页"小程序（类比 CS144 的 webget），
    体验"内核已经帮你把 TCP 做完了，本课程就是要掀开它"
  - 小结+预告 Week 2

## Week 2：会乱序的信使——Reassembler

对应 checkpoint 1。

- `README.md` 本周导读
- `01-Day1-碎片与空洞-重组器要做什么.md`
  - 段乱序到达的世界；"下一个期望字节"与"空洞"的直觉
  - 图建议：gen_w2d1_holes.png（已收到区间 + 空洞 + 期望指针）
- `02-Day2-容量窗口-存不下就扔掉.md`
  - 接收窗口 [pushed, pushed+available) 的语义；超出容量的字节为什么扔（对方会重传）
  - isLast 与"流的结束位置"；空碎片只带结束标记
  - 手算例子：照着 lab 测试 TestCapBeyondCapacityDifferentData 算一遍
  - 图建议：gen_w2d2_window.png（窗口裁剪示意）
- `03-Day3-代码实战-Reassembler.md`
  - lab/reassembler：Insert/BytesPending/Output
  - 区间合并的思路引导（不给完整答案）；重叠部分"先到先得"
  - 测试：`go test ./lab/reassembler/`；压力测试 TestWinShuffledOverlapping 在考什么
- `04-Day4-防御性编程-重复重叠乱序一起来.md`
  - 把 dup/holes/overlapping 三组测试当"情景剧"逐幕讲
  - 常见坑：pending 重复计数、忘记裁剪到窗口、isLast 提前关闭
  - 小结+预告 Week 3

## Week 3：序号的魔法——Wrap32 与 TCPReceiver

对应 checkpoint 2。

- `README.md` 本周导读
- `01-Day1-序号是什么-为什么SYN也占一个号.md`
  - 绝对序号 vs 线上序号；ISN 为什么随机（防旧连接的迷途段）
  - SYN/FIN 各占一个序号的精妙（它们也能被确认！）
  - 手算：isn=1000，收到 seqno=1004 带 3 字节，流内下标是多少
  - 图建议：gen_w3d1_seqno_space.png（序号轴上 SYN/数据/FIN 的位置）
- `02-Day2-回绕-序号其实是个圆.md`
  - 32 位回绕；wrap/unwrap；checkpoint 为什么需要（2^32 的歧义）
  - 手算：unwrap 的三个候选怎么挑最近的
  - 图建议：gen_w3d2_wrap_circle.png（序号圆环）
  - 代码：lab/tcp/wrap32.go（最小的战场，先拿下）
- `03-Day3-代码实战-TCPReceiver.md`
  - lab/tcp/receiver.go：Receive/Send；RST 处理；SYN 前的段忽略
  - 测试：`go test ./lab/tcp/ -run TestRecv`
- `04-Day4-确认号与窗口-接收方的心跳.md`
  - ackno = pushed+1（+FIN）；window = 可用容量截到 16 位
  - 把 recv 系列测试过一遍当验收；累积确认的语义
  - 小结+预告 Week 4

## Week 4：可靠性的另一半——TCPSender

对应 checkpoint 3。全书最难的一周，放慢节奏。

- `README.md` 本周导读
- `01-Day1-滑动窗口-现在还能发多少.md`
  - ackAbs + window 公式；SYN/FIN 占窗口空间；MaxPayloadSize 切段
  - 手算：win=7，发 7 字节后 FIN 为什么发不出（FIN 也占空间！）
  - 图建议：gen_w4d1_sliding_window.png
- `02-Day2-超时重传-RTO与指数退避.md`
  - 定时器语义；只重传最早未确认段；新确认恢复 RTO
  - 先跑 `make exp02` 或读它的输出：真实内核的 retrans/cwnd
  - 图建议：gen_w4d2_retx_timeline.png（lifeline+msg_arrow 画重传）
- `03-Day3-代码实战-TCPSender.md`
  - lab/tcp/sender.go：Push/Receive/Tick/MakeEmptyMessage
  - 测试：`go test ./lab/tcp/ -run TestSend`；连续重传上限 MaxRetxAttempts
- `04-Day4-零窗口探测与那些边角.md`
  - 窗口为 0 按 1 试探；探测不退避；不可能/陈旧/重复确认的处理
  - 把 send_ack/send_extra 对应测试当情景剧
  - 小结+预告 Week 5

## Week 5：链路层——以太网与 ARP

对应 checkpoint 4/5（NetworkInterface）。

- `README.md` 本周导读
- `01-Day1-同一根线上的对话-MAC与帧.md`
  - 为什么有了 IP 还要 MAC；帧格式；广播地址
  - 回看 exp01 的抓包（who-has/is-at）
  - 图建议：gen_w5d1_ethernet_frame.png（用 header_row 画帧格式）
- `02-Day2-ARP-问出来的地址簿.md`
  - 请求/应答流程；从请求里也能学习；30 秒过期、5 秒重问
  - 图建议：gen_w5d2_arp_sequence.png（lifeline 时序图）
- `03-Day3-代码实战-NetworkInterface.md`
  - lab/netif：SendDatagram/RecvFrame/Tick/DrainReceived
  - 等待队列 + ARP 缓存两个数据结构怎么设计
  - 测试：`go test ./lab/netif/`
- `04-Day4-再看抓包-你写的ARP和真ARP对上了吗.md`
  - 对比 exp01 真实抓包与你实现的行为；小结+预告 Week 6

## Week 6：网络层——IPv4 与路由器

对应 checkpoint 6（Router）。

- `README.md` 本周导读
- `01-Day1-数据报-TTL与首部校验和.md`
  - IPv4 首部逐字段讲（重点 TTL、协议号、校验和）；为什么 TTL 必须存在
  - 图建议：gen_w6d1_ipv4_header.png（header_row）
- `02-Day2-路由表与最长前缀匹配.md`
  - 前缀/掩码的手算；默认路由 0.0.0.0/0；为什么"最长"优先
  - 手算：10.1.2.3 在 /8 和 /16 两条都匹配时选谁
  - 图建议：gen_w6d2_lpm.png
- `03-Day3-代码实战-Router.md`
  - lab/router：AddInterface/AddRoute/Route；TTL-- 与丢包
  - 测试：`go test ./lab/router/`（里面有用 sim.Medium 搭的双网段拓扑）
- `04-Day4-一个数据报的奇幻漂流.md`
  - 把 TestRouteBetweenTwoSegments 逐跳讲成故事：ARP→转发→TTL-1→ARP→送达
  - 小结+预告 Week 7

## Week 7：端到端①——段格式、校验和与丢包链路

对应 checkpoint 6/7 的前半。本周没有新的 lab 组件，重点是 wire/tcpseg.go + sim。

- `README.md` 本周导读
- `01-Day1-真实的TCP首部-20个字节的艺术.md`
  - wire/tcpseg.go 逐字段；ACK/RST/SYN/FIN 标志位；端口的作用
  - 图建议：gen_w7d1_tcp_header.png（header_row 画 20 字节首部）
- `02-Day2-校验和-伪首部的设计.md`
  - InternetChecksum 算法手算（16 位反码求和）；伪首部为什么存在
  - 动手：改一个字节，ParseTCPSegment 就报错（写个 .scratch 验证）
- `03-Day3-把两半粘成连接-Peer胶水.md`
  - sim.Peer 怎么把 Sender+Receiver+两条流粘起来；SYN-ACK 自然产生
  - 带读者读 reference/e2e 的 TestTCPHandshakeFlags
- `04-Day4-丢包链路上的48KB-e2e测试解读.md`
  - TestTCPOverLossyLink 逐行讲；Step 循环在模拟什么
  - 联动 exp02：我们的重传 vs 内核的重传
  - 小结+预告 Week 8

## Week 8：端到端②——穿越自己的路由器（毕业周）

对应 checkpoint 7 后半 + Docker 实战。

- `README.md` 本周导读
- `01-Day1-完整协议栈合体-Host与Medium.md`
  - sim.Host 的 PumpNet 在做什么；overlay 地址 vs 隧道地址两层世界
  - TestTCPOverRouter 逐段讲
- `02-Day2-把协议栈塞进容器-UDP隧道.md`
  - tunnel/udpwire.go 原理：以太网帧装进 UDP；cmd/ 两个二进制怎么组装
  - 为什么这样 ARP/路由/TCP 全是我们的代码
- `03-Day3-动手实验-完美链路回声.md`
  - `make exp03` 完整走一遍；读 hostA 的 -v 日志认 SYN/SYN-ACK/ACK/FIN
  - 可选：在 router 容器里 tcpdump 抓 UDP 看我们的段
- `04-Day4-动手实验-恶劣链路+结课.md`
  - `make exp03-lossy`：10% 丢包 + 100ms 延迟下的重传实况
  - 全书总结：我们造了什么；还差什么（拥塞控制、真实 socket API……）
  - 下一步指引（RFC 9293、用 Wireshark 看真流量、把 lab 换成你的实现跑 exp03）
