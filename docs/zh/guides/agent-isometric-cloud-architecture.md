---
title: "用 Agent 画立体云架构图：iso-topology 的开源 2.5D 工作流"
sidebarTitle: "Agent 绘制立体云架构图"
description: "让 Coding Agent 用 iso-topology 生成可编辑的 2.5D 云架构图，选择 CLI 或 MCP，保存项目并在 Studio 修改。附提示词和可下载项目。"
---

先画出云架构和请求路径，再打开 Studio 调整细节。本指南用 Kubernetes 示例和一次添加队列的修改，演示怎样让 Agent 和人工编辑接着使用同一个项目。

[认识 iso-topology](/zh/concepts/what-is-iso-topology) · [English guide](/guides/agent-isometric-cloud-architecture)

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

Agent 会编写 YAML 并在本地渲染。如果图源包含内部系统信息，先检查 [Agent 客户端的数据设置](/zh/guides/local-rendering-and-data)。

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

让 Agent 阅读 Terraform、Kubernetes manifests 或应用代码，再整理组件与连接。检查每条关系来自哪个文件，把尚未确认的部分标出来。目前这一步由 Agent 完成；渲染器接收整理后的图源。

从[图标目录](/agent/ICONS)选择组件，并保持整张图的风格一致。代码与连接的核对方法见[从代码生成架构图](/guides/architecture-diagrams-from-code)。

## 用第二次修改验证工作流

[增加队列的完整示例](/articles/edit-architecture-diagrams-with-ai)包含修改前后项目和源文件 diff：将 `API → Worker` 改为 `API → Queue → Worker`，检查连接和已有位置，再重新打开项目。

![增加队列前后的真实渲染结果](/assets/articles/queue-edit/comparison.svg)

接着在 Studio 把 Worker 改名为 Jobs，等待保存，再导出和重开。交给下一个参与者的是最新项目，而不是旧截图。这个示例有预留空间和显式位置；更密集的图可能需要局部移动、重新布线或拆图。

## 继续修改

保留最新项目，供下一次修改使用。接下来可以[保存手动布局](/guides/preserve-diagram-layout)、[导出到文档](/getting-started/05-publishing)，或查看[支持的格式与视角](/concepts/features-and-limits)。
