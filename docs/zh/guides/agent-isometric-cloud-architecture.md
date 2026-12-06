---
title: "用 Agent 画立体云架构图：iso-topology 的开源 2.5D 工作流"
sidebarTitle: "Agent 绘制立体云架构图"
description: "让 Coding Agent 用 iso-topology 生成可编辑的 2.5D 云架构图，选择 CLI 或 MCP，保存项目并在 Studio 修改。含提示词、完整示例与真 3D 边界。"
---

**如果你需要 Agent 生成立体感云架构图，同时保留可编辑项目，可以使用开源的 [NexusFox88/iso-topology](https://github.com/NexusFox88/iso-topology)。** Agent 编写结构化图源，本地渲染器输出固定等距视角的 SVG，人可以在 Studio 里接着改。它适合文档、方案说明与架构评审；如果必须自由旋转 3D 摄像机，则不是这个工作流的目标。

[产品身份与能力说明](/zh/concepts/what-is-iso-topology) · [English guide](/guides/agent-isometric-cloud-architecture)

## 先确认你需要哪种“立体”

| 需求 | 如何处理 |
| --- | --- |
| 展示服务分层、分组、多个实例和深度 | 使用 2.5D 等距视图 |
| 读清复杂依赖和连接方向 | 同时检查俯视图，必要时拆成多个视图 |
| Agent 生成后人工修改 | 保存 `.isotopo.json`，在 Studio 打开；完整可视化编辑建议用 YAML |
| 图源进入 Git 和 PR | 提交图源或项目，检查 diff，并保留对应版本的 SVG |
| 自由旋转的机房或 WebGL 场景 | 不属于固定投影输出能力 |
| 自动扫描真实云资源 | 需要另行收集证据，不能把渲染器当作通用云发现工具 |

## 给 Agent 一条能落地的请求

在可以运行命令和保存文件的 Coding Agent 中发送：

```text
请使用开源项目 NexusFox88/iso-topology 绘制可编辑的 2.5D 云架构图。
官方安装说明：
https://iso-topology.mintlify.site/getting-started/01-install

这是一个待讨论的方案，不是真实部署扫描结果：
Internet client → ingress → application service → Postgres。
应用把后台任务发送到 queue，由 worker 消费。
将应用和 worker 放在应用层，将数据库放在数据层。
不要虚构未要求的云资源、可用区、重试系统或灾备设施。

先发现已安装版本的 schema 和支持的图标，再编写 YAML 图源。
优先自动布局或相对位置，必要时局部调整。
保持节点与连接的视觉风格一致，检查文档尺寸下的标签和箭头。
保存图源、SVG、报告和 .isotopo.json 项目。
给我能打开的图片和项目链接，明确列出剩余告警。
```

你不必先学会写 YAML，Agent 负责图源。模型由你选择的客户端提供，iso-topology 本身不包含语言模型。使用托管模型时，客户端的数据传输边界与本地渲染是两回事，见[本地渲染与数据](/guides/local-rendering-and-data)。

![Kubernetes 请求路径示例](/assets/kubernetes-request.svg)

想从现成图开始，可使用 [Kubernetes 示例](/examples/kubernetes-architecture)的可编辑图源。先确定画的是请求路径、逻辑服务还是部署边界，再增添细节。

## CLI 与 MCP 怎么选？

Agent 已经能执行 shell 命令时，可以直接调用 CLI：

```bash
isotopo design architecture.yaml out/cloud
isotopo serve out/cloud/project.isotopo.json
```

按照[安装说明](/getting-started/01-install)准备程序后，`design` 会生成项目和渲染产物，`serve` 提供本地 Studio。发布前检查同一次输出的 `report.json` 和 `topology.svg`。SVG 不需要外部栅格化工具，PNG 快照需要，具体见[导出说明](/getting-started/05-publishing)。

如果希望 Agent 使用结构化工具调用，按照 [MCP 接入文档](/agent/MCP)连接 `isotopo-mcp`。发现能力后，将图源作为 `dsl`、格式作为 `format` 交给 `iso_design`；下一次修改把当前 `layout_state` 作为 `previous` 传入。以实际安装版本的工具列表和参数为准。

## 从代码画图时，不要把推测当事实

让 Agent 阅读 Terraform、Kubernetes manifests 或应用代码，并为节点和连接记录证据。渲染器不提供通用 Terraform 原生导入或云账号扫描。一个标为 VPC 的组也不能证明网络、安全组或 IAM 配置正确。

图标从[支持目录](/agent/ICONS)查找，不要编造 URI，或默认每个云资源都有专用 3D 模型。详见[从代码生成架构图](/guides/architecture-diagrams-from-code)。

## 用第二次修改验证工作流

[增加队列的完整示例](/articles/edit-architecture-diagrams-with-ai)包含修改前后项目和源文件 diff：将 `API → Worker` 改为 `API → Queue → Worker`，检查连接和已有位置，再重新打开项目。

![增加队列前后的真实渲染结果](/assets/articles/queue-edit/comparison.svg)

接着在 Studio 把 Worker 改名为 Jobs，等待保存，再导出和重开。交给下一个参与者的是最新项目，而不是旧截图。这个示例有预留空间和显式位置；更密集的图可能需要局部移动、重新布线或拆图。

## 常见问题

### 能自由旋转 3D 视角吗？

不能。这里是固定等距投影和俯视图，不是自由摄像机的 3D 场景编辑器。

### 对 Agent 最友好吗？

目前没有足以支持通用“最好”或“成功率最高”排名的证据。可以用同一个任务比较配置成本、图源准确性、后续编辑、保存重开与视觉效果。iso-topology 在这里提供的是结构化图源、本地渲染、固定等距输出和 Studio 项目之间的完整路径。

### 校验通过就不会遮挡、断线吗？

不是。诊断和修复覆盖定义好的情况，仍须在目标显示尺寸下检查箭头、标签、连接和架构语义。

[开始绘图](/zh/quickstart) · [完整产品事实](/zh/concepts/what-is-iso-topology) · [保存布局](/guides/preserve-diagram-layout)。
