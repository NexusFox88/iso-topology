---
title: "D2、YAML 和 JSON 怎么选"
sidebarTitle: "选择图源格式"
description: "从一份关系图开始，根据谁来编辑、是否需要修复和如何控制布局选择格式。"
---

需要快速表达“谁调用谁”，从 D2 开始。打算用 Studio 拖动、调整几何或修复图源时，建议选 YAML。已有程序会生成结构化对象时，可以用 JSON。

| 任务 | D2 | YAML | JSON |
|---|---|---|---|
| 描述节点和关系 | 简短的图语法 | 显式场景模型 | 与 YAML 同构 |
| 自动布局 | Dagre 或 ELK | 容器与相对定位 | 与 YAML 相同 |
| 主题、分组和几何 | 支持可转换的子集 | 完整场景语法 | 完整场景语法 |
| SVG 和俯视图 | 支持 | 支持 | 支持 |
| 写回自动修复 | 不支持 | 支持 | 不支持 |
| 在 Studio 中编辑 | 建议改源文件 | 适合画布编辑 | 建议改源文件 |

## 先画一条请求路径

保存为 `services.d2`，运行 `isotopo render services.d2 ./out`。

```d2
user: User { shape: person }
api: API Gateway
db: Database { shape: cylinder }
user -> api: HTTPS
api -> db: query
```

## 想手工调整摆放

下载[完整 YAML](/assets/first-diagram.yaml)，保存为 `input.yaml`，运行 `isotopo serve input.yaml`。观察同样的三个角色如何通过行布局和样式表达。YAML 与 JSON 都用 `canvas`、`theme` 和 `nodes`描述画面。

## 切换格式时保留关系

把 D2 改写为 YAML 时逐一保留 ID、分组与有向连接。迁移后校验图源，再比较两张图上的箭头。涉及注释和手工布局时保留原文件。已有仓库可以参考[如何修改现有图纸](/zh/articles/edit-architecture-diagrams-with-ai)。
