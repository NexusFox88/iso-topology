---
title: "AWS 拓扑图：追踪一次跨可用区的写入"
sidebarTitle: "AWS 架构图"
description: "追踪跨可用区的数据库写入，或在一张 ECS 应用图里插入 SQS 并验证原有布局。"
---

[对照写入和复制路径](https://nexusfox88.github.io/claude-code-architecture-diagrams/#aws)。先在平面图找出连到主库的两条写入箭头，再切到等距图，看哪一条跨了可用区。

<div className="iso-guide-jumps">

[追踪跨区写入](#追踪跨区写入) · [加入 SQS](#在-ecs-中加入-sqs) · [导出项目](#导出修改后的项目)

</div>

<span className="iso-bookmark" id="双可用区部署图" />

## 追踪跨区写入

用户从 **Web B** 下单，数据也会写入 B 区吗？打开[双可用区项目](/assets/plates/aws-dual-az.isotopo.json)，沿着 **API B** 的实线找到箭头终点。切换到平面图核对连线，也可以并排比较两个视图。

<div className="iso-blueprint is-isometric not-prose" lang="zh">
<div className="iso-view-tools">
<a href="/assets/plates/aws-dual-az.isotopo.json" download="aws-dual-az.isotopo.json">下载工程 ↓</a>
<div className="iso-view-choice"><button type="button" data-swap="">切到平面图</button><button type="button" data-pair="" aria-pressed="false">对照</button></div>
</div>
<div className="iso-drawings" aria-live="polite">
<div className="iso-drawing"><a href="/assets/solutions/aws-dual-az-plan.svg" target="_blank" rel="noopener"><img src="/assets/solutions/aws-dual-az-plan.png" alt="两台 API 都写入 RDS 主库。紫色虚线表示主备复制。" /></a><div className="iso-legend"><a href="/assets/solutions/aws-dual-az-plan.svg" target="_blank" rel="noopener">平面图 SVG ↗</a> 两台 API 都写入 RDS 主库。紫色虚线表示主备复制。</div></div>
<div className="iso-drawing"><a href="/assets/plates/aws-dual-az.svg" target="_blank" rel="noopener"><img src="/assets/plates/aws-dual-az.png" alt="两组私有服务分处两个可用区。API B 的写入要跨区。" /></a><div className="iso-legend"><a href="/assets/plates/aws-dual-az.svg" target="_blank" rel="noopener">等距图 SVG ↗</a> 两组私有服务分处两个可用区。API B 的写入要跨区。</div></div>
</div>
</div>

写入跨到了 **A 区**。两个 API 都向同一台 **RDS 主库**写入数据。虚线表示从主库到 B 区备用实例的同步复制。

主库离线后会怎样？接着看 [RDS 故障切换](/zh/solutions/aws-multi-az)。如果想分析结账和定价服务的可用性，可以另看[双区部署模板](/assets/gallery/aws-two-az.yaml)和[对应的平面图](/assets/cases/aws-failure-domains-top.svg)。

<span className="iso-bookmark" id="在另一张-ecs-应用图里加上-sqs" />

## 在 ECS 中加入 SQS

这里使用独立的 ECS 应用项目，可以直接从这一步开始。图中的 API 直接调用 Worker。接下来只在这条路径上加入队列，保留数据库和缓存的连线。

![负载均衡器将请求发给 ECS 上的 API，API 直接调用 Worker](/assets/aws-agent/before.svg)

<span className="iso-bookmark" id="先动手改一处" /><span className="iso-bookmark" id="在-studio-中调整" />

### 把服务改名为 Orders

[在浏览器中打开 ECS 应用图](https://nexusfox88.github.io/iso-topology/?example=aws)。选中 **API / ECS**，将标签改为 **Orders**，点击 **Apply label**。下载可编辑项目，命名为 `orders.isotopo.json`。

也可以在本地编辑。下载 [before.isotopo.json](/assets/aws-agent/before.isotopo.json)，安装 Node.js 和 npm 后，在下载目录执行以下命令。

```bash
npx --yes --package=@nexusfox88/iso-topology@latest isotopo studio before.isotopo.json
```

在 [Studio](./studio.md) 中改名，等待保存完成，停止服务，把文件名改为 `orders.isotopo.json`。也可以直接[下载改名后的项目](/assets/aws-agent/orders.isotopo.json)，从这里继续。

<Accordion title="让 Agent 准备项目并改名">

```text
用 iso-topology 打开 https://iso-topology.beauty/assets/aws-agent/before.isotopo.json
把 API / ECS 的显示名称改成 Orders，保留节点位置、AWS 图标和所有连接。
保存为 orders.isotopo.json，重新打开并导出 SVG。我会继续编辑这个项目。
```

</Accordion>

<span className="iso-bookmark" id="让-agent-画出第一张图" /><span className="iso-bookmark" id="接着加一个队列" />

### 把改过的项目交给 Claude Code

在 `orders.isotopo.json` 所在目录打开 Claude Code 或其他编程 Agent。首次使用可以先[安装 iso-topology](/zh/quickstart#first-time-install-iso-topology)，或[接入 MCP 客户端](/zh/guides/agent-clients)。

```text
用 iso-topology 打开 orders.isotopo.json。保留名为 Orders 的 ECS 节点和现有布局。
只把 API 到 Worker 的直连换成 Orders → Amazon SQS → Worker。
保存为 orders-queued.isotopo.json，重新打开，导出 SVG。
列出哪些旧节点移动了，哪些连接改变了。
```

### 检查修改结果

沿负载均衡器的箭头找到 **Orders**，再确认任务流向为 **Orders → SQS → Worker**。图中箭头表示任务流向，实际接收消息时由 Worker 轮询 SQS。

[下载预期结果](/assets/aws-agent/orders-queued.isotopo.json)。这个项目在 Studio 中完成改名，再用 CLI 插入队列。六个原有节点都留在原位，最终共有七个节点、七条箭头。

如果仍然看到 **API / ECS**，请核对 Agent 是否打开了[原始模板](/assets/aws-agent/before.svg)。[直接给模板加队列的结果](/assets/aws-agent/after.svg)节点数相同，却没有保留改名。对照[只加队列的项目](/assets/aws-agent/after.isotopo.json)和[图源差异](https://nexusfox88.github.io/iso-topology/files/2a35f019f13267a46fde2b9643685029b2e3847f5cc91b0e12c11aa4290522e5/change.diff.txt)，就能分清两次修改。

<span className="iso-bookmark" id="换成你自己的应用" />

## 导出修改后的项目

在 `orders-queued.isotopo.json` 所在目录重新渲染已保存的项目。

```bash
npx --yes --package=@nexusfox88/iso-topology@latest isotopo design orders-queued.isotopo.json out/aws
```

将 `out/aws/topology.svg` 放进文档，保留 `out/aws/project.isotopo.json`，方便[下次在 Studio 中继续编辑](/zh/guides/studio)。

要画自己的系统，可以先[从代码追踪一条请求](/zh/guides/architecture-diagrams-from-code)，再[补充云资源边界和连接端口](/zh/guides/cloud-services)。[插入队列的完整示例](/zh/articles/edit-architecture-diagrams-with-ai)介绍了怎样逐行核对改动。
