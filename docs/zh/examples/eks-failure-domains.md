---
title: "EKS 一个可用区失效，还剩多少个 Pod？"
sidebarTitle: "Amazon EKS · 故障域"
description: "用四张可编辑的等距图对照两种副本分布，跟踪 ALB 到 Pod IP 的路径，再用 kubectl 和 jq 统计自己集群中每个可用区的就绪副本。"
mode: "wide"
---

结账服务有 12 个就绪副本，运行在 Amazon EKS 的 6 个工作节点上。三个可用区各有两个节点。A 区突然失联，还剩多少个副本？

把视频停在第一帧，只数 **B 区和 C 区**四个底座上的橙色方块。

<video data-caption-en="https://nexusfox88.github.io/iso-topology/files/2d240b2846632662eac8fa1e16d692e4e9529afd793d2555b2c1b2cfee0025b9/en.vtt" data-caption-zh="https://nexusfox88.github.io/iso-topology/files/17f15318ac98127f39b49afa649ce010346345df688caeb73244ebb7c434f251/zh.vtt" controls playsInline preload="none" width="100%" crossOrigin="anonymous" poster="/assets/eks/01-concentrated.png" aria-label="EKS pod placement before and after a zone failure">
<source src="/assets/eks/placement.mp4" type="video/mp4" />
<track kind="captions" src="https://nexusfox88.github.io/iso-topology/files/2d240b2846632662eac8fa1e16d692e4e9529afd793d2555b2c1b2cfee0025b9/en.vtt" srcLang="en" label="English" />
<track kind="captions" src="https://nexusfox88.github.io/iso-topology/files/17f15318ac98127f39b49afa649ce010346345df688caeb73244ebb7c434f251/zh.vtt" srcLang="zh" label="中文" />
</video>

[查看 25 秒录屏](/assets/eks/placement.mp4) · [下载第一张图的项目](/assets/eks/01-concentrated.isotopo.json) · [English](/examples/eks-failure-domains)

## 从图里读出故障范围

蓝色虚线框圈出可用区，浅橙色底座代表工作节点，上面每叠一层就多一个 Pod。顶部的 ALB 和 Checkout Service 简化了请求路径。连到一摞副本的线表示服务可以访问该节点上的端点，实际转发方式还要看负载均衡器的目标类型。

### 1. 找出副本最集中的可用区

![A 区两个节点各有四层，其他四个节点各有一层。](/assets/eks/01-concentrated.png)

[可编辑项目](/assets/eks/01-concentrated.isotopo.json) · [等距 SVG](/assets/eks/01-concentrated.svg)

六个节点都跑着结账服务。只看 Deployment 的就绪数量，很难发现其中 8 个副本挤在 A 区。

### 2. 假设 A 区失联

![A 区的两摞副本变红，B 区和 C 区各剩两个。](/assets/eks/02-zone-a-down.png)

[可编辑项目](/assets/eks/02-zone-a-down.isotopo.json) · [等距 SVG](/assets/eks/02-zone-a-down.svg)

A 区失联，区外剩下 **4 个**副本。换成 B 区失联，还能剩 10 个。评估单区故障时，用总数减去副本最多的那个区，就能得到最坏情况下的剩余数量。这里是 `12 − max(8, 2, 2) = 4`。

这次推演假设其余副本和依赖都可达。健康检查和 Kubernetes 状态更新可能晚于实际故障。

### 3. 保持节点不动，调整副本分布

![六个节点各有两个副本，三个可用区各有四个。](/assets/eks/03-distributed.png)

[可编辑项目](/assets/eks/03-distributed.isotopo.json) · [等距 SVG](/assets/eks/03-distributed.svg)

回到故障前。从 A 区分出四个副本，B 区和 C 区各增加两个。动画里移动的方块用来对照两份布局。实际滚动更新时，Kubernetes 会创建替代 Pod。

### 4. 让同一个可用区再次失效

![A 区失效后，B 区和 C 区各保留四个副本。](/assets/eks/04-zone-a-down.png)

[可编辑项目](/assets/eks/04-zone-a-down.isotopo.json) · [等距 SVG](/assets/eks/04-zone-a-down.svg)

重新调度前，还剩 **8 个**副本。假设结账服务每秒收到 600 个请求，流量均分。剩 4 个副本时，每个要接 150 个请求。剩 8 个时，每个要接 75 个。接下来就可以压测这两个负载点，检查响应延迟能否达标。

![同一故障下，集中部署保留三分之一副本，均匀部署保留三分之二。](/assets/eks/comparison.png)

## ALB 还能把请求发给谁？

Pod 已就绪，负载均衡器的健康检查却可能还没通过。把上面的均匀部署换成目标组视图。这里使用 AWS Load Balancer Controller，Ingress 配置了 `alb.ingress.kubernetes.io/target-type: ip`，[ALB 可以直接向 Pod IP 转发](https://docs.aws.amazon.com/eks/latest/userguide/alb-ingress.html)。如果用 instance 模式，下一跳就要画到节点的 NodePort。

<video controls playsInline preload="none" width="100%" poster="/assets/eks/targets.png" aria-label="四次模拟请求依次到达 A2、B3、B3 和 C1。第二次与第三次请求之间，A 区退出。">
<source src="/assets/eks/trace.mp4" type="video/mp4" />
</video>

四次模拟请求依次到达 A2、B3、B3 和 C1。第二次与第三次请求之间，A 区退出。

[打开 12 个目标的项目](/assets/eks/targets.isotopo.json) · [查看 SVG 大图](/assets/eks/targets.svg)

从 B3 沿紫线往回看。每条线代表一次请求可能选中的目标。为了让相邻线路分开，图里给每个区单独留了一面，每面设四个出线点，每条路径沿等距轴转两次。

假设 ALB 已经停止向 A 区分发请求，B、C 两区仍然健康。再找一次 B3。

![A 区的四条线消失，入口和通往 B、C 两区的八条线都在原位。](/assets/eks/targets-remaining.png)

[打开剩余 8 个目标的项目](/assets/eks/targets-remaining.isotopo.json) · [查看 SVG 大图](/assets/eks/targets-remaining.svg)

两张图省略了故障探测时间。实际演练时还要核对[目标健康状态](https://docs.aws.amazon.com/elasticloadbalancing/latest/application/target-group-health-checks.html)。如果全部注册目标都不健康，ALB 可能触发 fail-open，继续向不健康的目标转发。

在空目录中用 [CLI](/zh/getting-started/01-install) 对比两份项目。结果会列出被移除的四个目标端点 A1 至 A4，以及 9 条走向不变的路径，其中包括客户端入口。

```sh
curl -fLO https://iso-topology.beauty/assets/eks/targets.isotopo.json
curl -fLO https://iso-topology.beauty/assets/eks/targets-remaining.isotopo.json
isotopo review targets.isotopo.json targets-remaining.isotopo.json --json |
  jq '{removed: [.connections.removed[].to], unchanged: .routes.unchanged}'
```

## 核对自己集群里的副本分布

需要 `kubectl`、`jq` 和读取节点与 Pod 的权限。先确认当前集群，在本地私有目录中替换命名空间和标签选择器后执行。文件可能包含内部信息，请留在本地。

```sh
kubectl get nodes -o json > nodes.json
kubectl get pods -n shop -l app=checkout -o json > pods.json
jq --slurpfile nodes nodes.json '
($nodes[0].items | map({
  key: .metadata.name,
  value: .metadata.labels["topology.kubernetes.io/zone"]
}) | from_entries) as $zone
| [.items[]
   | select(.metadata.deletionTimestamp == null)
   | select(any(.status.conditions[]?; .type == "Ready" and .status == "True"))
   | ($zone[.spec.nodeName] // error("Ready pod without a known zone"))]
| if length == 0 then error("No ready pods") else . end
| group_by(.) | map({zone: .[0], ready: length})
| {by_zone: ., worst_case_remaining: (map(.ready) | add - max)}
' pods.json
```

这段查询只统计 Ready 且未进入删除流程的 Pod，通过节点名关联可用区标签。缺少可用区信息时会报错。没有匹配副本的区不会出现在结果里，请对照预期的可用区清单。两次读取之间如果恰好发生滚动更新，等更新完成后再查一次。确认选择器只匹配要评估的工作负载。

## 调度策略该怎么设

假设 Pod 模板带有 `app: checkout` 标签，可以在 Deployment 的 `spec.template.spec` 中同时约束区间分布和节点间分布。

```yaml
# Under spec.template.spec in a Deployment
topologySpreadConstraints:
  - topologyKey: topology.kubernetes.io/zone
    maxSkew: 1
    whenUnsatisfiable: DoNotSchedule
    labelSelector:
      matchLabels:
        app: checkout
  - topologyKey: kubernetes.io/hostname
    maxSkew: 1
    whenUnsatisfiable: DoNotSchedule
    labelSelector:
      matchLabels:
        app: checkout
```

如果三个区、六台节点都符合调度条件且资源充足，每台两个副本可以同时满足这两条约束。若副本最少的区没有节点能满足内存请求，新 Pod 可能一直处于 Pending。先查调度事件，再决定是否放宽约束。

还要检查可用区是否仍符合调度条件。只剩两个符合条件的区时，单靠偏差上限仍可能排出每区 6 个副本。若业务要求至少有三个故障域，要评估在可用区约束中设置 `minDomains: 3` 的影响。少一个区时，更严格的约束可能阻止新副本启动。

参考 [AWS 的 EKS 数据平面可靠性建议](https://docs.aws.amazon.com/eks/latest/best-practices/data-plane.html)和 [Kubernetes 拓扑分布约束](https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/)。

## 打开项目，验证哪四个副本换了位置

先按[安装指南](/zh/getting-started/01-install)安装，或运行 `npm install -g @nexusfox88/iso-topology@latest`。在空目录执行以下命令。

```sh
curl -fLO https://iso-topology.beauty/assets/eks/01-concentrated.isotopo.json
curl -fLO https://iso-topology.beauty/assets/eks/03-distributed.isotopo.json
isotopo review 01-concentrated.isotopo.json 03-distributed.isotopo.json --json > review.json
jq '.nodes.moved[].id' review.json
isotopo studio 03-distributed.isotopo.json
```

位置发生变化的对象是 `pod_03`、`pod_04`、`pod_07` 和 `pod_08`。每摞顶部的 Kubernetes 标记也会跟着调整。用项目差异检查图里的改动，用上面的集群查询确认实际部署。

在 [Studio](/zh/guides/studio) 里保留等距视角。同一台节点上的副本共用平面坐标，切到俯视图会重叠。项目里可以编辑底板、节点和副本。视频另加了流量示意、标签和计数。

**再试一种分布。** 让 Agent 打开均匀分布的项目，保持节点位置不变。A 区每台放三个副本，B 区每台两个，C 区每台一个。检查 A 区失联后是否剩 6 个，C 区失联后是否剩 10 个。

[追踪 Kubernetes 请求](/zh/examples/kubernetes-architecture) · [对比等距图和俯视图](/zh/concepts/why-isometric) · [AWS 架构图标来源](https://aws.amazon.com/architecture/icons/)
