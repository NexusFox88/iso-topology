---
title: "主题、字体与表面样式"
sidebarTitle: "主题与样式"
description: "按文档、形状和部件设置样式，判断最终采用哪一组颜色、文字和效果。"
---

## 四组样式

下列片段展示字段所在层级。`style` 可以写在部件上，公共默认值放在主题中。

```yaml
style:
  palette: {...}       # face fills (top / left / right)
  stroke:  {...}       # silhouette stroke
  text:    {...}       # label typography
  effects: {...}       # opacity, margin, corner radius
```

### 配色 palette

```yaml
palette:
  top:   "#FFFFFF"     # top face fill (lit-from-above)
  left:  "#7E94B5"     # left face (in shadow)
  right: "#A6B7D2"     # right face (mid-tone)
```

优先指定需要改变的面。顶面、左右侧面分别接受颜色，渐变配置用于控制同一表面的明暗。

```yaml
palette:
  topGradient:   {from: "#FFE188", to: "#F59E0B", dir: down}
  leftGradient:  {from: "#F4F4F8", to: "#D8DAE3", dir: down}
  rightGradient: {from: "#FFFFFF", to: "#E8E8EE", dir: down}
```

### 描边 stroke

```yaml
stroke:
  color: "#1F2937"     # CSS color
  width: 1.2           # SVG stroke-width
  dash:  "4 3"         # SVG stroke-dasharray syntax (or omit for solid)
```

### 文字 text

```yaml
text:
  family: "Inter, sans-serif"
  size:   12               # px
  weight: "600"            # CSS font-weight string
  color:  "#1F2937"
  orient: iso              # iso (default) | screen
  boxBg:     "#FFFFFF"     # used only with orient: screen
  boxBorder: "#1F2937"
```

检查字体、字号、颜色和实际放置区域。图缩到文档宽度后，可用 `design` 的显示报告核对最小字号。没有精确字体度量的文字应另做目检。

```yaml
style:
  text: {family: "Source Sans Pro", weight: "600", size: 18}
```

### 效果 effects

```yaml
effects:
  opacity: 0.9            # 0-1, multiplied across the whole part
  margin:  4              # padding inside the iso box (for content shapes)
  cornerRadius: 8         # rounded corners on box-family parts
  dropShadow: {dx: 0, dy: 10, blur: 16, color: "rgba(45,10,100,0.25)"}
  backglow:   {color: "#FFC857", radius: 80, opacity: 0.55}
  pattern:    {kind: hatch, color: "#FFFFFF", spacing: 8, angle: 30}
```

`dropShadow` 添加偏移阴影，`backglow` 在轮廓后添加光晕，`pattern` 支持斜线和点阵。`wireframe` 只保留线条，`grain` 添加颗粒。多效果叠加顺序见[效果管线](/zh/reference/shapes-geometry)。

### 可复用的表面细节

| 组件|用途 |
| --- | --- |
| `inset` | 带填充和轮廓的可选圆角面板。 |
| `divider` | 穿过区域垂直中心的分隔线。 |
| `slots` | 重复凹槽，数量默认 3，最大 32。 |
| `indicator` | 椭圆形状态灯或接点。 |

## 主题层

```yaml
theme:
  use: technical
  presets:
    controller:
      effects: {cornerRadius: 6, faceSplit: true}
      faces:
        left:
          details:
            - {kind: slots, x: 0.12, y: 0.2, w: 0.7, h: 0.6, count: 3, fill: "#617A64"}
        right:
          details:
            - {kind: indicator, x: 0.75, y: 0.3, w: 0.1, h: 0.4, fill: "#516E48"}
nodes:
  controller: {shape: rectangle, label: Controller, preset: controller}
```

```yaml
theme:
  # Defaults for every part:
  palette: {top: "#FFFFFF", left: "#7E94B5", right: "#A6B7D2"}
  stroke:  {color: "#1F2937", width: 1.2}
  text:    {family: Inter, size: 12, weight: "600", color: "#1F2937"}

  # Per-shape-type overrides (only when shape matches):
  shapes:
    cylinder:
      palette: {top: "#DEE1EB", left: "#0D32B2", right: "#1641C5"}
    person:
      palette: {top: "#EBC8A9", left: "#8E673E", right: "#A77F58"}
    cloud:
      palette: {top: "#FFFFFF", left: "#A5B8DC", right: "#C2CFE6"}
      stroke:  {color: "#5E6791"}
```

### 按几何类别设定默认值

```yaml
theme:
  shapeGeoms:
    rectangle: {w: 168, d: 104, h: 18}
    cylinder: {w: 120, d: 120, h: 64}
```

## 三层覆盖顺序

```
1. theme            (document-level defaults)
2. theme.shapes[s]  (shape-specific defaults — optional)
3. part.style       (per-part overrides — optional)
```

按字段从通用到具体合并。部件没有指定的键可继续继承。比如下面的圆柱单独设置顶面，侧面沿用圆柱类型的主题值。

```yaml
theme:
  palette: {top: "#FFFFFF", left: "#7E94B5", right: "#A6B7D2"}
  shapes:
    cylinder:
      palette: {top: "#DEE1EB", left: "#0D32B2", right: "#1641C5"}

nodes:
  scene:
    shape: composite
    parts:
      - id: db
        shape: cylinder           # picks up the cylinder shape defaults
        style:
          palette: {top: "#FCD34D"}   # ⇐ only override top; keep blue sides
        ...
```

结果的顶面为 `#FCD34D`，左侧为 `#0D32B2`，右侧为 `#1641C5`。描边和效果也参与继承。

## 省略主题与关闭效果

未指定主题时注意命令差异，`design` 可填入默认展示配置。要获得纯线框或明确的无效果外观，应在对应层指定设置，不能只删掉一个覆盖字段。

## 在侧面绘制插槽

`radiusLimit` 限制圆角上限。`minSpacing` 为插槽保留最小间距，空间不足时渲染器会减少插槽数量，至少保留一个。

```yaml
style:
  faces:
    right:
      details:
        - kind: slots
          x: 0.1
          y: 0.1
          w: 0.8
          h: 0.8
          count: 8
          radius: 0.5
          radiusLimit: 2
          minSpacing: 4
          fill: "#687B86"
```

用 `isotopo capabilities` 查看 `style_keys`，用[字段索引](/zh/reference/fields)核对类型。缩放图形后，检查表面细节仍在可见区域内。
