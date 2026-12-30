---
title: "编辑图源与保存工程"
sidebarTitle: "编辑操作"
description: "按节点 ID 或连接序号构造 EditOp，预览差异并管理撤销。"
---

编辑以原图源和一个 `EditOp` 为输入。应用先保留原始字节，得到有效的新图源和预览后，再把这次操作写入撤销历史。

## 两种调用方式

```go
src := []byte(`# my diagram
nodes:
  scene:
    shape: composite
    layout: {mode: row, gap: 1}
    parts:
      - {id: api, shape: rectangle, geom: {w: 120, d: 80, h: 30}, label: API}
      - {id: db,  shape: cylinder,  geom: {w: 100, d: 100, h: 36}, label: DB}
`)

// Drag "api" by (+50, 0) world units. ApplyOp returns the rewritten DSL,
// a fresh SVG and validation issues; ApplyOpText returns only the new text.
op := isotopo.EditOp{Kind: "move", Target: "node", ID: "api", DWX: 50, DWY: 0}
newSrc, svg, issues, err := isotopo.ApplyOp("yaml", src, op)
_ = svg; _ = issues; _ = err
// newSrc still starts with "# my diagram" — comments survive.
```

只改文本、稍后统一渲染时，使用下面的调用。

```go
// Apply only the text transform (e.g. you render separately, or with ELK):
newSrc, err := isotopo.ApplyOpText("yaml", src, op)
```

## 操作参数

| 操作|字段|效果 |
|---|---|---|
| `move` | `Target` (`node`\|`edge`), `ID`/`CI`, `DWX`,`DWY`, `Snap`, `Waypoints` | 移动节点或连接。自动布局场景首次移动时冻结为显式坐标。 |
| `move-segment` | `CI`, `Segment`, `DWX`, `DWY` | 移动指定线段并写入 `waypoints3d`。 |
| `set-field` | `Target` (`node`\|`edge`\|`canvas`), `ID`/`CI`, `Fields`（点分路径 → 值） | 写入字段，如 `style.palette.top`。 |
| `add` | — | 在场景追加默认矩形。 |
| `delete` | `Target`, `ID`/`CI` | 移除节点和关联边，或只移除边。先清空容器。 |
| `duplicate` | `Target: node`, `ID` | 以新 ID 向右下复制节点，容器有嵌套 ID 限制。 |
| `reparent` | `ID` （节点）, `Target` （分组 ID，或 `""` 表示场景根） | 迁入分组或移回根，移除旧偏移。禁止移到自己的后代中。 |

`CI` 是当前版本的连接序号。改动连接集合后要重新定位。`move-segment` 选择裁切前的正交三维线段，保持解析后的端点不动。水平段沿垂直方向移动，竖段可在 XY 平面移动。仅支持显式坐标的 YAML 或 JSON 场景。

命中测试只看可见线段。Studio 中另一段可见线与最佳命中距离相差不超过一个 CSS 像素时会拒绝选择，即使那段线没有编辑映射。被遮挡部分不参与比较。

不支持的路径、越界坐标、索引错误、超大结果和不唯一的连接映射都会被拒绝。拒绝或有效位移为零时保留输入。YAML 尽量保留注释和相邻内容，选中的内联对象或途经点可能重新排版。JSON 会规范缩进。

## HTTP 与持久化

[本地 HTTP 接口](/zh/reference/http)把预览和写盘分开。Studio 在服务模式下会对可解析的非空编辑自动调用 `/api/save`。需要隔离试验时打开文件副本。D2 与 JSON 能解析并不意味着每个文本操作都支持它们。
