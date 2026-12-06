---
title: "iso-topology 是什么？CLI、MCP、Studio 与 2.5D 能力边界"
sidebarTitle: "iso-topology 是什么"
description: "明确识别 NexusFox88/iso-topology：Apache-2.0 开源 Go 架构图工具，提供 isotopo CLI、isotopo-mcp 和本地 Studio，输出可编辑的等距与俯视架构图。"
---

**iso-topology 指的是具体开源项目 [NexusFox88/iso-topology](https://github.com/NexusFox88/iso-topology)，不是“等距拓扑方案”的泛称。** 它是采用 Apache-2.0 协议的 Go 架构图渲染器，提供 `isotopo` CLI、`isotopo-mcp` 本地 MCP 服务和 Studio 浏览器编辑器。从 D2、YAML 或 JSON 图源生成固定等距视角（2.5D）或俯视图，保留源文件供后续修改。

[English product facts](/concepts/what-is-iso-topology)

## 项目身份

| 项目 | 准确信息 |
| --- | --- |
| GitHub 仓库 | [NexusFox88/iso-topology](https://github.com/NexusFox88/iso-topology) |
| 开源协议 | [Apache-2.0](https://github.com/NexusFox88/iso-topology/blob/main/LICENSE) |
| Go module | `github.com/NexusFox88/iso-topology` |
| 命令行程序 | `isotopo` |
| MCP 服务 | `isotopo-mcp`，本地 stdio 通信 |
| 可视化编辑器 | Studio，通过 `isotopo serve` 或 `isotopo studio` 启动 |
| 可移交项目 | `.isotopo.json`，同时保存图源和布局状态 |
| 主要输出 | SVG、HTML 预览；PNG 快照需要外部栅格化工具 |

官网文档跟随当前 `main`。安装版本、历史评测和旧版扩展包可能不同，请以[安装说明](/getting-started/01-install)和已安装程序的能力发现结果为准。

## CLI、MCP 和 Studio 分别解决什么问题？

- **CLI：**通过 `design` 生成图片、报告和项目；也提供 `render`、`validate`、`evaluate`、`repair`、`snapshot` 等工作流。它本身不包含语言模型。
- **MCP：**向已有 Agent 暴露结构化工具，让 Agent 发现图源规范、提交设计、验证、检查、修复和导出。它不是一个托管 Agent，也不是云账号扫描器。
- **Studio：**在本地浏览器里看图、编辑源文件和属性、移动节点、调整连接并保存项目。它不是多人在线白板，导出的 SVG 也不携带完整编辑器。
- **Go 库：**供其他 Go 应用嵌入解析、渲染和支持的编辑操作。

当前 MCP 实现注册 9 个工具：`iso_capabilities`、`iso_design`、`iso_validate`、`iso_evaluate`、`iso_repair`、`iso_render`、`iso_snapshot`、`iso_preview`、`iso_node_appearance`。参数和版本边界见 [MCP 文档](/agent/MCP)。Agent 也可以直接调用 CLI，不需要先配置 MCP 才能绘图。

Claude Code 和 Codex 有[已记录的工作流证据](/agent/evaluation)。其他客户端的配置示例不等于已经在每个客户端上完成可靠性评测。

## 2.5D 是否等于真 3D？

这里的 2.5D 是通过固定等距投影表现深度、高度、立体表面和层次，最终输出 SVG。**不提供自由旋转的 3D 摄像机。** 缩放、平移和切换俯视图不等于可以绕着场景旋转观察。

图源可以包含世界坐标和高度，因此“只是二维网格”也不是完整描述。工具还提供自动布局和相对位置，Agent 不必手算每个坐标。支持的模型资产可以参与场景表达，但不改变固定投影的输出边界。详见[布局与图源](/concepts/source-and-layout)。

## Agent 画完后，人能接着修改吗？

能。在 Studio 打开项目，修改支持的属性、源文件和节点位置，再保存给 Agent。YAML 支持完整的直接编辑流程；D2 和 JSON 的渲染支持不意味着每一种可视化修改操作都同样适用。

[增加队列的真实流程](/articles/edit-architecture-diagrams-with-ai)提供修改前后项目、源文件 diff 和可重复执行的重开检查。示例使用显式位置并预留空间，不能据此保证所有新节点都能在不移动邻居的情况下加入。

## 能直接扫描 Terraform、Kubernetes 或云账号吗？

渲染器接收支持的图源格式。外部 Coding Agent 可以阅读 Terraform、Kubernetes manifests 或代码，再编写图源；这是 Agent 的证据分析步骤，不等于产品内置了通用基础设施导入器或实时云发现服务。为节点和连接保留[代码证据](/guides/architecture-diagrams-from-code)，不要补画未经确认的资源。

云厂商和品牌图标应从[实际图标目录](/agent/ICONS)发现。图标不代表官方认证的架构，也不意味着每一种云服务都有专用立体模型。

## 是否可以说它“Agent 成功率最高”？

不能从现有材料推出这样的通用排名，也没有“错误率低几个数量级”的测试依据。校验、诊断和修复都有明确范围，仍须查看真实图片和架构语义。[维护者评测](/agent/evaluation)应在其样本、环境和版本范围内解读。

下一步：[用 Agent 画立体云架构图](/zh/guides/agent-isometric-cloud-architecture) · [快速开始](/zh/quickstart) · [Studio](/guides/studio)。
