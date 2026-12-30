---
title: "按任务查找图源片段"
sidebarTitle: "组合示例"
description: "从相对定位到图标、分组、连线和质量验证，按绘图意图选择合适的语法。"
---

先打开[可运行示例](/zh/reference/examples)。以短横线开头的部件片段放在 `parts` 下，`connectors` 与 `parts` 同级，`canvas` 和 `theme` 写在文档根。D2 使用独立文件。优先用相对定位保留修改空间。

## 定位

### 相邻放置

```yaml
- {id: a, shape: rectangle, geom: {w: 100, d: 100, h: 40}}
- {id: b, shape: cylinder,  place: {rightOf: a, gap: 2}, geom: {w: 90, d: 90, h: 36}}
```

### 流水线

```yaml
- {id: ingest,    shape: rectangle, geom: {w: 100, d: 80, h: 30}}
- {id: transform, shape: rectangle, place: {rightOf: ingest},    geom: {w: 100, d: 80, h: 30}}
- {id: sink,      shape: cylinder,  place: {rightOf: transform}, geom: {w: 90, d: 90, h: 36}}
```

### 阶梯

```yaml
- {id: s1, shape: rectangle, geom: {w: 120, d: 120, h: 70}}
- {id: s2, shape: rectangle, place: {rightOf: s1, inFrontOf: s1, gap: 0}, geom: {w: 120, d: 120, h: 70}}
- {id: s3, shape: rectangle, place: {rightOf: s2, inFrontOf: s2, gap: 0}, geom: {w: 120, d: 120, h: 70}}
```

### 网格

```yaml
- id: board
  shape: group
  geom: {h: 20}                       # only thickness; w/d derived
  layout: {mode: grid, cols: 3, gap: 0.5}
  parts:
    - {id: c1, shape: rectangle, geom: {w: 90, d: 90, h: 6}, label: dev}
    - {id: c2, shape: rectangle, geom: {w: 90, d: 90, h: 6}, label: build}
    # … 7 more cells
```

### 堆叠在底板上

```yaml
- {id: bar,   shape: rectangle, geom: {w: 116, d: 116, h: 36}}
- {id: ghost, shape: rectangle, place: {above: bar}, geom: {w: 116, d: 116, h: 114},
   style: {palette: {top: "none", left: "none", right: "none"},
           stroke: {color: "#A5B4FC", width: 1.2, dash: "4 4"}}}
```

### 多层架构

```yaml
parts:
  - {id: edge,    shape: group, offset: {wz: 160}, parts: [ ... ]}   # all L7 nodes share wz 160
  - {id: service, shape: group, offset: {wz: 80},  parts: [ ... ]}   # all service nodes share wz 80
  - {id: data,    shape: group, offset: {wz: 0},   parts: [ ... ]}   # data tier on the ground
connectors:
  - {from: edge.gw, to: service.api, routing: orthogonal}   # cross-tier: shows a riser, intentional
  - {from: service.api, to: service.cache, routing: orthogonal}  # intra-tier: flat L
```

### 环形布局

```yaml
nodes:
  scene:
    shape: composite
    layout: { mode: ring, gap: 2.6 }
    parts:
      - { id: core, ... }        # the hub
      - { id: sat1, ... }        # straight behind the hub
      - { id: sat2, ... }        # …and around, clockwise
```

### 分轴间距

```yaml
- {id: b, place: {rightOf: a, inFrontOf: a, gapX: 3, gapY: 0}}
```

### 微调偏移

```yaml
- {id: b, shape: rectangle, place: {rightOf: a}, offset: {wy: 10}}
```

### 指定绝对坐标

省略 `place`，直接给 `offset` 传入 `wx`、`wy`、`wz`。如果目标是让图中的两个部件保持相邻，优先使用 `place`，这样移动其中一个时另一个能跟随。

## 容器

### 给多个部件加上容器与标题

```yaml
- id: vpc
  shape: group
  label: "AWS VPC"
  layout: {mode: row, gap: 1.5}
  parts:
    - {id: api, shape: rectangle, geom: {w: 120, d: 80, h: 30}, label: API}
    - {id: db,  shape: cylinder,  geom: {w: 100, d: 100, h: 36}, label: DB}
```

### D2 分组

```d2
vpc: AWS VPC {
  api: API
  db: Database { shape: cylinder }
}
```

### 带标题的容器

```yaml
- id: sources
  shape: group
  label: "Sources"
  geom: {h: 70}
  parts:
    - {id: spark,  shape: rectangle, geom: {w: 60, d: 60, h: 8}, icon: "iso://brand/spark"}
    - {id: hadoop, shape: rectangle, place: {rightOf: spark, inFrontOf: spark, gap: 0.5}, geom: {w: 60, d: 60, h: 8}, icon: "iso://brand/hadoop"}
```

### 嵌套容器

```yaml
- id: cluster
  shape: group
  label: Cluster
  layout: {mode: row, gap: 2}
  parts:
    - id: region_a
      shape: group
      label: Region A
      layout: {mode: grid, cols: 2, gap: 1}
      parts:
        - {id: pod_a, shape: rectangle, geom: {w: 100, d: 100, h: 30}}
        - {id: pod_b, shape: rectangle, geom: {w: 100, d: 100, h: 30}}
```

### D2 层级

```d2
cluster: Cluster {
  region_a: Region A {
    pod_a: Pod
  }
}
```

### 复制多个副本

```yaml
- id: pod
  shape: rectangle
  geom: {w: 100, d: 100, h: 36}
  stack: {count: 3, gap: 10}
```

### ELK 自动布局

```bash
isotopo render --layout elk scene.d2 ./out
```

## 标注与连接

### 标注

```yaml
annotations:
  - anchor: pod~2
    side: top
    text: "p95 < 100ms\nrolling update"
    fontSize: 11
```

### 有向边

```yaml
connectors:
  - {from: api, to: db, arrow: triangle, label: "query"}
```

### 正交布线

```yaml
connectors:
  - {from: api, to: db, routing: orthogonal, arrow: triangle}
```

### 异步链路

```yaml
connectors:
  - {from: region_a, to: replica, routing: orthogonal, arrow: triangle,
     stroke: {color: "#FFFFFF", width: 1.2, dash: "3 4"}}
```

### 虚线

```yaml
connectors:
  - {from: a, to: b, stroke: {color: "#1F2937", width: 1, dash: "4 3"}}
```

## 形状与配色

### 数据库与队列

```yaml
- {id: db,    shape: cylinder,    label: "Postgres"}
- {id: queue, shape: queue,       label: "Job Queue"}
- {id: data,  shape: stored_data, label: "Blob"}
```

### 用户

```yaml
- {id: user, shape: person, geom: {w: 30, d: 30, h: 50}}
```

### 云服务

```yaml
- {id: gcp, shape: cloud, label: "GCP"}
```

### 纯文字

```yaml
- {id: title, shape: iso_text, label: "Production Topology"}
```

### 顶面图标

```yaml
- {id: db,    icon: "iso://si/postgresql/336791", ...}  # REAL logo, brand color
- {id: queue, icon: "iso://si/apachekafka", ...}        # real logo, ink
- {id: fn,    icon: "iso://glyph/bolt", shape: rectangle, geom: {w: 84, d: 84, h: 10}}
- {id: cdn,   icon: "iso://glyph/globe/light", ...}     # white, for dark tops
- {id: waf,   icon: "iso://glyph/shield/22D3EE", ...}   # any hex color
```

## 自定义样式

| 外观|高度|用途 |
|---|---|---|
| 薄层 | 4–6 | 基底 |
| 常规 | 30 | 计算或服务节点 |
| 高 | 60–80 | 机架 |
| 主视觉 | 150–220 | 突出主体 |

### 指定配色

```yaml
- id: api
  shape: rectangle
  style:
    palette: {top: "#3B82F6", left: "#1D4ED8", right: "#2563EB"}
    text:    {color: "#FFFFFF", weight: "600"}
```

### 为整张图指定默认样式

```yaml
theme:
  palette: {top: "#FFFFFF", left: "#7E94B5", right: "#A6B7D2"}
  text:    {family: Inter, weight: "600", color: "#1F2937"}
```

### 多个部件复用一种预设

将 `theme` 放在根级。下方 `# parts:` 后的两行要插入目标容器的 `parts` 列表。

```yaml
theme:
  presets:
    tile:
      palette: { top: "#FFFFFF", left: "#E2E4EA", right: "#EEF0F4" }
      effects: { cornerRadius: 12 }

# parts:
- { id: a, shape: rectangle, preset: tile, icon: "iso://glyph/gpu", label: "GPU" }
- { id: b, shape: rectangle, preset: tile, icon: "iso://glyph/lake", label: "Lake" }
```

### 渐变、发光与阴影

```yaml
- id: hero
  shape: rectangle
  geom: {w: 220, d: 220, h: 200}
  style:
    palette:
      topGradient:   {from: "#FFE188", to: "#F59E0B", dir: down}
      leftGradient:  {from: "#F4F4F8", to: "#D8DAE3", dir: down}
      rightGradient: {from: "#FFFFFF", to: "#E8E8EE", dir: down}
    effects:
      cornerRadius: 8
      backglow:   {color: "#FFC857", radius: 80, opacity: 0.55}
      dropShadow: {dx: 0, dy: 14, blur: 22, color: "rgba(245,158,11,0.3)"}
```

### 线框

```yaml
- id: ghost_die
  shape: rectangle
  place: { above: cpu }
  offset: { wz: 26 }
  geom: { w: 86, d: 86, h: 30 }
  style:
    palette: { top: "none", left: "none", right: "none" }
    stroke:  { color: "#7C3AED", width: 1.2, dash: "3 4" }
    effects: { wireframe: true, cornerRadius: 10 }
```

### 颗粒

```yaml
style:
  effects:
    grain: { intensity: 0.45, scale: 0.8 }
```

### 水平排列

```yaml
- id: b
  place: { rightOf: a, behind: a, gapX: 2.2, gapY: 2.45 }
```

## 画布与组合

不需要背景时，省略整个 `canvas`。下列背景设置每次选择一种。

### 等距网格

```yaml
canvas:
  background: "#FAFBFC"
  grid: iso
  gridColor: "#E2E6EE"
  gridStep: 40
```

### 点阵背景

```yaml
canvas: {grid: dots, gridColor: "#CCCCCC"}
canvas: {grid: hatch, gridColor: "#E2E6EE"}
canvas: {grid: solid, background: "#FAFBFC"}
```

### 统计卡片

```yaml
nodes:
  vite_stat:
    shape: composite
    parts:
      - {id: icon,    shape: rectangle, geom: {w: 70, d: 70, h: 20}, label: "VITE"}
      - {id: value,   shape: iso_text,  place: {rightOf: icon, gap: 1.5, align: start}, label: "121m+"}
      - {id: caption, shape: iso_text,  place: {inFrontOf: value, gap: 0.5, align: start}, label: "weekly npm"}
```

### 区域容器

```yaml
- id: region
  shape: group
  label: "us-east-1"
  layout: {mode: row, gap: 1.5}
  style:
    palette: {top: "#EEF1F8", left: "#A6ADCB", right: "#C5CADE"}
  parts: [ ... ]
```

### 工作节点副本

```yaml
- id: worker
  shape: group
  label: "Worker Node"
  layout: {mode: row}
  parts:
    - id: pod
      shape: rectangle
      geom: {w: 100, d: 100, h: 30}
      stack: {count: 3, gap: 10}
```

### 突出核心节点

让主体保持在原点，省略它的 `place`，用相对关系确定周边节点的位置。可参考 [AI 平台图源](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/ai-platform/input.yaml)。

## 验证

### 命令行校验

```bash
isotopo validate scene.yaml
# exit 0 = clean, 2 = warnings only, 3 = errors
```

### 区分错误和警告

未知形状、连接指向不存在的部件、重复 ID、循环或悬空引用、负尺寸、负间距和无效锚点会阻止正常渲染。下表列出仍可生成图纸的警告。颜色对比度只对 `#RRGGBB` 与 `#RGB` 颜色计算。

这些阈值用于找出值得复核的位置。要判断一次编辑有没有引入新问题，对比同一份源文件修改前后的结果。

| 检查|阈值|字段 |
|---|---|---|
| 顶面和标签对比度 | 低于 3.0 | `.style.fill` |
| 填充与背景对比度 | 低于 1.5 | `.style.fill` |
| 容器与子项对比度 | 低于 1.3 | `.style.fill` |
| 截断风险 | 估计宽度超过节点的 95% | `.label` |
| 长标签 | 超过 40 字符 | `.label` |
| 出边数 | 至少 5 条 | `.connectors[N]` |
| 嵌套层级 | 超过 3 | `.parts[id]` |
| 同级占地 | 存在相交 | `.parts[id]` |

### Go 问题差异

```go
before := isotopo.Validate(docBefore)
after  := isotopo.Validate(docAfter)
diff   := isotopo.DiffIssues(before, after)
// diff.Fixed    — issues resolved by the edit
// diff.New      — issues introduced by the edit
// diff.Remained — unchanged issues
```

### Python 问题差异

```python
before_issues = validate(dsl_v1)
for attempt in range(3):
    dsl = llm.fix(dsl, issues)
    after_issues = validate(dsl)
    diff = diff_issues(before_issues, after_issues)
    if not diff["new"] and not diff["remained"]:
        break          # all clean
    before_issues = after_issues
```

## 需要其他绘制方式时

| 需求|可尝试|限制 |
|---|---|---|
| 多边形 | 自定义路径 | 先处理轮廓 |
| 线框 | 使用线框效果 | 检查对比度 |
| 圆柱侧面纹理 | 在顶面使用图案 | 检查支持的表面 |
| 泳道和时序 | 用文字节点分行 | 保留原有交互顺序 |
