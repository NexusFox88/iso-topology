---
title: "选用 iso-topology 前需要确认什么"
sidebarTitle: "功能与边界"
description: "按任务选择 CLI、Studio、MCP 或 Go，了解导出依赖和交付前的检查项。"
---

iso-topology 是按 Apache-2.0 许可发布的 Go 库和命令行工具。输入文本，输出等距或俯视架构图。命令行入口叫 `isotopo`，MCP 服务叫 `isotopo-mcp`。

## 从任务选择接口

| 要做的事 | 推荐入口 |
|---|---|
| 描述节点和关系 | [D2](/zh/reference/dsl-d2)，使用 Dagre 或 ELK 布局 |
| 设置分组、副本与样式 | [YAML 或 JSON](/zh/reference/dsl-yaml)，支持自动布局、相对定位和显式坐标 |
| 手动编辑 | 用 `isotopo serve input.yaml` 启动[本地 Studio](/zh/guides/studio) |
| 让 Agent 操作 | 通过[本地 stdio MCP](/zh/agent/MCP)查能力、设计、修改外观、校验、评估、修复、渲染、截图或局部预览 |
| 嵌入应用 | [Go 库](/zh/reference/api)可以解析、校验、渲染并应用源文件编辑 |
| 交付 | SVG 和 HTML 预览，可选 PNG 快照或 PDF 转换 |

图标 URI 从[图标目录](/zh/agent/ICONS)复制。需要判断本机是否支持某个形状、组合方式或样式时，先运行 `isotopo capabilities`，对照[能力表](/zh/agent/CAPABILITIES)。

## 版本与运行环境

[从源码构建](/zh/getting-started/01-install)需要 Go 1.25 或更高版本。文档跟随主分支，`@latest` 安装已发布版本。遇到选项无法识别时，先检查 `isotopo version`、`isotopo doctor` 和命令实际所在路径。

本地绘图不需要模型密钥。Agent 如何处理工程内容取决于[客户端和服务提供方](/zh/guides/local-rendering-and-data)。PNG 快照需要 resvg 或 ImageMagick，PDF 可用 Inkscape 转换。交付时按目标软件检查[导出结果](/zh/getting-started/05-publishing)。

## 发布前的边界检查

- 两种投影都是固定视角。导出的 SVG 不包含完整的 Studio 编辑器，后续还要编辑时一并保留工程。
- 手工途经点会限制自动修复。诊断只覆盖已定义的几何情况。即便渲染成功，也要检查箭头方向、遮挡和标题。
- 字体与 SVG 阅读器会影响最终文字。按实际展示尺寸复核，尤其注意中文和长标签。
- 布线密度和诊断选项影响耗时。请在自己的代表性工程上测量。
