---
title: "引擎能力与可选值"
sidebarTitle: "能力表"
description: "按图元、输入格式、布局引擎和样式键查找引擎支持的取值。"
---

运行 `isotopo capabilities` 获取本机的实际能力。当前文档对应契约版本 **0.5.0**。契约版本与安装包版本分开维护。

## 设计与外观

- `isotopo design`、`iso_design` 和 `DesignScene` 使用布局状态版本 1。未指定主题时可采用 `technical-v1`。总览、讲解和部署的默认宽度分别为 960、1280、1600 像素。
- `isotopo appearance apply`、`iso_node_appearance` 和 `ApplyOpText` 只在用户明确要求时改变外观。部件可以保留固定厚度、边距、旋转和重复装饰。

## 输入与布局

`manual` 代表作者能控制组合与位置，仍可使用容器自动布局和相对定位。

| 扩展名|布局|说明 |
|---|---|---|
| `.yaml` | manual | 可用相对位置、容器布局或显式坐标。 |
| `.json` | manual | 用 JSON 表达相同的组合结构。 |
| `.d2` | auto | 先执行 D2 布局再转换。 |

| 引擎|边|用途 |
|---|---|---|
| `dagre` | polyline | 默认，自然折线。 |
| `elk` | orthogonal | 避障正交折线。 |

## 形状与别名

高度列是默认拉伸系数，可用 `geom.h` 覆盖。

| 形状|可用别名|高度|用途 |
|---|---|---|---|
| **array1d** | `array1d` | 1.0 | 一维单元行。 |
| **array2d** | `array2d` | 1.0 | 二维地面网格。 |
| **array3d** | `array3d` | 1.0 | 三维网格。 |
| **boundary** | `boundary` | 1.0 | 仅虚线边界的分组。 |
| **circle** | `circle`, `oval` | 1.0 | 圆盘。 |
| **cloud** | `cloud` | 0.8 | 云状轮廓。 |
| **composite** | `composite` | 1.0 | 含多个子项的复合场景。 |
| **custom_path** | `custom_path` | 1.0 | 多边形轮廓拉伸。 |
| **cylinder** | `cylinder`, `queue`, `stored-data`, `stored_data` | 1.0 | 存储或队列。 |
| **group** | `group` | 1.0 | 带标题的半透明容器。 |
| **hexprism** | `hexagon` | 0.7 | 六棱柱，用于网关或中间件。 |
| **iso_text** | `text` | 0.3 | 薄文字面板。 |
| **octprism** | `octprism` | 1.0 | 八棱柱，用于检查点。 |
| **person** | `c4-person`, `c4_person`, `person` | 1.2 | 人员或用户。 |
| **rack** | `rack` | 1.0 | 带槽位的机架。 |
| **rectangle** | `callout`, `class`, `code`, `document`, `hierarchy`, `image`, `package`, `page`, `rectangle`, `sequence-diagram`, `sequence_diagram`, `sql-table`, `sql_table`, `square`, `step` | 1.0 | 通用服务方盒。 |
| **triprism** | `triprism` | 1.0 | 三棱柱，用于分发或提示。 |
| **wedge** | `wedge` | 0.7 | 斜面体。 |

## 组合原语

### `group` 分组

位置 `node.parts[*]`

写法 `{shape: group, layout: {mode: row|column|grid|ring}, parts: [...], label: "…", geom: {h}}`

| 字段|含义 |
|---|---|
| `geom` | 基底厚度默认 6，可指定宽深。 |
| `label` | 顶面或屏幕标签。 |
| `layout` | 自动排列子项。 |
| `parts` | 子部件列表，可嵌套分组。 |

### `stack` 堆叠

位置 `node.parts[*].stack`

写法 `stack: {count: N, gap: g}`

| 字段|含义 |
|---|---|
| `count` | 层数，1 保留原样。 |
| `gap` | Z 轴步长，默认部件高度加 4。 |

### `canvas-grid` 画布与网格

位置 `document.canvas`

写法 `canvas: {background: "#FAFBFC", grid: iso, gridColor: "#E2E6EE", gridStep: 36}`

| 字段|含义 |
|---|---|
| `background` | 背景色。 |
| `depthSort` | 深度排序开关，默认关闭。 |
| `grid` | 等距线、点、斜线、纯色或无网格。 |
| `gridColor` | 网格颜色。 |
| `gridStep` | 世界单位间距，默认 40。 |
| `iconMode` | 服务图可用 `face`。 |
| `padding` | 画布边距，单位为像素。 |
| `projection` | 默认 `iso`，平面用 `top`。 |
| `scopes` | 跨部署边界的逻辑分组。 |

### `annotation` 标注

位置 `document.annotations[*] | node.annotations[*] (v3.0)`

写法 `{anchor: <part-id>, text: "…", side: top|right|bottom|left, distance: 60}`

| 字段|含义 |
|---|---|
| `anchor` | 指向的部件 ID。 |
| `bg` | 填充，默认白色。 |
| `border` | 轮廓，默认近黑色。 |
| `distance` | 轮廓到标注框的距离。 |
| `side` | 相对部件的方向。 |
| `text` | 用换行符分隔多行。 |

### `connector` 连接

位置 `node.connectors[*]`

写法 `{from: <part-id>, to: <part-id>, routing: straight|orthogonal|orthogonal2|bezier, arrow: none|triangle, label: "…"}`

| 字段|含义 |
|---|---|
| `arrow` | `none` 无箭头，`triangle` 实心箭头。 |
| `bend` | 自动路径的世界坐标偏移。 |
| `elbow` | `xFirst` 或 `yFirst`。 |
| `from` | 起点部件或锚点。 |
| `labelBg` | 底色默认 `#FFFFFFEE`。 |
| `labelColor` | 前景默认 `#1F2433`。 |
| `labelFontFamily` | 字体，支持 Source Sans Pro 度量。 |
| `labelFontSize` | 等距默认 13，平面默认 10。 |
| `labelFontWeight` | 字重默认 600。 |
| `routing` | 正交、直线或曲线。 |
| `to` | 终点部件或锚点。 |
| `waypoints` | 二维内部转角，覆盖偏移。 |
| `waypoints3d` | 正交路径的三维内部转角，优先于二维转角。 |

### `layout` 布局

位置 `node.layout | node.parts[*].layout (groups)`

写法 `layout: {mode: row|column|grid|ring|auto, engine: elk|dagre, cols: N, gap: 1, padding: 1, align: start|center|end}`

| 字段|含义 |
|---|---|
| `align` | 交叉轴对齐。 |
| `cols` | 网格列数。 |
| `engine` | 根场景的自动布局引擎。 |
| `gap` | 相邻子项间距。 |
| `mode` | 布局方式见枚举。 |
| `padding` | 容器内边距。 |

### `place` 相对位置

位置 `node.parts[*].place`

写法 `place: {rightOf: <sibling-id>, inFrontOf: <sibling-id>, above: <sibling-id>, gap: 1, gapX: 2, gapY: 0, align: start|center|end}`

| 字段|含义 |
|---|---|
| `above` | 置于目标之上。 |
| `align` | 其余轴对齐。 |
| `behind` | 目标后方。 |
| `gap` | 默认间距。 |
| `gapX` | X 方向覆盖。 |
| `gapY` | Y 方向覆盖。 |
| `inFrontOf` | 目标前方。 |
| `leftOf` | 目标左侧。 |
| `rightOf` | 目标右侧。 |

### `preset` 样式预设

位置 `theme.presets + node.parts[*].preset`

写法 `theme: {presets: {<name>: <Style>}}  →  part: {preset: <name>}`

| 字段|含义 |
|---|---|
| `preset` | 按名称引用预设。 |
| `theme.presets` | 样式名称到定义的映射。 |

### `icon` 图标

位置 `node.parts[*].icon`

写法 `icon: "iso://glyph/<name>[/light|/RRGGBB]" | "iso://si/<slug>[/light|/RRGGBB]" | "iso://brand/<name>"`

| 字段|含义 |
|---|---|
| `icon` | 使用内置字形、Simple Icons 或品牌别名。 |

## 样式键

| 块|可用字段 |
|---|---|
| `palette` | `top`, `left`, `right`, `topGradient {from, to, dir}`, `leftGradient {from, to, dir}`, `rightGradient {from, to, dir}`, `note: on prisms (v3.12) left/rightGradient shade the visible side walls by normal dominance — +x-facing walls take right, +y-facing walls take left, matching the box's two-wall semantics` |
| `stroke` | `color`, `width`, `dash` |
| `faces (v3.3)` | 按面名设置 `fill`、`strokes` 和 `details`。 |
| `text` | 字体、字号上限、颜色和方向。字号可能随表面预算缩小。 |
| `effects` | 透明度、间距、圆角、阴影、光晕、纹理和线框。完整字段见字段索引。 |

## 枚举

按原样复制下列取值。出图前使用 `isotopo validate` 排查拼写错误或默认回退。

| 键|可用值 |
|---|---|
| `annotation_side` | `top`, `right`, `bottom`, `left` |
| `connector_anchor` | `top`, `top-mid`, `center`, `bottom`, `bottom-mid`, `left`, `left-mid`, `right`, `right-mid`, `back`, `back-mid`, `front`, `front-mid`, `port-left`, `port-back`, `port-right`, `port-front` |
| `connector_arrow` | `none`, `triangle` |
| `connector_routing` | `straight`, `orthogonal`, `orthogonal2`, `bezier` |
| `layout_engine` | `elk`, `dagre` |
| `layout_mode` | `row`, `column`, `grid`, `ring`, `auto` |
| `place_relation` | `rightOf`, `leftOf`, `inFrontOf`, `behind`, `above` |

查看[图源字段](/zh/reference/fields)、[图标](/zh/agent/ICONS)和[组合示例](/zh/agent/RECIPES)。
