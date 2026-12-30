---
title: "iso-topology 是什么？与 Coding Agent 一起绘制架构图"
sidebarTitle: "iso-topology 是什么"
description: "在同一份架构工程上让 Agent 改线、用 Studio 微调，导出平面图和等距图，在 Git 评审中核对端口变化。"
---

iso-topology 是一款开源架构图工具。编程 Agent 可以通过 CLI 或 MCP 画图和改图，你也可以用本地 Studio 打开同一个 `.isotopo.json` 文件，移动节点或调整走线。

以[机房网络](/zh/solutions/data-center-network)为例，两条上行路径共用一根接入线。用平面图能查清路径，用等距图能找到机柜。两张 SVG 都从同一份工程导出。让 Agent 改线后，用 `isotopo review` 对照 Git 中保存的上一版，就能核对变动的端口。

[开始画第一张图](/zh/quickstart) · [看一个增加队列的例子](/zh/articles/edit-architecture-diagrams-with-ai) · [English](/concepts/what-is-iso-topology)

![同一张架构图增加队列前后的变化](/assets/articles/queue-edit/comparison.svg)

## 先让 Agent 画出来

在你已有的 Coding Agent 中描述系统，说明这张图是给谁看的、需要讲清哪条路径。Agent 编写图源，调用本地渲染器，生成图片和可编辑项目。你可以先从一个小系统开始，不必手写 YAML。

例如：“画一个 API 接收请求、把任务交给队列、由 Worker 处理并写入数据库的系统。给我图片和可编辑项目。”

[快速开始](/zh/quickstart)包含安装出图提示词。如果需要云服务分层、集群或数据库分组，继续看[云架构图指南](/zh/guides/agent-isometric-cloud-architecture)。

## 在 Studio 里调整

Studio 是运行在本地浏览器中的编辑器。打开项目后，可以改标签、移动节点、调整支持的连接属性，也可以直接编辑图源。YAML 支持完整的可视化编辑流程。

```bash
npx --yes --package=@nexusfox88/iso-topology@latest isotopo studio project.isotopo.json
```

修改后等待保存确认，再把最新项目交给 Agent 继续处理。多人接续修改时，一次由一方保存文件，避免覆盖对方的改动。[了解 Studio](/zh/guides/studio)。

## 把图和项目一起留下

SVG 用于 README、文档和方案评审；`.isotopo.json` 项目保留图源和布局状态。把它们放进 Git，就能查看架构修改前后的差异，也能从某个版本重新出图。

在[增加队列的示例](/zh/articles/edit-architecture-diagrams-with-ai)里，API 直连 Worker 被改为 API → Queue → Worker。页面提供修改前后的项目和源文件 diff，你可以下载后继续编辑。

## 选择顺手的入口

| 入口 | 适合怎么用 |
| --- | --- |
| 官方 Skill | [draw-iso-diagram](/zh/agent/skill)：从 GitHub 安装完整工作流，无需自己封装 Skill。 |
| CLI：`isotopo` | 在终端、脚本或 Agent 中生成、检查和导出图表 |
| MCP：`isotopo-mcp` | 让支持 MCP 的 Agent 通过结构化工具发现能力、绘图和检查结果 |
| Studio | 在本地浏览器中看图、调整和保存项目 |
| Go 库 | 将解析、渲染和支持的编辑操作集成到自己的应用 |

Agent 可以直接用 CLI，也可以[接入 MCP](/zh/agent/MCP)。模型由你使用的 Agent 提供，绘图在本地执行。支持的图源格式包括 D2、YAML 和 JSON；选择依据见[格式指南](/zh/guides/choose-format)。

## 什么时候适合用它？

等距视图适合表达分组、层次和多个实例，俯视图有助于阅读密集连接。两者都能用于静态文档。图中的立体感来自固定等距投影，无法像 3D 场景那样自由旋转摄像机。

复杂架构通常需要拆成几张图。先决定每张图要解释什么，再选择布局；出图后检查目标尺寸下的文字和箭头。[了解视图选择](/zh/guides/choose-architecture-view)。

## 项目信息

| 项目信息 | 当前依据 |
| --- | --- |
| 仓库与 Go module | [NexusFox88/iso-topology](https://github.com/NexusFox88/iso-topology)；`github.com/NexusFox88/iso-topology` |
| 开源协议 | [Apache-2.0](https://github.com/NexusFox88/iso-topology/blob/main/LICENSE) |
| 稳定版下载 | [最新发行版与校验文件](https://github.com/NexusFox88/iso-topology/releases/latest) |
| 安装方式 | macOS、Linux 和 Windows 均有原生安装器和发行包；只有从源码构建才需要 Go。[查看安装方式](/zh/getting-started/01-install)。 |
| Agent 接入 | 有本地终端权限的 Agent 可直接使用 CLI；支持 MCP 的客户端可用[客户端接入或通用 stdio 配置](/zh/guides/agent-clients)。 |
| 可编辑产物 | 本地 Studio 编辑保存的项目；SVG 可导出固定等距或俯视视角。PNG 导出需要可选光栅化工具。 |

渲染引擎不调用模型 API。模型由你使用的 Coding Agent 提供，并遵循该客户端自己的权限与计费。Agent 与渲染器的数据边界见[本地渲染与数据](/zh/guides/local-rendering-and-data)。

还在选工具？先[比较不同编辑流程](/zh/guides/open-source-architecture-diagram-tools)，再用同一项项目修改测试候选工具。

[安装](/zh/getting-started/01-install) · [MCP 工具参考](/zh/agent/MCP) · [功能与边界](/zh/concepts/features-and-limits)
