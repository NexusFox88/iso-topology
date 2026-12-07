---
title: "有哪些开源架构图工具？按工作流选择"
sidebarTitle: "选择架构图工具"
description: "按可编辑云架构图、Terraform 视图、Agent 与画布协作、等距插图选择工具，用一次保存后的修改检验是否适合团队。"
---

先想清楚图画完后，团队要继续维护什么文件。从 Terraform 生成的部署视图、可以随手调整的画布，以及用于设计文档的等距插图，后续修改的方式各不相同。

想让 Agent 画可继续编辑的等距云架构图，可以试 iso-topology；要从 Terraform 出图，可以评估 TerraVision；希望在画布里与 Agent 一起修改，可以看 OpenFlowKit，或 draw.io 搭配 drawio-skill。下面按实际任务说明怎么选、该保留什么，以及如何验证下一次修改。

本文由 iso-topology 维护者编写，所链接的产品文档于 2026 年 12 月 7 日核对；下方实际案例使用 iso-topology 跑通。[English](../../guides/open-source-architecture-diagram-tools.md)。

## 按实际任务选工具

| 你要完成的任务 | 候选工具与编辑方式 | 试用时保留什么、检查什么 |
|---|---|---|
| 为 README 或设计评审画等距架构插图 | **[iso-topology](../../concepts/features-and-limits.md)**：Agent 通过 CLI 或 MCP 操作，你可以在本地 Studio 调整。 | 保存 `.isotopo.json` 项目和源码。人工修改后重开，再让 Agent 继续改；导出 SVG 放进文档。 |
| 把 Terraform 描述的基础设施画出来 | **[TerraVision](https://github.com/patrickchugh/terravision)**：提供 Terraform 出图 CLI，以及云架构图 MCP 工作流。 | 选择包含真实网络边界的模块测试。安装需要 Graphviz 和 Git；Terraform 工作流还需要 Terraform。 |
| 让 Agent 写 YAML，在本地渲染云服务图 | **[archdraw](https://github.com/No1Joon/archdraw)**：YAML 转 SVG/PNG 的 CLI，提供 Schema 和 JSON 校验报告。 | 保留 YAML，检查服务图标解析、嵌套分组和改动的连线；渲染器本身不调用 LLM。 |
| 在 draw.io 里继续修改 | **[drawio-skill](https://github.com/Agents365-ai/drawio-skill)**：Agent skill，带 CLI 工作流、增量同步和可选 MCP 服务。 | 保留 `.drawio` 模型，人工移动后试一次其文档中的同步流程；导出工作流需准备 draw.io 桌面 CLI。 |
| 人与 Agent 修改同一张打开的画布 | **[OpenFlowKit](https://github.com/openflowkit/openflowkit)**：可视化画布、文本输入和实时 MCP 编辑。 | 保存并重开画布，再做第二次 Agent 修改；核对目标文档需要的导入、导出格式。 |
| 直接在 Markdown 文档中维护文本图 | **[Mermaid](https://mermaid.js.org/intro/)**：由文档平台或 CLI 渲染文本定义。 | 图源跟文档一起保存；先检查文档平台支持的语法和版本。 |

其他任务也有合适的候选：[D2](https://d2lang.com/tour/intro/) 提供声明式图语言和 CLI；[Diagrams](https://diagrams.mingrammer.com/docs/getting-started/installation) 使用 Python 和 Graphviz；[Structurizr DSL](https://docs.structurizr.com/dsl) 用于维护 C4 模型；讨论方案时可以用 [Excalidraw](https://github.com/excalidraw/excalidraw) 画草图。

## 等距插图，还是可以旋转的 3D 场景？

等距视图可以在固定阅读角度下，为小型架构图增加空间层次。下面这张 iso-topology 示例将 AWS 服务图标放在中性底座上，箭头表示应用流程，图中没有表达子网部署。

![包含 ALB、ECS API 和 Worker、SQS、RDS、ElastiCache 的 AWS 等距应用架构](/assets/aws-agent/after.png)

[打开完整 SVG](/assets/aws-agent/after.svg) · [下载可编辑项目](/assets/aws-agent/after.isotopo.json)

iso-topology 输出固定的等距或俯视投影。Studio 用于修改图中的内容和布局；它与旋转 3D 摄像机是两种操作。

如果演示需要自由旋转视角或播放 3D 场景动画，[iCraft Editor](https://github.com/gantFDT/icraft) 的文档列出了这些能力。采用前要看它的[当前许可证](https://github.com/gantFDT/icraft/blob/main/LICENSE)：标明为商业专有许可，因此不能仅因它有公开 GitHub 仓库，就将其作为满足开源要求的方案。

依赖关系密集时，也试试平面视图。在文档实际展示尺寸下检查箭头和文字。[Mermaid 与等距图示例（英文）](/articles/mermaid-to-isometric-architecture-diagrams)保持两边组件、关系和配色可比，便于判断哪种呈现更适合读者。

## 用一次“继续修改”测试选型

用同一个小任务测试候选工具，更容易看出日常维护的成本：

1. 画出 Client → API → Worker，让 API 和 Worker 连接数据库，保存可编辑文件。
2. 用团队日常准备采用的编辑方式，把 Worker 改名为 Jobs。
3. 将保存后的版本交给 Agent，要求在 API 和 Jobs 之间加入队列，保留无关节点和连线。
4. 重新打开结果，检查改名、两条新连接，以及希望保留的手动布局。
5. 按文档展示尺寸导出并检查箭头，再从保存的文件重现结果。

[AWS 教程](/zh/guides/agent-isometric-cloud-architecture)提供修改前后项目、完整源码差异和操作步骤。我们在 Studio 中手动改名，再由 CLI 加入队列；改名被保留，重开后有七个节点、七条连线。下载的对比图两边都保留 Worker 标签，便于只观察增加队列这一项变化。

记录安装成本、无关内容是否改变、修改是否顺手，以及导出依赖。[维护者评测](../../agent/evaluation.md)另行保留了 iso-topology、Mermaid、D2 的具体任务、版本与产物，可以据此设计自己的试用。

## 如果起点是代码或基础设施配置

想让图反映实际仓库，先确定每个组件和连接分别由哪些文件证明。工具原生解析 Terraform，与 Agent 阅读 Terraform 后编写图源，是两种不同的流程。iso-topology 的[从代码生成架构图指南](./architecture-diagrams-from-code.md)采用后者：Agent 读取依据，再编写图源；架构再次变化时，也要重新核对这些依据。

想试上面的等距图，从 [AWS 教程的 Agent 请求和安装步骤](/zh/guides/agent-isometric-cloud-architecture)开始。想先试一个更小的编辑任务，可以用[增加队列示例（英文）](/articles/edit-architecture-diagrams-with-ai)。两者都会留下可继续修改的项目文件。
