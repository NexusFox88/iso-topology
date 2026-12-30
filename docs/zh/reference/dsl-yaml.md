---
title: "用 YAML 或 JSON 描述一张图"
sidebarTitle: "YAML 与 JSON"
description: "定义画布、节点、连接和标注，控制相对位置、容器布局和手动布线。"
---

## 文档结构

YAML 和 JSON 使用同一套字段。先确定根节点和子部件，再选布局。下面的片段分别展示嵌套位置，完整例子在本页末尾。[字段索引](/zh/reference/fields)列出了类型、枚举和必填项。

```yaml
canvas:        # optional — page-level backdrop
  ...
theme:         # optional — document-wide default style
  ...
nodes:         # required — map of node id → Node
  scene:
    shape: composite
    parts:
      - ...
    connectors:
      - ...
annotations:   # optional — screen-space callouts
  - ...
```

## 画布

```yaml
canvas:
  background: "#FAFBFC"   # solid color behind the scene
  grid: iso               # iso | dots | hatch | solid | none
  gridColor: "#E2E6EE"    # pattern stroke / dot color
  gridStep: 40            # tile size in world units (default 40)
  projection: iso         # iso (default) | top
  # routing: negotiated   # optional coordinated automatic connections
```

`canvas` 决定整图背景、网格和投影。用 `iso` 展示纵深，用 `top` 检查平面关系。命令行的显式投影优先于画布设置。

## 主题

```yaml
theme:
  palette:                    # default face colors for every part
    top:   "#FFFFFF"
    left:  "#7E94B5"
    right: "#A6B7D2"
  stroke: {color: "#1F2937", width: 1.2}
  text:   {family: Inter, size: 12, weight: "600", color: "#1F2937"}

  shapes:                     # per-shape-type overrides (optional)
    cylinder:
      palette: {top: "#FFC", left: "#A82", right: "#D04"}
    person:
      palette: {top: "#EBC8A9", left: "#8E673E", right: "#A77F58"}
```

用 `theme.use` 选择内置主题，按形状或单个部件覆盖。查看[主题与样式](/zh/reference/dsl-theme)。

## 节点与内容

```yaml
nodes:
  scene:
    shape: composite
    parts:
      - {id: a, shape: rectangle, geom: {w: 100, d: 100, h: 30}, label: A}
    connectors:
      - {from: a, to: b, arrow: triangle}
```

`nodes` 的键是节点标识。整张图通常由一个 `composite` 场景承载，`parts` 保存子部件。保持 ID 稳定，显示文字改在 `label` 中。

```yaml
theme: {use: technical}
nodes:
  service:
    shape: rectangle
    content:
      header: Order service
      rows: [POST /orders, Publishes OrderCreated, 'Owner: Commerce']
```

矩形系列支持结构化内容。`content.header` 取代普通标签，`rows` 排在右侧面。表格位于顶面标题下方。圆角会限制实际可用面积。

```yaml
content:
  header: Order schema
  cells: [[Column, Type], [order_id, uuid], [status, string]]
  cellColors: [['#DCE4D6', '#DCE4D6']]
```

若内容被裁切，先查看[内容适配诊断](/zh/reference/diagnostics)，再增大部件或减少单行文字。

## 子部件 CompositePart

```yaml
- id: api
  shape: rectangle
  geom:
    w: 140       # iso world X extent
    d: 90        # iso world Y extent (depth into screen)
    h: 30        # iso world Z extent (extrusion height)
  place:
    rightOf: gateway   # position = solved from a sibling relation
    gap: 2             # in cells
  label: "API Gateway"
  icon: "iso://brand/kafka"    # iso:// ref, http(s) URL, data: URI, or a
                               # local image path (./logo.svg — inlined at render)
  style:
    palette: {top: "#3B82F6"}
    text:    {color: "#FFFFFF"}
```

世界坐标的 `wx` 正向投影到右下，`wy` 正向投影到左下，`wz` 正向垂直向上。子项偏移相对父级。不要直接把鼠标像素当成世界坐标。

## 常用形状

| 形状|外观 |
|---|---|
| `rectangle` | 有顶面和左右侧面的方盒。 |
| `cylinder` | 圆柱体，也适用于 `queue` 和 `stored_data`。 |
| `circle` | 有厚度的圆盘。 |
| `cloud` | 带厚度的云形。 |
| `person` | 圆柱身体和圆头。 |
| `iso_text` | 薄文字面板。 |
| `composite` | 包含 `parts` 的复合场景。 |
| `group` | 有标题的容器。 |

更多参数见[几何与外观](/zh/reference/shapes-geometry)。

## 组合与定位

### 相对兄弟节点定位

```yaml
- id: gateway
  shape: rectangle                       # no place → anchors the scene
  geom: {w: 100, d: 100, h: 90}
- id: api
  shape: rectangle
  place: {rightOf: gateway, gap: 2}      # 2 cells to gateway's +x side
  geom: {w: 120, d: 80, h: 30}
- id: s2
  shape: rectangle
  place: {rightOf: api, inFrontOf: api, gap: 0}   # corner-to-corner stair
  geom: {w: 120, d: 80, h: 30}
```

| 字段|含义 |
|---|---|
| `rightOf` / `leftOf` | 沿 X 轴向右或向左，互斥。 |
| `inFrontOf` / `behind` | 沿 Y 轴靠近或远离观察者，互斥。 |
| `above` | 沿 Z 轴放在目标顶面并居中。 |
| `gap` | 间距，默认 1 个单元。 |
| `gapX` / `gapY` | 分别覆盖两个地面轴的间距。 |
| `align` | 未约束轴对齐，可选 `start`、`center`、`end`。 |

同一轴只定义一个方向。先检查引用对象是否为同级，再检查依赖是否构成环。

### 自动排列容器子项

```yaml
- id: board
  shape: group
  label: "Dashboard"
  geom: {h: 20}                          # thickness only
  layout: {mode: grid, cols: 3, gap: 0.5, padding: 0.7}
  parts:
    - {id: c1, shape: rectangle, geom: {w: 90, d: 90, h: 4}, label: test}
    - {id: c2, shape: rectangle, geom: {w: 90, d: 90, h: 4}, label: dev}
    # …
```

| 字段|含义 |
|---|---|
| `mode` | `row` 沿 X，`column` 沿 Y，`grid` 按行换列。可用模式见能力表。 |
| `cols` | 网格列数，默认对元素数平方根向上取整。 |
| `gap` | 子项间距，默认 1。 |
| `padding` | 容器内边距，默认与间距相同。 |
| `align` | 轨道内交叉轴对齐，默认 `center`。 |

布局控制子项，间距按单元计算。需要明确固定部件时优先在源文件表达位置，后续再用 Studio 微调。

### 分组与堆叠

```yaml
- id: cluster
  shape: group
  label:  "Kubernetes Cluster"
  layout: {mode: row, gap: 1.5}
  parts:
    - {id: api,    shape: rectangle, geom: {w: 120, d: 80, h: 30}}
    - {id: worker, shape: rectangle, geom: {w: 120, d: 80, h: 30}}
```

`group` 适合在服务之间标记边界。`stack` 适合重复同构副本。

```yaml
- id: pods
  shape: rectangle
  geom: {w: 110, d: 110, h: 36}
  stack: {count: 3, gap: 10}     # 3 layers, 10 units apart in Z
  label: "Pods"
```

不带层号的 ID 指向底层。下面的第二条线连到索引为 2 的层。

```yaml
- {from: ingress, to: pods}      # bottom layer
- {from: ingress, to: pods~2}    # top layer
```

### 有向连接

```yaml
nodes:
  scene:
    shape: composite
    parts: [...]
    connectors:
      - from: api               # part id (or "id.anchor" — see below)
        to:   db
        routing: orthogonal     # straight (default) | orthogonal | bezier
        arrow:   triangle       # none (default) | triangle
        label:   "query"
        stroke:  {color: "#1F2937", width: 1.2, dash: "4 3"}
```

`from` 和 `to` 支持节点 ID 和端口。需要固定可见落点时显式选择端口，重命名显示标签不会改变 ID。用 `orthogonal` 或 `orthogonal2` 保持沿世界坐标轴转折。

多行连接标签可指定 `labelFontFamily: Source Sans Pro`。`labelFontWeight` 支持 400、600（默认）、700、normal 和 bold。字号在等距图默认 13，平面图默认 10。受支持的整段文字保留换行、空行和空格，其余字体可能使用估算。标签放置后仍存在冲突时，报告记录 `connector-label-placement`。优先拉开间距或调整路径。

### 手动指定转角

```yaml
      - from: api
        to:   db
        routing: orthogonal
        waypoints: [{wx: 120, wy: -40}, {wx: 120, wy: 60}]   # world corners, source→target
```

`waypoints` 按起点到终点列出内部转角，优先于 `bend`。需要保留高度时使用三维途经点。

```yaml
      - from: api.port-right
        to: db.port-left
        routing: orthogonal2
        waypoints3d:
          - {wx: 120, wy: 40, wz: 0}
          - {wx: 120, wy: 40, wz: 80}
          - {wx: 200, wy: 40, wz: 80}
```

非空 `waypoints3d` 优先于二维途经点、偏移和自动路径。只在两种正交模式中生效，直线或贝塞尔模式会保留数据并报告警告。切回后即可恢复。最多 512 个内部转角，坐标必须有限。

### 屏幕标注

```yaml
annotations:
  - anchor: api                  # id of a part to point at
    side:   right                # top | right | bottom | left
    distance: 60                 # world-unit gap from part silhouette
    text: "p95 < 100ms\nregion edge"
    bg:     "#FFFFFF"
    border: "#1F2937"
    fontSize: 11
```

用 `anchor` 关联部件。标注和引导线依赖投影后的边界。切换投影后重新核对，不要把屏幕标注当作图中的连接。

## 完整示例

保存为 `scene.yaml`，保留缩进。

```yaml
canvas:
  background: "#FAFBFC"
  grid: iso
  gridColor: "#E2E6EE"
  gridStep: 40

theme:
  palette: {top: "#FFFFFF", left: "#7E94B5", right: "#A6B7D2"}
  stroke:  {color: "#1F2937", width: 1.2}
  text:    {family: Inter, size: 12, weight: "600", color: "#1F2937"}

nodes:
  scene:
    shape: composite
    parts:
      - id: cluster
        shape: group
        label:  "Cluster"
        layout: {mode: row, gap: 1.5}
        parts:
          - id: api
            shape: rectangle
            geom:  {w: 120, d: 80, h: 30}
            label: "API"
          - id: pods
            shape: rectangle
            geom:  {w: 100, d: 100, h: 30}
            label: "Pods"
            stack: {count: 3, gap: 10}
      - id: ingress
        shape: cloud
        place: {behind: cluster, gap: 2}
        geom:  {w: 120, d: 80, h: 24}
        label: "Ingress"
    connectors:
      - {from: ingress, to: cluster, routing: orthogonal, arrow: triangle}
      - {from: api, to: pods, routing: orthogonal, arrow: triangle}

annotations:
  - anchor: pods~2
    side:   right
    text:   "3 replicas"
    fontSize: 11
```

```bash
isotopo render scene.yaml ./out
open ./out/topology.html
```

## 单独复用部件

`nodes/<id>.yaml` 可以独立渲染。需要整个工程的位置和连接时传递原工程，避免从单件导出反推上下文。

## 渲染前校验

```bash
isotopo validate scene.yaml
```

退出码 2 表示警告，3 表示错误。根据返回路径定位字段。补全可使用 [JSON Schema](/agent/schema/dsl.schema.json)。
