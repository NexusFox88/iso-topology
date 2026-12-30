---
title: "选择形状和几何参数"
sidebarTitle: "几何与外观"
description: "查找棱柱、阵列、机架、路径与参数化外观的尺寸、表面名称和限制。"
---

## 形状速查

| 类别|内置形状|关键参数 |
|--------|----------------|---------------|
| **Box** | `rectangle`, `square` | — |
| **Prism** | `triprism`, `hexprism`, `octprism` | `geom.sides` |
| **Cylinder** | `cylinder`, `queue`, `stored_data` | — |
| **Circle** | `circle` | — |
| **Cloud** | `cloud` | — |
| **Wedge** | `wedge` | — |
| **Custom path** | `custom_path` | `geom.params.path` |
| **Array** | `array1d`, `array2d`, `array3d` | `countX`, `countY`, `countZ`, `gap` |
| **Rack** | `rack` | `params.slots` |

## 棱柱

| 别名|边数|用途 |
|-------|-------|-------------|
| `triprism` | 3 | 告警或单向分发。 |
| `hexprism` | 6 | API 网关或中间件。 |
| `octprism` | 8 | 决策、路由或检查点。 |

```yaml
nodes:
  gw:
    shape: hexprism
    geom: { w: 150, d: 150, h: 44 }
    label: "API Gateway"
    style:
      palette: { top: "#EDE9FE", left: "#6D28D9", right: "#8B5CF6" }
```

`geom.sides` 控制截面的边数。换形状后请重新核对引用侧面的样式。

## 效果管线

```yaml
style:
  effects:
    effects:
      - kind: backglow
        color: "#A78BFA"
        radius: 40
        opacity: 0.5
      - kind: grain
        intensity: 0.2
        scale: 1.0
      - kind: outline
        color: "#DDD6FE"
        width: 2.5
        opacity: 0.9
```

| 效果|参数|用途 |
|------|-----------|-------------|
| `backglow` | `color`, `radius`, `opacity` | 在轮廓后添加光晕。 |
| `blur` | `stdDev` (or `blur`) | 高斯模糊。 |
| `grain` | `intensity`, `scale` | 颗粒纹理。 |
| `outline` | `color`, `width`, `dash`, `opacity` | 强化轮廓。 |
| `dropShadow` | `color`, `dx`, `dy`, `blur` | 添加投影。 |

按下面的优先级处理效果，避免同时依赖新列表和旧单项配置。

```
style.effects.effects (list)  overrides  style.effects.backglow (scalar)
style.effects.effects (list)  overrides  style.effects.outline (scalar)
... and so on for every effect kind.
```

## 斜面体

```yaml
nodes:
  ramp:
    shape: wedge
    geom: { w: 160, d: 140, h: 80 }
    label: "Traffic\nRamp"
    style:
      palette: { top: "#FEF3C7", left: "#D97706", right: "#F59E0B" }
      stroke: { color: "#92400E", width: 1.5 }
```

## 自定义轮廓

用 `geom.params.path` 描述平面轮廓。先用直线闭合形状，复杂曲线应先离散化。

| 命令|语法|用途 |
|---------|--------|-------------|
| `M` | `M x,y` | 起始位置。 |
| `L` | `L x,y` | 连接直线。 |
| `Z` | `Z` | 闭合路径，可省略。 |

```yaml
nodes:
  shield:
    shape: custom_path
    geom:
      w: 140
      d: 140
      h: 50
      params:
        path: "M 70,0 L 140,30 L 140,90 L 70,140 L 0,90 L 0,30 Z"
    label: "WAF"
    style:
      palette: { top: "#EFF6FF", left: "#1D4ED8", right: "#2563EB" }
      stroke: { color: "#1E3A8A", width: 1.5 }
```

## 表面名称

| 类别|表面名称 |
|-------------|-----------|
| Box | `top`, `left`, `right` |
| Prism | `top`, `side0` … `sideN-1` |
| Cylinder | `top`, `body`, `bottom-cap` |
| Wedge | `slope`, `right` |
| Custom path | `top`, `side0` … `sideN-1` |

```yaml
style:
  faces:
    top:
      fill:
        kind: linearGradient
        stops:
          - { offset: 0, color: "#A78BFA" }
          - { offset: 1, color: "#6D28D9" }
        angle: 135
      stroke:
        layers:
          - { color: "#DDD6FE", width: 1.5, offset: -1 }   # inner highlight
    side0:
      fill: { kind: solid, color: "#4338CA" }
```

## 阵列

| 参数|默认值|含义 |
|-----------|---------|-------------|
| `countX` | 3 | 沿 X 轴的单元数。 |
| `countY` | 3 (`array2d`/`array3d`) or 1 (`array1d`) | 沿 Y 轴的单元数。 |
| `countZ` | 1 (`array1d`/`array2d`) or 3 (`array3d`) | 沿 Z 轴的单元数。 |
| `gap` | 6 | 单元间距，使用世界单位。 |

| 形状|默认网格|用途 |
|-------|-------------|--------------|
| `array1d` | 3×1×1 | 流水线、副本。 |
| `array2d` | 3×3×1 | 分片、节点池。 |
| `array3d` | 3×3×3 | GPU 集群或张量。 |

```yaml
nodes:
  matrix:
    shape: array2d
    geom: { w: 200, d: 200, h: 24 }
    label: "Shard Matrix"
    params:
      countX: 4
      countY: 4
      gap: 6
    style:
      palette: { top: "#DBEAFE", left: "#1E40AF", right: "#2563EB" }
```

## 机架

| 参数|默认值|含义 |
|-----------|---------|-------------|
| `slots` | 4 | 槽位层数。 |

```yaml
nodes:
  rack:
    shape: rack
    geom: { w: 80, d: 60, h: 220 }
    label: "Server Rack"
    params:
      slots: 5
    style:
      palette: { top: "#334155", left: "#0F172A", right: "#1E293B" }
      stroke: { color: "#64748B", width: 1.2 }
```

### 复制形状配置

| 类别|内置形状|关键参数 |
|--------|----------------|---------------|
| **Array** | `array1d`, `array2d`, `array3d` | `countX`, `countY`, `countZ`, `gap` |
| **Rack** | `rack` | `params.slots` |

## 参数化节点外观

`appearance` 将部件放入局部坐标系。先定义外壳，再为装饰选择父项和物理边距。节点没有声明尺寸时，装配默认尺寸为 160 × 112 × 48，单位与 `geom.w/d/h` 相同。

```yaml
appearance:
  assembly:
    finish: matte
    label: surface
    accent: '#426B85'
    parts:
      - {id: body, inset: [0, 0, 4], bevel: 3}
      - {id: base, fixed: [0, 0, 4], material: inset, bevel: 1}
      - {id: cap, fixed: [0, 0, 4], align: [0, 0, 1], material: accent, bevel: 1}
```

| 字段|含义 |
| --- | --- |
| `finish` | `matte`（默认）或 `soft`，控制主体和强调色。 |
| `color`, `accent` | 可用 `#RRGGBB` 覆盖材质颜色。 |
| `label` | 默认 `screen`，表面标签选 `surface` 并检查可用面积。 |
| `parts` | 1 至 32 个 ID 唯一的部件，声明顺序不限。 |
| `parent` | 父级局部坐标系。拒绝环、缺失父项和深度超过 16 的嵌套。 |
| `shape`, `sides` | 默认 `box`，也可用 `cylinder` 或 `prism`。棱柱 3 至 12 边，默认 6。 |
| `size` | 三个方向的比例，范围 0 到 1。 |
| `fixed` | 固定物理尺寸。正值优先于对应比例。 |
| `inset` | 父框内 X、Y、Z 三轴的物理边距。 |
| `align` | 剩余空间中的位置，0 为起点，0.5 居中，1 为末端。 |
| `shadow` | 默认启用局部阴影，设为 false 关闭。 |
| `repeat` | 按轴重复 1 至 16 次，保留固定尺寸与最小间距。重复项不能作为父项。 |
| `rotate` | 绕局部 Z 轴旋转 −360 至 360 度，子项继承。 |
| `bevel` | 顶底倒角要小于最窄尺寸的一半。 |
| `material` | `body`（默认）、`accent`、`inset` 或 `metal`。 |

修改尺寸后分别核对顶面文字、侧面细节和端口。外观变更不会替你修改连接的业务含义。
