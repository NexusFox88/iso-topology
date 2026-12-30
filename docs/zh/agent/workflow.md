---
title: "用 Agent 创建、检查和续改图纸"
sidebarTitle: "Agent 工作流"
description: "把图源、布局状态和可复查的输出一起交给下一个编辑者。"
---

## 从用途和阅读宽度开始

先说清楚读者需要看懂哪条路径、哪些节点必须保留。调用 `iso_design`，根据展示位置选 `overview`、`explanation` 或 `deployment`。指定宽度只改变阅读预算，不能据此删去服务。

## 完整流程

```mermaid
flowchart LR
  A[Discover capabilities] --> B[Author YAML]
  B --> C[Validate and evaluate]
  C --> D[Repair supported defects]
  D --> E[Use returned DSL]
  E --> F[Render and inspect]
  F -->|Needs revision| B
  F --> G[Deliver SVG and source]
```

| 阶段|工具|结果 |
| --- | --- | --- |
| 绘图与续改 | `iso_design` | 图源、图片和状态 |
| 调整外观 | `iso_node_appearance` | 可复用的模型或配方 |
| 发现能力 | `iso_capabilities` | 支持的形状、参数和主题 |
| 校验 | `iso_validate` | 问题位置与建议 |
| 评估 | `iso_evaluate` | 几何和构图观察 |
| 修复 | `iso_repair` | 修改后的 YAML 与变更记录 |
| 渲染 | `iso_render` | SVG、HTML 和图源副本 |
| 查看 | `iso_snapshot` | PNG 预览 |
| 聚焦 | `iso_preview` | 选中元素或连接的 SVG |

## 把检查结果交给 Agent

1. 用 `iso_capabilities` 请求 `section: quickstart`，需要更多字段时再查完整定义。
2. 根据[提示模板](/zh/agent/PROMPT_TEMPLATE)编写图源。先解决语法、节点 ID 和连接错误，再比较交叉与内容溢出。
3. 使用 `iso_repair` 返回的新图源继续工作。聚焦仍然存在的问题，最多做两轮针对性修正。保留用户的布局、注释和业务关系。
4. 读取实际输出，在交付宽度检查标签、箭头和裁切区域。对不能确定的路径明确给出位置。

## 在终端复现

将[三节点示例](/assets/first-diagram.yaml)保存为 `input.yaml`，依次执行下列步骤。

```bash
isotopo capabilities --section quickstart
isotopo validate input.yaml
isotopo evaluate input.yaml
isotopo repair input.yaml --compose --write
isotopo render --report input.yaml ./out
isotopo snapshot input.yaml ./out
isotopo preview input.yaml ./detail.svg api
```

## 交接与下一次修改

交付 SVG、未丢失内容的图源和 `project.isotopo.json`。收到修改要求后重新读盘，保留 ID，将布局作为 `previous` 传入。使用结构化标题时要修改 `content.header`。用 `iso_review` 比较旧项目和副本。浏览器只负责编辑，理解自然语言的工作由用户连接的 Agent 完成。
