---
title: "俯视还是等距？用 AWS 故障范围做一次对照"
sidebarTitle: "为什么使用等距视图？"
description: "用相同 AWS 组件、可用区分组和连线对照俯视与等距图，检查节点归属、区内依赖和共享入口，选择适合评审问题的视图。"
---

一张架构图应该让读者回答一个具体问题。本例的问题是：**如果可用区 A 不可用，哪些应用组件处于同一个故障范围？** [English](../../concepts/why-isometric.md)。

像[可用区边界覆盖哪些故障](https://www.reddit.com/r/aws/comments/1976hyr/)这样的实际疑问，很适合用来决定图中要展示什么。下面是为此设计的教学模型。

下面两张图使用相同的 Application Load Balancer、Checkout 与 Pricing 组件，以及四条关系。颜色、分组、标签和编写位置完全相同，只改 `canvas.projection`。渲染器分别计算形状、布线和标签位置。

## 先看俯视图

![AWS 俯视图：共享负载均衡器分别连接两个可用区的 Checkout，Checkout 调用本区 Pricing](../../assets/cases/aws-failure-domains-top.svg)

[可编辑 JSON](../../assets/cases/aws-failure-domains-top.json) · [完整 SVG](../../assets/cases/aws-failure-domains-top.svg) · [PNG](../../assets/cases/aws-failure-domains-top.png)

分组框明确表达可用区归属。沿一条请求路径从负载均衡器读到 Checkout A，再到 Pricing A；然后检查 B 区对应的路径。

## 再给分组一个立体底座

![同一 AWS 模型的等距图：两个独立可用区底座分别承载各自的 Checkout 与 Pricing](../../assets/cases/aws-failure-domains.svg)

[可编辑 JSON](../../assets/cases/aws-failure-domains.json) · [完整 SVG](../../assets/cases/aws-failure-domains.svg) · [PNG](../../assets/cases/aws-failure-domains.png)

每个可用区变成一块底座。白色服务面、灰色连线保留 AWS 服务图标的辨识度，浅色底座负责表达归属。立体感在这里承担分组含义。

这是应用部署位置视图。负载均衡器方块代表共享的区域级服务，没有展开其各可用区节点、子网、安全规则与数据存储。AWS 文档说明了[一个子网属于一个可用区](https://docs.aws.amazon.com/vpc/latest/userguide/configure-subnets.html)。生产网络评审需要进一步画出这些部署关系。

## 用三个问题验收

| 问读者 | 本模型中的答案 | 检查什么 |
| --- | --- | --- |
| A 区包含哪些组件？ | Checkout A、Pricing A | 两个组件明确属于同一个带名称的底座或分组框 |
| Checkout B 是否依赖 Pricing A？ | 图中没有这条关系，展示的是依赖 Pricing B | 区内依赖容易跟踪，不误读成跨区调用 |
| 放了两个可用区就证明故障切换可用吗？ | 这里只展示位置和预期请求路径 | 健康检查、剩余容量和有状态依赖仍需评审 |

按文章或幻灯片中的实际尺寸检查。手机宽度下，打开完整 SVG 阅读服务标签；正文保留要解决的问题，帮助读者知道看哪里。密集布线评审可以选更容易追踪的俯视图；当底座让归属和部署位置更明确时，可以选等距图。

这里 Checkout B 只调用同区的 Pricing B。如果两个区共用一个写入端点，路径会怎样变化？在[双区数据库示例](/zh/guides/agent-isometric-cloud-architecture)里沿 API B 找到主库，再用[同一份工程](/assets/plates/aws-dual-az.isotopo.json)切换视图。

## 在自己的模型上对照

[连接 Agent](/zh/quickstart) 后，可以这样要求：

```text
在 iso-topology 中打开 aws-failure-domains.json。
分别导出等距和俯视版本。
保持 ID、标签、分组、颜色和边不变，只切换投影。
检查两张图：能否认出两个可用区，追踪各自的 Checkout → Pricing，
并看出共享负载均衡器？保存两份可编辑源文件与完整 SVG。
```

在 [Studio](../guides/studio.md) 中使用 **Iso / Plan** 切换。原生投影对标签位置、图标和箭头的处理可能不同。若两张图都拥挤，先把问题拆成更聚焦的视图。

图中的 ALB 与 ECS 图标来自 AWS Architecture Icons 原始素材，周围的等距场景由 iso-topology 绘制。访问边界可以看 [Azure 私网方案](../guides/design-architecture-before-terraform.md)；迁移阶段可以看[当前到目标的三阶段案例](../guides/current-and-target-architecture.md)。

[如果一个可用区离线，EKS 还能剩几个副本？](/zh/examples/eks-failure-domains)
