---
title: "有哪些开源架构图工具？按工作流选择"
sidebarTitle: "选择架构图工具"
description: "对比可视化画布、代码即图表、C4 建模和等距架构图，按真实编辑、Git 维护和 Agent 协作需求选择工具。"
---

[iso-topology 是什么](/zh/concepts/what-is-iso-topology) · [用 Agent 画立体云架构图](/zh/guides/agent-isometric-cloud-architecture)


画架构图的开源工具包括用于可视化编辑的 draw.io、Excalidraw，用于文本绘图的 Mermaid、D2、PlantUML，用 Python 描述基础设施的 Diagrams，围绕 C4 建模的 Structurizr DSL，以及支持等距与俯视架构场景的 iso-topology。选择时，先确定要维护的是画布、文本、架构模型还是可编辑的空间场景。

本文由 iso-topology 维护者编写。其他工具的说明依据所链接的官方文档，核对日期为 2026 年 12 月 3 日；这是工作流选型指南，不是对所有工具做过实测的性能排行榜。[English version](../../guides/open-source-architecture-diagram-tools.md)。

## 按实际任务选工具

| 你的主要任务 | 可以评估的工具 | 选型时还要确认 |
|---|---|---|
| 在画布上直接摆放形状、连线并精调布局 | [draw.io / diagrams.net](https://www.drawio.com/) | 团队使用哪种存储方式；保留可编辑图文件，不能只交付 PNG。 |
| 架构讨论、方案草图、手绘风表达 | [Excalidraw](https://github.com/excalidraw/excalidraw) | 如何保留画布源文件，以及怎样把讨论草图变成长期维护的文档。 |
| 在文档中用文本描述流程或关系 | [Mermaid](https://mermaid.js.org/) | 文档平台实际支持的语法和版本，不能假定所有宿主都支持最新功能。 |
| 用声明式文本和本地 CLI 维护图 | [D2](https://d2lang.com/) | 用真实场景测试布局引擎，保留 D2 源文件。 |
| 用 Python 代码组织云服务和基础设施节点 | [Diagrams](https://diagrams.mingrammer.com/docs/getting-started/installation) | 本地渲染依赖 Python 和 Graphviz，CI 环境也要准备相应依赖。 |
| 以 C4 软件架构模型为中心维护视图 | [Structurizr DSL](https://docs.structurizr.com/dsl) | 先定义系统边界和模型，再选择查看与导出流程。 |
| 用文本维护 UML、组件、部署或时序图 | [PlantUML](https://plantuml.com/) | 选择匹配的图类型与渲染环境。 |
| 需要等距或俯视架构图，同时保留源码供人工与 Agent 继续修改 | [iso-topology](../../concepts/features-and-limits.md) | 固定投影是否适合读者；保留 YAML，并检查标签与关系方向。 |

代码仓库公开不等于每个组件都采用开源许可证。例如 [tldraw 当前 SDK 许可说明](https://tldraw.dev/community/license)将 SDK 定义为 source available，并说明生产使用所需许可。实际选型应核对具体组件与版本，区分 SDK、示例代码、扩展和托管服务。

## iso-topology 适合放在哪个候选组？

当你需要等距或俯视架构表达，希望把图源存进 Git，并让 Agent 和可视化编辑器接续修改同一个文件时，可以把 iso-topology 加入候选。它的 YAML 路径支持场景组合、样式和保留注释的源码编辑；本地 MCP 提供七个发现、验证、评估、修复、渲染、快照与预览工具。配置方法见 [MCP 文档](../../agent/MCP.md)，实际结果和限制见 [工作流评测](../../agent/evaluation.md)。

如果决定性需求是文档平台原生渲染 Mermaid、维护 C4 模型，或多人自由白板讨论，应优先评估相应工作流。iso-topology 不是实时多人白板，导出的 SVG 也不包含完整编辑器。不要因为几种工具都能画节点与连线，就把它们当作无差别替代品。

对于关系密集的架构，发布前应比较等距图和俯视图。源码通过验证，不能证明架构含义正确，也不能保证缩小后每条箭头和标签都可读。

## 用一次“继续修改”测试选型

用同一个小任务测试候选工具，比只比较第一张截图更容易发现维护成本：

1. 创建 User → API → Database，并保存可编辑源文件。
2. 增加 Cache 和 API → Cache 连线。
3. 通过团队准备日常使用的编辑方式，把 API 改为 Public API。
4. 重新打开源文件，再增加 Worker，检查刚才的改名和已有连接是否保留。
5. 导出并在文档实际展示尺寸下检查标签和箭头，再从干净的工作目录重现输出。

记录安装步骤、修改成本、源码差异和渲染依赖。如果有 Agent 参与，要求它先读取最新文件再继续修改。文本输入并不自动保证可靠交接；可视化画布文件也不等于无法进入版本管理。

现有 [维护者实测](../../agent/evaluation.md)提供 iso-topology、Mermaid、D2 的产物和局限。不能把该样本的结论推广到未测试的工具、客户端或环境。

## 直接试一张可继续编辑的图

从[本地 Studio 快速开始](/zh/quickstart) 打开示例、修改节点并导出 SVG。CLI 与编辑器在你的电脑上运行，不调用模型；教程包含安装和保存步骤。

如果你已有具体任务，可以继续查看 [RAG](../../examples/rag-pipeline.md)、[ClickHouse](../../examples/clickhouse-architecture.md)、[LangChain](../../examples/langchain-agent-architecture.md)的完整图源与修改任务，或通过 [CI 发布流程](../../getting-started/05-publishing.md)让文档随源码更新。

选择绘图工具前，先[确定架构视图](./choose-architecture-view.md)：系统上下文、逻辑容器、部署实例和请求场景回答不同问题。
