# Summary

[课程介绍](./learning-guide/README.md)

# Week 1：两台电脑怎么通信 + 字节流

- [本周导读](./learning-guide/week1/README.md)
- [Day 1：两台电脑怎么通信——一封信的四次打包](./learning-guide/week1/01-Day1-两台电脑怎么通信-分层模型.md)
- [Day 2：网络三大难题——那个不靠谱的快递员](./learning-guide/week1/02-Day2-网络三大难题-丢包乱序延迟.md)
- [Day 3：代码实战——ByteStream，你的第一个组件](./learning-guide/week1/03-Day3-代码实战-ByteStream.md)
- [Day 4：动手实验——第一次抓包 + 30 行的 webget](./learning-guide/week1/04-Day4-动手实验-第一次抓包.md)

# Week 2：会乱序的信使：Reassembler

- [本周导读](./learning-guide/week2/README.md)
- [Day 1：碎片与空洞——重组器要做什么](./learning-guide/week2/01-Day1-碎片与空洞-重组器要做什么.md)
- [Day 2：容量窗口——存不下就扔掉](./learning-guide/week2/02-Day2-容量窗口-存不下就扔掉.md)
- [Day 3：代码实战——Reassembler](./learning-guide/week2/03-Day3-代码实战-Reassembler.md)
- [Day 4：防御性编程——重复重叠乱序一起来](./learning-guide/week2/04-Day4-防御性编程-重复重叠乱序一起来.md)

# Week 3：序号的魔法：Wrap32 与 TCPReceiver

- [本周导读](./learning-guide/week3/README.md)
- [Day 1：序号是什么——为什么 SYN 也占一个号](./learning-guide/week3/01-Day1-序号是什么-为什么SYN也占一个号.md)
- [Day 2：回绕——序号其实是个圆](./learning-guide/week3/02-Day2-回绕-序号其实是个圆.md)
- [Day 3：代码实战——TCPReceiver](./learning-guide/week3/03-Day3-代码实战-TCPReceiver.md)
- [Day 4：确认号与窗口——接收方的心跳](./learning-guide/week3/04-Day4-确认号与窗口-接收方的心跳.md)

# Week 4：可靠性的另一半：TCPSender

- [本周导读](./learning-guide/week4/README.md)
- [Day 1：滑动窗口——现在还能发多少](./learning-guide/week4/01-Day1-滑动窗口-现在还能发多少.md)
- [Day 2：超时重传——RTO 与指数退避](./learning-guide/week4/02-Day2-超时重传-RTO与指数退避.md)
- [Day 3：代码实战——TCPSender](./learning-guide/week4/03-Day3-代码实战-TCPSender.md)
- [Day 4：零窗口探测与那些边角](./learning-guide/week4/04-Day4-零窗口探测与那些边角.md)

# Week 5：链路层：以太网与 ARP

- [本周导读](./learning-guide/week5/README.md)
- [Day 1：同一根线上的对话——MAC 与帧](./learning-guide/week5/01-Day1-同一根线上的对话-MAC与帧.md)
- [Day 2：ARP——问出来的地址簿](./learning-guide/week5/02-Day2-ARP-问出来的地址簿.md)
- [Day 3：代码实战——NetworkInterface](./learning-guide/week5/03-Day3-代码实战-NetworkInterface.md)
- [Day 4：再看抓包——你写的 ARP 和真 ARP 对上了吗](./learning-guide/week5/04-Day4-再看抓包-你写的ARP和真ARP对上了吗.md)

# Week 6：网络层：IPv4 与路由器

- [本周导读](./learning-guide/week6/README.md)
- [Day 1：数据报——TTL 与首部校验和](./learning-guide/week6/01-Day1-数据报-TTL与首部校验和.md)
- [Day 2：路由表与最长前缀匹配](./learning-guide/week6/02-Day2-路由表与最长前缀匹配.md)
- [Day 3：代码实战——Router](./learning-guide/week6/03-Day3-代码实战-Router.md)
- [Day 4：一个数据报的奇幻漂流](./learning-guide/week6/04-Day4-一个数据报的奇幻漂流.md)

# Week 7：端到端①：段格式、校验和与丢包链路

- [本周导读](./learning-guide/week7/README.md)
- [Day 1：真实的 TCP 首部——20 个字节的艺术](./learning-guide/week7/01-Day1-真实的TCP首部-20个字节的艺术.md)
- [Day 2：校验和——伪首部的设计](./learning-guide/week7/02-Day2-校验和-伪首部的设计.md)
- [Day 3：把两半粘成连接——Peer 胶水](./learning-guide/week7/03-Day3-把两半粘成连接-Peer胶水.md)
- [Day 4：丢包链路上的 48KB——e2e 测试解读](./learning-guide/week7/04-Day4-丢包链路上的48KB-e2e测试解读.md)

# Week 8：端到端②：穿越自己的路由器

- [本周导读](./learning-guide/week8/README.md)
- [Day 1：完整协议栈合体——Host 与 Medium](./learning-guide/week8/01-Day1-完整协议栈合体-Host与Medium.md)
- [Day 2：把协议栈塞进容器——UDP 隧道](./learning-guide/week8/02-Day2-把协议栈塞进容器-UDP隧道.md)
- [Day 3：动手实验——完美链路回声](./learning-guide/week8/03-Day3-动手实验-完美链路回声.md)
- [Day 4：动手实验——恶劣链路](./learning-guide/week8/04-Day4-动手实验-恶劣链路.md)
- [Day 5：毕业总结——下一步去哪](./learning-guide/week8/05-Day5-毕业总结-下一步去哪.md)
