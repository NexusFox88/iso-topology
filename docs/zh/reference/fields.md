---
title: "图源与动画字段"
sidebarTitle: "字段索引"
description: "核对图源和动画时间轴的字段、必填条件、取值范围与枚举。"
---

点号表示对象层级，`[]` 表示列表项，`*` 表示自定义键。必填条件只应用于当前父对象。横线表示没有列出的范围或枚举。跨字段关系还需运行 `isotopo validate`。

## 图源

[JSON Schema](/agent/schema/dsl.schema.json)

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `annotations` | `object[]` | 否 | — |
| `assets` | `object` | 否 | 按内容寻址的内嵌不透明 GLB，不引用外部文件，不支持纹理、动画或透明材质。 |
| `canvas` | `object` | 否 | 整张图的背景与网格。 |
| `nodes` | `object` | 是 | 节点 ID 到节点的映射。scene 或唯一节点作为拓扑根。 |
| `theme` | `object` | 否 | 全局默认样式，可按形状覆盖。 |

### annotations[]

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `annotations[].anchor` | `string` | 是 | 标注指向的部件 ID。 |
| `annotations[].bg` | `string` | 否 | — |
| `annotations[].border` | `string` | 否 | — |
| `annotations[].color` | `string` | 否 | — |
| `annotations[].distance` | `number` | 否 | — |
| `annotations[].fontSize` | `number` | 否 | — |
| `annotations[].side` | `string` | 否 | `top`, `right`, `bottom`, `left` |
| `annotations[].text` | `string` | 是 | 用 \n 换行。 |

### assets

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `assets.*.data` | `string` | 是 | 长度 ≤ `22369624` |
| `assets.*.format` | `any` | 是 | = `glb` |
| `assets.*.name` | `string` | 否 | — |
| `assets.*.recipe` | `object` | 否 | 可选的创作源。渲染时只读取内嵌 GLB，不执行配方。 |
| `assets.*.recipe.brief` | `string` | 否 | 长度 ≤ `4096` |
| `assets.*.recipe.code` | `string` | 是 | 长度 ≥ `1` · 长度 ≤ `65536` |
| `assets.*.recipe.format` | `any` | 是 | = `node-craft-v1` |
| `assets.*.recipe.runtime_sha256` | `string` | 是 | — |
| `assets.*.sha256` | `string` | 是 | — |

### canvas

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `canvas.background` | `string` | 否 | 纯色背景，使用 CSS 颜色。 |
| `canvas.grid` | `string` | 否 | 背景图案。iso 表示菱形网格。 · `iso`, `dots`, `hatch`, `solid`, `none` |
| `canvas.gridColor` | `string` | 否 | 网格线或点的颜色。 |
| `canvas.gridStep` | `number` | 否 | 网格间距，默认 40 个世界单位。 |
| `canvas.iconMode` | `string` | 否 | face 让服务图标在等距视图中贴面，在俯视图中平铺。 · `""`, `face`, `upright`, `floating` |
| `canvas.routing` | `string` | 否 | 可选的有限轮次拥塞消解。省略时沿用常规布线。 · `""`, `negotiated` |
| `canvas.scopes` | `object[]` | 否 | — |
| `canvas.scopes[].color` | `string` | 否 | — |
| `canvas.scopes[].hidden` | `boolean` | 否 | — |
| `canvas.scopes[].id` | `string` | 是 | — |
| `canvas.scopes[].label` | `string` | 是 | — |
| `canvas.scopes[].members` | `string[]` | 是 | 项数 ≥ `1` |
| `canvas.serviceAssets` | `object` | 否 | 按带版本号的服务引用绑定离线图片。 |

### nodes.appearance

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `nodes.*.appearance` | `object` | 否 | 内嵌模型或原生参数化装配外观，保留节点语义、标签与连接。 |
| `nodes.*.appearance.assembly` | `object` | 否 | — |
| `nodes.*.appearance.assembly.accent` | `string` | 否 | — |
| `nodes.*.appearance.assembly.color` | `string` | 否 | — |
| `nodes.*.appearance.assembly.finish` | `string` | 否 | `matte`, `soft` |
| `nodes.*.appearance.assembly.highlights` | `boolean` | 否 | — |
| `nodes.*.appearance.assembly.label` | `string` | 否 | `screen`, `surface` |
| `nodes.*.appearance.assembly.parts` | `object[]` | 是 | 项数 ≥ `1` · 项数 ≤ `32` |
| `nodes.*.appearance.assembly.parts[].align` | `number[]` | 否 | 项数 ≥ `3` · 项数 ≤ `3` |
| `nodes.*.appearance.assembly.parts[].bevel` | `number` | 否 | ≥ `0` |
| `nodes.*.appearance.assembly.parts[].color` | `string` | 否 | — |
| `nodes.*.appearance.assembly.parts[].fixed` | `number[]` | 否 | 项数 ≥ `3` · 项数 ≤ `3` |
| `nodes.*.appearance.assembly.parts[].id` | `string` | 是 | 长度 ≥ `1` |
| `nodes.*.appearance.assembly.parts[].inset` | `number[]` | 否 | 项数 ≥ `3` · 项数 ≤ `3` |
| `nodes.*.appearance.assembly.parts[].material` | `string` | 否 | `body`, `accent`, `inset`, `metal` |
| `nodes.*.appearance.assembly.parts[].parent` | `string` | 否 | — |
| `nodes.*.appearance.assembly.parts[].repeat` | `object` | 否 | — |
| `nodes.*.appearance.assembly.parts[].repeat.axis` | `string` | 是 | `x`, `y`, `z` |
| `nodes.*.appearance.assembly.parts[].repeat.count` | `integer` | 是 | ≥ `1` · ≤ `16` |
| `nodes.*.appearance.assembly.parts[].repeat.gap` | `number` | 否 | ≥ `0` |
| `nodes.*.appearance.assembly.parts[].rotate` | `number` | 否 | ≥ `-360` · ≤ `360` |
| `nodes.*.appearance.assembly.parts[].shape` | `string` | 否 | `box`, `cylinder`, `prism` |
| `nodes.*.appearance.assembly.parts[].sides` | `integer` | 否 | ≥ `3` · ≤ `12` |
| `nodes.*.appearance.assembly.parts[].size` | `number[]` | 否 | 项数 ≥ `3` · 项数 ≤ `3` |
| `nodes.*.appearance.assembly.shadow` | `boolean` | 否 | — |
| `nodes.*.appearance.asset` | `string` | 否 | — |
| `nodes.*.appearance.(1).asset` | `any` | 是 | — |
| `nodes.*.appearance.(2).asset` | `any` | 否 | = `` |

### nodes.connectors

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `nodes.*.connectors` | `object[]` | 否 | 部件间的有向连接，仅用于 composite。 |
| `nodes.*.connectors[].arrow` | `string` | 否 | `none`, `triangle` |
| `nodes.*.connectors[].from` | `string` | 是 | 起点部件 ID，可用 id.anchor 指定锚点。 |
| `nodes.*.connectors[].label` | `string` | 否 | — |
| `nodes.*.connectors[].labelBg` | `string` | 否 | — |
| `nodes.*.connectors[].labelColor` | `string` | 否 | — |
| `nodes.*.connectors[].labelFontFamily` | `string` | 否 | Source Sans Pro 支持内嵌字体、多行度量与沿线放置。 |
| `nodes.*.connectors[].labelFontSize` | `number` | 否 | 等距视图默认 13，俯视图默认 10。 |
| `nodes.*.connectors[].labelFontWeight` | `string` | 否 | 默认 600。支持 400、600、700 及 normal、bold 别名。 |
| `nodes.*.connectors[].planWaypoints` | `object[]` | 否 | 仅俯视图使用的正交路径内部 XY 拐点。删除后恢复共用路径。 · 项数 ≤ `512` |
| `nodes.*.connectors[].planWaypoints[].wx` | `number` | 否 | — |
| `nodes.*.connectors[].planWaypoints[].wy` | `number` | 否 | — |
| `nodes.*.connectors[].planWaypoints[].wz` | `number` | 否 | — |
| `nodes.*.connectors[].routing` | `string` | 否 | orthogonal 沿等距网格转弯，bezier 使用二次曲线。 · `straight`, `orthogonal`, `orthogonal2`, `bezier` |
| `nodes.*.connectors[].stroke` | `object` | 否 | — |
| `nodes.*.connectors[].stroke.color` | `string` | 否 | — |
| `nodes.*.connectors[].stroke.dash` | `string` | 否 | 使用 SVG stroke-dasharray 语法，例如 4 3。 |
| `nodes.*.connectors[].stroke.width` | `number` | 否 | — |
| `nodes.*.connectors[].to` | `string` | 是 | 终点部件 ID，锚点写法同起点。 |
| `nodes.*.connectors[].waypoints3d` | `object[]` | 否 | orthogonal 或 orthogonal2 的显式 XYZ 拐点。缺失坐标按绝对零点处理。 · 项数 ≤ `512` |
| `nodes.*.connectors[].waypoints3d[].wx` | `number` | 否 | — |
| `nodes.*.connectors[].waypoints3d[].wy` | `number` | 否 | — |
| `nodes.*.connectors[].waypoints3d[].wz` | `number` | 否 | — |

### nodes.content

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `nodes.*.content` | `object` | 否 | 盒状部件的结构化内容。标题替代顶面标签，行位于右侧，单元格构成顶面网格。 |
| `nodes.*.content.cellColors` | `string[][]` | 否 | — |
| `nodes.*.content.cells` | `string[][]` | 否 | — |
| `nodes.*.content.header` | `string` | 否 | — |
| `nodes.*.content.layout` | `string` | 否 | `faces`, `panel` |
| `nodes.*.content.rowColors` | `string[]` | 否 | — |
| `nodes.*.content.rows` | `string[]` | 否 | — |

### nodes.geom

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `nodes.*.geom` | `object` | 否 | — |
| `nodes.*.geom.d` | `number` | 否 | 世界坐标 Y 轴深度。 |
| `nodes.*.geom.h` | `number` | 否 | 世界坐标 Z 轴挤出高度。 |
| `nodes.*.geom.sides` | `integer` | 否 | 多边形边数，仅用于 polygon。 |
| `nodes.*.geom.w` | `number` | 否 | 世界坐标 X 轴宽度。 |

### nodes.gridStep

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `nodes.*.gridStep` | `number` | 否 | 网格定位的步长，也是 layout 和 place 的单元尺寸。 |

### nodes.icon

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `nodes.*.icon` | `string` | 否 | — |

### nodes.label

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `nodes.*.label` | `string` | 否 | — |

### nodes.layout

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `nodes.*.layout` | `object` | 否 | 沿地面轴自动排列子部件。分组尺寸可由内容决定。 |
| `nodes.*.layout.align` | `string` | 否 | 每条轨道垂直于排列方向的对齐方式，默认居中。 · `start`, `center`, `end` |
| `nodes.*.layout.cols` | `integer` | 否 | 仅用于网格布局。默认为子项数平方根向上取整。 |
| `nodes.*.layout.engine` | `string` | 否 | 仅根场景的 auto 模式可选择内嵌 ELK 或 dagre 引擎。 · `elk`, `dagre` |
| `nodes.*.layout.gap` | `number` | 否 | 子项间距，默认 1 格。 |
| `nodes.*.layout.mode` | `string` | 是 | row 沿正 X，column 沿正 Y，grid 逐行换行，ring 将首项放在圆心，auto 自动布局。 · `row`, `column`, `grid`, `ring`, `auto` |
| `nodes.*.layout.padding` | `number` | 否 | 容器内边距，单位为格，默认沿用 gap。 |

### nodes.parts

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `nodes.*.parts` | `object[]` | 否 | 子部件，仅在 composite 或 group 下生效。 |
| `nodes.*.parts[].appearance` | `object` | 否 | 内嵌模型或原生参数化装配外观，保留节点语义、标签与连接。 |
| `nodes.*.parts[].appearance.assembly` | `object` | 否 | — |
| `nodes.*.parts[].appearance.assembly.accent` | `string` | 否 | — |
| `nodes.*.parts[].appearance.assembly.color` | `string` | 否 | — |
| `nodes.*.parts[].appearance.assembly.finish` | `string` | 否 | `matte`, `soft` |
| `nodes.*.parts[].appearance.assembly.highlights` | `boolean` | 否 | — |
| `nodes.*.parts[].appearance.assembly.label` | `string` | 否 | `screen`, `surface` |
| `nodes.*.parts[].appearance.assembly.parts` | `object[]` | 是 | 项数 ≥ `1` · 项数 ≤ `32` |
| `nodes.*.parts[].appearance.assembly.parts[].align` | `number[]` | 否 | 项数 ≥ `3` · 项数 ≤ `3` |
| `nodes.*.parts[].appearance.assembly.parts[].bevel` | `number` | 否 | ≥ `0` |
| `nodes.*.parts[].appearance.assembly.parts[].color` | `string` | 否 | — |
| `nodes.*.parts[].appearance.assembly.parts[].fixed` | `number[]` | 否 | 项数 ≥ `3` · 项数 ≤ `3` |
| `nodes.*.parts[].appearance.assembly.parts[].id` | `string` | 是 | 长度 ≥ `1` |
| `nodes.*.parts[].appearance.assembly.parts[].inset` | `number[]` | 否 | 项数 ≥ `3` · 项数 ≤ `3` |
| `nodes.*.parts[].appearance.assembly.parts[].material` | `string` | 否 | `body`, `accent`, `inset`, `metal` |
| `nodes.*.parts[].appearance.assembly.parts[].parent` | `string` | 否 | — |
| `nodes.*.parts[].appearance.assembly.parts[].repeat` | `object` | 否 | — |
| `nodes.*.parts[].appearance.assembly.parts[].repeat.axis` | `string` | 是 | `x`, `y`, `z` |
| `nodes.*.parts[].appearance.assembly.parts[].repeat.count` | `integer` | 是 | ≥ `1` · ≤ `16` |
| `nodes.*.parts[].appearance.assembly.parts[].repeat.gap` | `number` | 否 | ≥ `0` |
| `nodes.*.parts[].appearance.assembly.parts[].rotate` | `number` | 否 | ≥ `-360` · ≤ `360` |
| `nodes.*.parts[].appearance.assembly.parts[].shape` | `string` | 否 | `box`, `cylinder`, `prism` |
| `nodes.*.parts[].appearance.assembly.parts[].sides` | `integer` | 否 | ≥ `3` · ≤ `12` |
| `nodes.*.parts[].appearance.assembly.parts[].size` | `number[]` | 否 | 项数 ≥ `3` · 项数 ≤ `3` |
| `nodes.*.parts[].appearance.assembly.shadow` | `boolean` | 否 | — |
| `nodes.*.parts[].appearance.asset` | `string` | 否 | — |
| `nodes.*.parts[].appearance.(1).asset` | `any` | 是 | — |
| `nodes.*.parts[].appearance.(2).asset` | `any` | 否 | = `` |
| `nodes.*.parts[].content` | `object` | 否 | 盒状部件的结构化内容。标题替代顶面标签，行位于右侧，单元格构成顶面网格。 |
| `nodes.*.parts[].content.cellColors` | `string[][]` | 否 | — |
| `nodes.*.parts[].content.cells` | `string[][]` | 否 | — |
| `nodes.*.parts[].content.header` | `string` | 否 | — |
| `nodes.*.parts[].content.layout` | `string` | 否 | `faces`, `panel` |
| `nodes.*.parts[].content.rowColors` | `string[]` | 否 | — |
| `nodes.*.parts[].content.rows` | `string[]` | 否 | — |
| `nodes.*.parts[].geom` | `object` | 否 | — |
| `nodes.*.parts[].geom.d` | `number` | 否 | 世界坐标 Y 轴深度。 |
| `nodes.*.parts[].geom.h` | `number` | 否 | 世界坐标 Z 轴挤出高度。 |
| `nodes.*.parts[].geom.sides` | `integer` | 否 | 多边形边数，仅用于 polygon。 |
| `nodes.*.parts[].geom.w` | `number` | 否 | 世界坐标 X 轴宽度。 |
| `nodes.*.parts[].icon` | `string` | 否 | — |
| `nodes.*.parts[].id` | `string` | 否 | 供连接和标注引用的稳定 ID。 |
| `nodes.*.parts[].label` | `string` | 否 | — |
| `nodes.*.parts[].layout` | `object` | 否 | 沿地面轴自动排列子部件。分组尺寸可由内容决定。 |
| `nodes.*.parts[].layout.align` | `string` | 否 | 每条轨道垂直于排列方向的对齐方式，默认居中。 · `start`, `center`, `end` |
| `nodes.*.parts[].layout.cols` | `integer` | 否 | 仅用于网格布局。默认为子项数平方根向上取整。 |
| `nodes.*.parts[].layout.engine` | `string` | 否 | 仅根场景的 auto 模式可选择内嵌 ELK 或 dagre 引擎。 · `elk`, `dagre` |
| `nodes.*.parts[].layout.gap` | `number` | 否 | 子项间距，默认 1 格。 |
| `nodes.*.parts[].layout.mode` | `string` | 是 | row 沿正 X，column 沿正 Y，grid 逐行换行，ring 将首项放在圆心，auto 自动布局。 · `row`, `column`, `grid`, `ring`, `auto` |
| `nodes.*.parts[].layout.padding` | `number` | 否 | 容器内边距，单位为格，默认沿用 gap。 |
| `nodes.*.parts[].offset` | `object` | 否 | — |
| `nodes.*.parts[].offset.wx` | `number` | 否 | — |
| `nodes.*.parts[].offset.wy` | `number` | 否 | — |
| `nodes.*.parts[].offset.wz` | `number` | 否 | — |
| `nodes.*.parts[].parts` | `any[]` | 否 | 嵌套部件，仅在 group 下生效。 |
| `nodes.*.parts[].place` | `object` | 否 | 相对同级部件定位，优先于 offset。左右约束 X，前后约束 Y。 |
| `nodes.*.parts[].place.above` | `string` | 否 | 紧贴指定同级部件顶面，未约束的水平轴默认居中。 |
| `nodes.*.parts[].place.align` | `string` | 否 | 未受约束轴上的对齐方式，默认居中。 · `start`, `center`, `end` |
| `nodes.*.parts[].place.behind` | `string` | 否 | 位于同级部件的负 Y 侧，与 inFrontOf 互斥。 |
| `nodes.*.parts[].place.gap` | `number` | 否 | 与同级部件轮廓的间距，默认 1 格。每格为 gridStep，默认 40 个世界单位。 |
| `nodes.*.parts[].place.gapX` | `number` | 否 | 仅覆盖 X 方向间距。 |
| `nodes.*.parts[].place.gapY` | `number` | 否 | 仅覆盖 Y 方向间距。 |
| `nodes.*.parts[].place.inFrontOf` | `string` | 否 | 位于同级部件的正 Y 侧，朝向观察者。 |
| `nodes.*.parts[].place.leftOf` | `string` | 否 | 位于同级部件的负 X 侧，与 rightOf 互斥。 |
| `nodes.*.parts[].place.rightOf` | `string` | 否 | 位于同级部件的正 X 侧。 |
| `nodes.*.parts[].position` | `object` | 否 | — |
| `nodes.*.parts[].position.i` | `integer` | 否 | — |
| `nodes.*.parts[].position.j` | `integer` | 否 | — |
| `nodes.*.parts[].preset` | `string` | 否 | 引用 theme.presets 中的名称，部件自身样式优先。 |
| `nodes.*.parts[].shape` | `string` | 是 | `array1d`, `array2d`, `array3d`, `boundary`, `c4-person`, `c4_person`, `callout`, `circle`, `class`, `cloud`, `code`, `composite`, `custom_path`, `cylinder`, `document`, `group`, `hexagon`, `hexprism`, `hierarchy`, `image`, `iso_text`, `octprism`, `oval`, `package`, `page`, `person`, `queue`, `rack`, `rectangle`, `sequence-diagram`, `sequence_diagram`, `sql-table`, `sql_table`, `square`, `step`, `stored-data`, `stored_data`, `text`, `triprism`, `wedge` |
| `nodes.*.parts[].stack` | `object` | 否 | — |
| `nodes.*.parts[].stack.count` | `integer` | 是 | 总层数。 · ≥ `1` |
| `nodes.*.parts[].stack.gap` | `number` | 否 | 层间 Z 轴步长，默认为部件高度加 4。 |
| `nodes.*.parts[].style` | `object` | 否 | 包含调色板、描边、文字、效果和面样式的样式块。 |
| `nodes.*.parts[].style.effects` | `object` | 否 | — |
| `nodes.*.parts[].style.faces` | `object` | 否 | — |
| `nodes.*.parts[].style.faces.*.details` | `object[]` | 否 | — |
| `nodes.*.parts[].style.faces.*.details[].count` | `integer` | 否 | ≥ `0` · ≤ `32` |
| `nodes.*.parts[].style.faces.*.details[].fill` | `string` | 否 | — |
| `nodes.*.parts[].style.faces.*.details[].h` | `number` | 是 | ≤ `1` |
| `nodes.*.parts[].style.faces.*.details[].kind` | `string` | 是 | `inset`, `divider`, `slots`, `indicator` |
| `nodes.*.parts[].style.faces.*.details[].minSpacing` | `number` | 否 | 仅用于插槽。减少装饰数量以保持面内间距，最少一个插槽。 · ≥ `0` |
| `nodes.*.parts[].style.faces.*.details[].radius` | `number` | 否 | ≥ `0` · ≤ `0.5` |
| `nodes.*.parts[].style.faces.*.details[].radiusLimit` | `number` | 否 | 可选半径上限，使用面的局部世界单位。 · ≥ `0` |
| `nodes.*.parts[].style.faces.*.details[].stroke` | `string` | 否 | — |
| `nodes.*.parts[].style.faces.*.details[].strokeWidth` | `number` | 否 | ≥ `0` |
| `nodes.*.parts[].style.faces.*.details[].w` | `number` | 是 | ≤ `1` |
| `nodes.*.parts[].style.faces.*.details[].x` | `number` | 否 | ≥ `0` · ≤ `1` |
| `nodes.*.parts[].style.faces.*.details[].y` | `number` | 否 | ≥ `0` · ≤ `1` |
| `nodes.*.parts[].style.faces.*.fill` | `object` | 否 | — |
| `nodes.*.parts[].style.faces.*.strokes` | `object[]` | 否 | — |
| `nodes.*.parts[].style.palette` | `object` | 否 | — |
| `nodes.*.parts[].style.stroke` | `object` | 否 | — |
| `nodes.*.parts[].style.text` | `object` | 否 | — |

### nodes.preset

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `nodes.*.preset` | `string` | 否 | 引用 theme.presets 中的名称，节点自身样式优先。 |

### nodes.shape

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `nodes.*.shape` | `string` | 是 | 能力清单中的形状名称。 · `array1d`, `array2d`, `array3d`, `boundary`, `c4-person`, `c4_person`, `callout`, `circle`, `class`, `cloud`, `code`, `composite`, `custom_path`, `cylinder`, `document`, `group`, `hexagon`, `hexprism`, `hierarchy`, `image`, `iso_text`, `octprism`, `oval`, `package`, `page`, `person`, `queue`, `rack`, `rectangle`, `sequence-diagram`, `sequence_diagram`, `sql-table`, `sql_table`, `square`, `step`, `stored-data`, `stored_data`, `text`, `triprism`, `wedge` |

### nodes.style

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `nodes.*.style` | `object` | 否 | 包含调色板、描边、文字、效果和面样式的样式块。 |
| `nodes.*.style.effects` | `object` | 否 | — |
| `nodes.*.style.faces` | `object` | 否 | — |
| `nodes.*.style.faces.*.details` | `object[]` | 否 | — |
| `nodes.*.style.faces.*.details[].count` | `integer` | 否 | ≥ `0` · ≤ `32` |
| `nodes.*.style.faces.*.details[].fill` | `string` | 否 | — |
| `nodes.*.style.faces.*.details[].h` | `number` | 是 | ≤ `1` |
| `nodes.*.style.faces.*.details[].kind` | `string` | 是 | `inset`, `divider`, `slots`, `indicator` |
| `nodes.*.style.faces.*.details[].minSpacing` | `number` | 否 | 仅用于插槽。减少装饰数量以保持面内间距，最少一个插槽。 · ≥ `0` |
| `nodes.*.style.faces.*.details[].radius` | `number` | 否 | ≥ `0` · ≤ `0.5` |
| `nodes.*.style.faces.*.details[].radiusLimit` | `number` | 否 | 可选半径上限，使用面的局部世界单位。 · ≥ `0` |
| `nodes.*.style.faces.*.details[].stroke` | `string` | 否 | — |
| `nodes.*.style.faces.*.details[].strokeWidth` | `number` | 否 | ≥ `0` |
| `nodes.*.style.faces.*.details[].w` | `number` | 是 | ≤ `1` |
| `nodes.*.style.faces.*.details[].x` | `number` | 否 | ≥ `0` · ≤ `1` |
| `nodes.*.style.faces.*.details[].y` | `number` | 否 | ≥ `0` · ≤ `1` |
| `nodes.*.style.faces.*.fill` | `object` | 否 | — |
| `nodes.*.style.faces.*.strokes` | `object[]` | 否 | — |
| `nodes.*.style.palette` | `object` | 否 | — |
| `nodes.*.style.stroke` | `object` | 否 | — |
| `nodes.*.style.text` | `object` | 否 | — |

### theme

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `theme.effects` | `object` | 否 | 投影、背光与图案等视觉效果。 |
| `theme.palette` | `object` | 否 | 顶面、左面和右面填充。对应的渐变字段可指定起色、终色和方向。 |
| `theme.presets` | `object` | 否 | 命名样式预设，优先级介于形状默认值与部件显式样式之间。 |
| `theme.roleGeoms` | `object` | 否 | — |
| `theme.roles` | `object` | 否 | — |
| `theme.shapeGeoms` | `object` | 否 | 按准确形状名指定几何默认值，显式几何与角色尺寸优先，容器仍按内容定尺寸。 |
| `theme.shapes` | `object` | 否 | 按形状名覆盖样式，例如 rectangle 或 cylinder。 |
| `theme.stroke` | `object` | 否 | 轮廓描边。 |
| `theme.text` | `object` | 否 | 标签排版。 |
| `theme.use` | `string` | 否 | 内置主题，显式设置优先。 · `clean-light`, `clickhouse-dark`, `handdrawn-paper`, `navy-glass`, `technical` |

### theme.effects

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `theme.effects.backglow` | `any` | 否 | 详见主题参考。 |
| `theme.effects.cornerRadius` | `any` | 否 | 详见主题参考。 |
| `theme.effects.dropShadow` | `any` | 否 | 详见主题参考。 |
| `theme.effects.faceSplit` | `any` | 否 | 详见主题参考。 |
| `theme.effects.grain` | `any` | 否 | 详见主题参考。 |
| `theme.effects.margin` | `any` | 否 | 详见主题参考。 |
| `theme.effects.opacity` | `any` | 否 | 详见主题参考。 |
| `theme.effects.pattern` | `any` | 否 | 详见主题参考。 |
| `theme.effects.wireframe` | `any` | 否 | 详见主题参考。 |

### theme.palette

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `theme.palette.left` | `any` | 否 | 详见主题参考。 |
| `theme.palette.leftGradient` | `any` | 否 | 详见主题参考。 |
| `theme.palette.right` | `any` | 否 | 详见主题参考。 |
| `theme.palette.rightGradient` | `any` | 否 | 详见主题参考。 |
| `theme.palette.top` | `any` | 否 | 详见主题参考。 |
| `theme.palette.topGradient` | `any` | 否 | 详见主题参考。 |

### theme.presets

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `theme.presets.*.effects` | `object` | 否 | — |
| `theme.presets.*.faces` | `object` | 否 | — |
| `theme.presets.*.faces.*.details` | `object[]` | 否 | — |
| `theme.presets.*.faces.*.details[].count` | `integer` | 否 | ≥ `0` · ≤ `32` |
| `theme.presets.*.faces.*.details[].fill` | `string` | 否 | — |
| `theme.presets.*.faces.*.details[].h` | `number` | 是 | ≤ `1` |
| `theme.presets.*.faces.*.details[].kind` | `string` | 是 | `inset`, `divider`, `slots`, `indicator` |
| `theme.presets.*.faces.*.details[].minSpacing` | `number` | 否 | 仅用于插槽。减少装饰数量以保持面内间距，最少一个插槽。 · ≥ `0` |
| `theme.presets.*.faces.*.details[].radius` | `number` | 否 | ≥ `0` · ≤ `0.5` |
| `theme.presets.*.faces.*.details[].radiusLimit` | `number` | 否 | 可选半径上限，使用面的局部世界单位。 · ≥ `0` |
| `theme.presets.*.faces.*.details[].stroke` | `string` | 否 | — |
| `theme.presets.*.faces.*.details[].strokeWidth` | `number` | 否 | ≥ `0` |
| `theme.presets.*.faces.*.details[].w` | `number` | 是 | ≤ `1` |
| `theme.presets.*.faces.*.details[].x` | `number` | 否 | ≥ `0` · ≤ `1` |
| `theme.presets.*.faces.*.details[].y` | `number` | 否 | ≥ `0` · ≤ `1` |
| `theme.presets.*.faces.*.fill` | `object` | 否 | — |
| `theme.presets.*.faces.*.strokes` | `object[]` | 否 | — |
| `theme.presets.*.palette` | `object` | 否 | — |
| `theme.presets.*.stroke` | `object` | 否 | — |
| `theme.presets.*.text` | `object` | 否 | — |

### theme.roleGeoms

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `theme.roleGeoms.*.d` | `number` | 否 | 世界坐标 Y 轴深度。 |
| `theme.roleGeoms.*.h` | `number` | 否 | 世界坐标 Z 轴挤出高度。 |
| `theme.roleGeoms.*.sides` | `integer` | 否 | 多边形边数，仅用于 polygon。 |
| `theme.roleGeoms.*.w` | `number` | 否 | 世界坐标 X 轴宽度。 |

### theme.roles

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `theme.roles.*.effects` | `object` | 否 | — |
| `theme.roles.*.faces` | `object` | 否 | — |
| `theme.roles.*.faces.*.details` | `object[]` | 否 | — |
| `theme.roles.*.faces.*.details[].count` | `integer` | 否 | ≥ `0` · ≤ `32` |
| `theme.roles.*.faces.*.details[].fill` | `string` | 否 | — |
| `theme.roles.*.faces.*.details[].h` | `number` | 是 | ≤ `1` |
| `theme.roles.*.faces.*.details[].kind` | `string` | 是 | `inset`, `divider`, `slots`, `indicator` |
| `theme.roles.*.faces.*.details[].minSpacing` | `number` | 否 | 仅用于插槽。减少装饰数量以保持面内间距，最少一个插槽。 · ≥ `0` |
| `theme.roles.*.faces.*.details[].radius` | `number` | 否 | ≥ `0` · ≤ `0.5` |
| `theme.roles.*.faces.*.details[].radiusLimit` | `number` | 否 | 可选半径上限，使用面的局部世界单位。 · ≥ `0` |
| `theme.roles.*.faces.*.details[].stroke` | `string` | 否 | — |
| `theme.roles.*.faces.*.details[].strokeWidth` | `number` | 否 | ≥ `0` |
| `theme.roles.*.faces.*.details[].w` | `number` | 是 | ≤ `1` |
| `theme.roles.*.faces.*.details[].x` | `number` | 否 | ≥ `0` · ≤ `1` |
| `theme.roles.*.faces.*.details[].y` | `number` | 否 | ≥ `0` · ≤ `1` |
| `theme.roles.*.faces.*.fill` | `object` | 否 | — |
| `theme.roles.*.faces.*.strokes` | `object[]` | 否 | — |
| `theme.roles.*.palette` | `object` | 否 | — |
| `theme.roles.*.stroke` | `object` | 否 | — |
| `theme.roles.*.text` | `object` | 否 | — |

### theme.shapeGeoms

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `theme.shapeGeoms.*.d` | `number` | 否 | 世界坐标 Y 轴深度。 |
| `theme.shapeGeoms.*.h` | `number` | 否 | 世界坐标 Z 轴挤出高度。 |
| `theme.shapeGeoms.*.sides` | `integer` | 否 | 多边形边数，仅用于 polygon。 |
| `theme.shapeGeoms.*.w` | `number` | 否 | 世界坐标 X 轴宽度。 |

### theme.shapes

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `theme.shapes.*.effects` | `object` | 否 | — |
| `theme.shapes.*.faces` | `object` | 否 | — |
| `theme.shapes.*.faces.*.details` | `object[]` | 否 | — |
| `theme.shapes.*.faces.*.details[].count` | `integer` | 否 | ≥ `0` · ≤ `32` |
| `theme.shapes.*.faces.*.details[].fill` | `string` | 否 | — |
| `theme.shapes.*.faces.*.details[].h` | `number` | 是 | ≤ `1` |
| `theme.shapes.*.faces.*.details[].kind` | `string` | 是 | `inset`, `divider`, `slots`, `indicator` |
| `theme.shapes.*.faces.*.details[].minSpacing` | `number` | 否 | 仅用于插槽。减少装饰数量以保持面内间距，最少一个插槽。 · ≥ `0` |
| `theme.shapes.*.faces.*.details[].radius` | `number` | 否 | ≥ `0` · ≤ `0.5` |
| `theme.shapes.*.faces.*.details[].radiusLimit` | `number` | 否 | 可选半径上限，使用面的局部世界单位。 · ≥ `0` |
| `theme.shapes.*.faces.*.details[].stroke` | `string` | 否 | — |
| `theme.shapes.*.faces.*.details[].strokeWidth` | `number` | 否 | ≥ `0` |
| `theme.shapes.*.faces.*.details[].w` | `number` | 是 | ≤ `1` |
| `theme.shapes.*.faces.*.details[].x` | `number` | 否 | ≥ `0` · ≤ `1` |
| `theme.shapes.*.faces.*.details[].y` | `number` | 否 | ≥ `0` · ≤ `1` |
| `theme.shapes.*.faces.*.fill` | `object` | 否 | — |
| `theme.shapes.*.faces.*.strokes` | `object[]` | 否 | — |
| `theme.shapes.*.palette` | `object` | 否 | — |
| `theme.shapes.*.stroke` | `object` | 否 | — |
| `theme.shapes.*.text` | `object` | 否 | — |

### theme.stroke

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `theme.stroke.color` | `any` | 否 | 详见主题参考。 |
| `theme.stroke.dash` | `any` | 否 | 详见主题参考。 |
| `theme.stroke.width` | `any` | 否 | 详见主题参考。 |

### theme.text

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `theme.text.boxBg` | `any` | 否 | 详见主题参考。 |
| `theme.text.boxBorder` | `any` | 否 | 详见主题参考。 |
| `theme.text.color` | `any` | 否 | 详见主题参考。 |
| `theme.text.family` | `any` | 否 | 详见主题参考。 |
| `theme.text.orient` | `any` | 否 | 详见主题参考。 |
| `theme.text.size` | `any` | 否 | 详见主题参考。 |
| `theme.text.weight` | `any` | 否 | 详见主题参考。 |

## 动画

[JSON Schema](/agent/schema/motion.schema.json)

使用 `pulse`, `progress`, `level`, `stack`, `sweep`, `state`, `lift`, `build`, `focus` 时，每步必填 `node` 和 `duration_ms`，不能传 `from`、`to` 或 `speed`。其余效果每步必填 `from` 与 `to`，不能传 `node`，`duration_ms` 与 `speed` 必须二选一。表中仅列对象内无条件必填项。

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `scenes` | `scene[]` | 是 | 项数 ≥ `1` · 项数 ≤ `16` |
| `version` | `integer` | 是 | = `1` |

### scene

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `duration_ms` | `integer` | 是 | ≥ `200` · ≤ `120000` |
| `id` | `string` | 是 | — |
| `projection` | `string` | 否 | `iso`, `top` |
| `repeat` | `integer` | 否 | ≥ `-1` · ≤ `100` |
| `summary` | `string` | 是 | 长度 ≥ `1` · 长度 ≤ `240` |
| `title` | `string` | 是 | 长度 ≥ `1` · 长度 ≤ `240` |
| `tracks` | `track[]` | 是 | 项数 ≥ `1` · 项数 ≤ `32` |

### step

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `caption` | `string` | 是 | 长度 ≥ `1` · 长度 ≤ `240` |
| `chapter` | `string` | 否 | 长度 ≥ `1` · 长度 ≤ `240` |
| `color` | `string` | 否 | — |
| `duration_ms` | `integer` | 否 | ≥ `1` · ≤ `120000` |
| `face` | `string` | 否 | `top`, `left`, `right` |
| `from` | `string` | 否 | 长度 ≥ `1` |
| `from_pct` | `integer` | 否 | ≥ `0` · ≤ `100` |
| `hold_ms` | `integer` | 否 | ≥ `0` · ≤ `120000` |
| `lift` | `integer` | 否 | ≥ `0` · ≤ `800` |
| `node` | `string` | 否 | 长度 ≥ `1` |
| `result` | `string` | 否 | `ok`, `retry`, `failed` |
| `speed` | `integer` | 否 | ≥ `1` · ≤ `5000` |
| `state` | `string` | 否 | `waiting`, `degraded`, `failed`, `recovered`, `unknown`, `ready`, `draining` |
| `to` | `string` | 否 | 长度 ≥ `1` |
| `to_pct` | `integer` | 否 | ≥ `0` · ≤ `100` |

### track

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `batch` | `integer` | 否 | ≥ `1` · ≤ `12` |
| `color` | `string` | 否 | — |
| `effect` | `string` | 是 | `dot`, `ring`, `diamond`, `cube`, `trace`, `dashes`, `pulse`, `progress`, `level`, `stack`, `sweep`, `state`, `lift`, `build`, `focus` |
| `id` | `string` | 是 | — |
| `size` | `integer` | 否 | ≥ `4` · ≤ `48` |
| `spacing_ms` | `integer` | 否 | ≥ `1` · ≤ `10000` |
| `start_ms` | `integer` | 否 | ≥ `0` · ≤ `119999` |
| `steps` | `step[]` | 是 | 项数 ≥ `1` · 项数 ≤ `128` |
| `tail_ms` | `integer` | 否 | ≥ `0` · ≤ `500` |
| `timeout_ms` | `integer` | 否 | ≥ `1` · ≤ `120000` |
| `wait_for` | `string[]` | 否 | 项数 ≤ `31` |
