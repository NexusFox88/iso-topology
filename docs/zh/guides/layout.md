---
title: "让新增节点跟着原来的布局走"
sidebarTitle: "布局与相对位置"
description: "按连接、行列或相对关系摆放组件，了解什么时候需要手动控制坐标。"
---

一组部件遵循同一规律时，在容器上设置 `layout`。两个服务之间的位置关系比整齐排列更重要时，使用 `place`。

| 目标 | 选择 | 示例 |
|---|---|---|
| 根据请求路径排列 | `auto` | 布局随连接变化 |
| 沿同一世界坐标轴排列 | `row` 或 `column` | 同一层的服务 |
| 多列面板 | `grid` | `layout: {mode: grid, cols: 3}` |
| 中心与周边 | `ring` | 第一个部件放在中心 |
| 紧邻某个部件 | `place` | `place: {rightOf: api, gap: 2}` |

## 从一行服务开始

保存为 `layout.yaml`，运行 `isotopo render layout.yaml ./out`。将 `row` 改为 `column` 再渲染，检查节点 ID 与连接方向是否保持一致。

```yaml
canvas: {background: "#F7F8F5"}
nodes:
  scene:
    shape: composite
    layout: {mode: row, gap: 2}
    parts:
      - {id: api, shape: rectangle, label: API}
      - {id: cache, shape: cylinder, label: Cache}
      - {id: db, shape: cylinder, label: Database}
    connectors:
      - {from: api, to: cache, routing: orthogonal, arrow: triangle}
      - {from: api, to: db, routing: orthogonal, arrow: triangle}
```

## 给分组独立的布局

在 `group` 上声明自己的 `layout` 和嵌套 `parts`。让分组先随内容自动增大，再决定是否固定尺寸。`gap` 表示网格单元数，`gridStep` 决定每格的世界坐标长度。

## 什么时候手动拖动

固定位置能传达额外含义时，再考虑拖动。Studio 可能将相应范围的自动排列转换成显式偏移。保存前检查[图源和布局状态](/zh/concepts/source-and-layout)，需要保持关系时优先修改 `place`。
