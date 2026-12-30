---
title: "查找渲染产物"
sidebarTitle: "输出文件"
description: "从导出目录挑选整图、节点切片、HTML 和可以继续编辑的图源。"
---

## 目录结构

运行 `isotopo render scene.yaml out`，从 `out/topology.svg` 开始。下列树形清单表示典型目录，具体文件取决于输入和选项。

```
<out>/
├── topology.svg              ← the full scene SVG (drop into anywhere)
├── topology.html             ← embed snippet + editable DSL source
├── topology.{yaml,d2,json}   ← source copy (rename + edit + re-render)
└── nodes/
    ├── _index.html           ← gallery of every per-element SVG
    ├── <id>.svg              ← standalone SVG of one element
    ├── <id>.html             ← embed snippet + per-element YAML fragment
    └── <id>.yaml             ← per-element DSL fragment (re-renderable)
```

## 整图和部件

- `topology.svg` 可嵌入文档，缩放时保持矢量清晰度。
- `topology.html` 在浏览器打开，用于查看和缩放。实时写回需启动 [Studio](/zh/guides/studio)。
- `topology.<yaml|d2|json>` 对应输入图源。需要保留手动布局时用 `design` 生成的 `project.isotopo.json`。

```bash
open out/topology.html        # macOS
xdg-open out/topology.html    # Linux
start out/topology.html       # Windows
```

`nodes/_index.html` 便于浏览部件。按 ID 取出单件 SVG、查看页或 YAML 片段。

```markdown
The ![queue](./out/nodes/queue.svg) holds pending jobs.
```

```bash
isotopo render out/nodes/queue.yaml /tmp/queue-only
# /tmp/queue-only/topology.svg is just the queue
```

## 在其他产品中使用

Markdown 文档优先使用相对路径。移动文档时同时移动依赖文件。

```markdown
![architecture](./out/topology.svg)
```

HTML 页面可以引用外部 SVG，也可以内联可信的 SVG 内容。

```html
<img src="out/topology.svg" alt="architecture"/>
```

```html
<!-- copy contents of out/topology.svg straight into the HTML -->
```

给 Agent 检查时优先提供源文件和报告。需要分析最终绘制结果时再附 SVG。

```bash
cat out/topology.svg | <pipe-to-llm>
```

演示文稿不支持 SVG 时可生成指定宽度的 PNG。

```bash
rsvg-convert -w 1600 out/topology.svg -o topology.png
```

## 检查文件与显示效果

```bash
# Quick "did the render produce the expected element ids?"
ls out/nodes/*.svg | sed 's|.*/||;s|\.svg$||'

# Run the entire output through an automated diff with a previous run
diff -r prev-out/ out/

# Sanity-check the SVG renders in a browser
open out/topology.html
```

| 现象|原因|处理 |
|---|---|---|
| 缺少背景或网格 | 未设置画布 | 添加 `canvas: {background: "#FAFBFC", grid: iso}`。 |
| 元素消失 | 缺少 ID | 为每个部件分配唯一 ID。 |
| 连接落点不对 | 默认使用中心 | 用 `from: api.right-mid` 固定在面中心。 |
| 分组像普通矩形 | 子项为空 | 在 `parts` 中加入子项。 |
| 只有一层 | 数量不足 | 设置 `stack: {count: 3, gap: 10}`。 |
| 看不到标注 | 锚点没有匹配的 ID | 运行 `isotopo validate` 查找相近 ID。 |

## 文件体积

下表是示例规模，字体、内嵌图像和节点数都会影响结果。

| 文件|常见大小 |
|---|---|
| topology.svg | 50–250 KB |
| topology.html | 比 SVG 多约 5 KB |
| nodes/*.svg | 每个 1–20 KB |
