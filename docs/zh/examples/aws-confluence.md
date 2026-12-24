---
title: "在 AWS 双可用区里画出 Confluence 的写入路径"
sidebarTitle: "AWS · Confluence 双可用区"
description: "从两个反向代理追到同一台负载均衡器。在等距图里区分私有子网、伸缩组和主备复制，再调整两条写入连线的落点。"
---

用户在 **Confluence B** 上保存页面，数据写到哪里？离它最近的是备库。沿着实线跨过可用区边界，才能找到接收写入的 **Primary**。

![两台 Confluence 都写入 Primary，蓝灰色虚线从 Primary 指向 Standby](/assets/field-notes/aws-confluence.png)

[可编辑工程](/assets/field-notes/aws-confluence.isotopo.json) · [放大 SVG](/assets/field-notes/aws-confluence.svg) · [YAML 源码](/assets/field-notes/aws-confluence.yaml)

两块蓝色底板分别表示同一 VPC 中位于不同可用区的私有子网。橙色虚线圈出了共用伸缩策略的两个应用节点。这里采用 [RDS 多可用区单备库部署](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZSingleStandby.html)，主库负责写入，蓝灰色虚线表示主备复制。若按距离把 B 连向 Standby，就画错了写入路径。

## 从公网找到应用入口

![读者经互联网网关访问两个公有子网，各自的反向代理都转发到同一个内部负载均衡器](/assets/field-notes/aws-ingress.png)

[可编辑工程](/assets/field-notes/aws-ingress.isotopo.json) · [放大 SVG](/assets/field-notes/aws-ingress.svg) · [YAML 源码](/assets/field-notes/aws-ingress.yaml)

任选一块绿色底板。Elastic IP 和反向代理之间的短箭头表示地址绑定。两张图的交接点是 **Internal ELB**，它们指向同一个内部负载均衡器。

评审时先打开公网图，让同事指出代理把请求转到哪里。再看私网图，核对负载均衡器能到达哪些节点。这两张图只跟踪请求，省略了共享存储和集群管理。

## 把主库的两个入线端点分开

下载第一张图的工程，用 [Studio](/zh/guides/studio) 打开。

```sh
isotopo studio aws-confluence.isotopo.json
```

1. 打开**云服务 → 分组与范围**，隐藏 **Auto Scaling**。橙色轮廓消失，两个应用节点仍留在各自的子网里。再恢复显示。
2. 双击从 Confluence B 到 Primary 的连线。终点仍选左侧，把百分比从 87 调到 70。源码中的终点会变成 `writer.port-left-70`。另一条线仍落在 `writer.port-left-25`。
3. 切换到**俯视图**，确认主库有两条实线入站，只有一条复制虚线指向备库。切回等距图检查标签。Studio 会保存对当前文件的修改。

也可以让 Agent 把 Confluence B 改名为 Wiki B，保留伸缩组，并列出改名前后所有涉及 Primary 的连接。[继续练习双可用区布线](/zh/guides/cloud-services)。

## 从 draw.io 的分组和端点入手

[draw.io 的 AWS 教程](https://www.drawio.com/docs/diagram-types/aws-diagrams/)用重叠的分组框表达归属，并讲解了固定和浮动连接点。这里把同类场景重新绘成两张等距图，用分组承载子网内的节点，用范围标记跨子网的伸缩策略。只写节点 ID 可让路由器选择端点，写成 `writer.port-left-70` 则指定边和位置。图中的箭头按本例选定的请求路径补画。

[English](/examples/aws-confluence) · [安装 iso-topology](/zh/getting-started/01-install) · [Gallery](/gallery)

[如果一个可用区离线，EKS 还能剩几个副本？](/zh/examples/eks-failure-domains)

[B 区的写请求去了哪里？](/zh/solutions/aws-multi-az)
