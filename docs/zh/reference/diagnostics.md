---
title: "读懂渲染报告与布线诊断"
sidebarTitle: "渲染诊断"
description: "定位文字溢出、连线遮挡、路径冲突和无法核实的几何关系。"
---

先运行 `isotopo render --report scene.yaml out`，把 `report.json` 和同次生成的 `topology.svg` 放在一起检查。修改布局、主题或投影后重新生成两份文件。下文中的距离和面积以对应的投影坐标为准。

## 使用最终渲染结果

| Go 入口 | 读取内容 | 使用场景 |
|---|---|---|
| `RenderScene(doc)` | `SVG`、`Routes`、`ScreenLabels` | 静态预览 |
| `RenderSceneWithInteraction(doc)` | 额外填充 `Model` | 交互画布、命中测试与端口 |
| `RenderSceneWithReport(doc)` | 同次输出和 `RenderReport` | 对照实际输出排查问题 |
| `BuildRenderReport(doc)` | 单独构建报告 | 仅需诊断时使用 |

平面图的交互模型和 SVG 共享已解析的占地、路线和最终标签。等距图的部分表面仍由独立解析器处理。复用只发生在一次请求内，编辑后应重新解析。单独调用 `BuildInteractionModel` 不共享上次调用的结果。

`ScreenLabel` 用 `PartID`、`PartIndex` 指向部件。查看 `Bounds`、`Lines`、`InkBounds` 和字体信息。`shaped-ink` 使用具体字形与 `FontHash`，`estimated-advance` 只估计文字宽度。报告字段为 `screen_labels`，Studio 使用 `screenLabels`。

## 内容是否放得下

`ContentFits(doc)` 返回 `ContentFitObservation`。先按 `Path`、`PartID` 和 `PartIndex` 找到元素，再看 `Fit` 和具体 `Items`。`right` 指向右侧面，`top.cell[n]` 指向顶面单元。

| 结果 | 下一步 |
|---|---|
| `estimated-fit` | 在目标显示宽度复核文字和图标 |
| `estimated-overflow` | 增大表面尺寸、调整字号或缩短文字 |
| `unsupported` | 这个布局或字体缺少度量，需目视检查 |
| `empty` | 核对内容是否为空，检查选择的表面 |

Source Sans Pro 的 400、600、700 字重在支持字符范围内可以测量字形。`text_metrics` 和 `font_hash` 记录依据。手动位置见 `Manual`。`Gaps` 的 `before` 和 `after` 是相邻元素，`kind` 区分 `text:text` 与 `icon:text`。`required`、`actual`、`shortfall` 分别表示要求、实际和不足的间距。`ContentFitIssues` 可把观察值转换为问题列表。

## 把连线映射回图源

`RenderWithRouteInfo` 同时返回绘图结果与路由信息。`World` 和 `World3D` 是世界坐标，`Screen` 是投影坐标。要核对最终画出的线，读取 `Drawing.Points`，先区分折线 `polyline` 和二次曲线 `quadratic`。

### 路径来源

- `Drawing.Provenance` 中 `source` 表示可以回溯。`Source.Segment` 选择裁切前的段。把局部参数 t 换成 `Source.T0 + t * (Source.T1 - Source.T0)`。
- `derived` 表示经过派生，查看 `Ancestors`。`unresolved` 需要检查 `Reason`。投影误差见 `ProjectionError`。
- 对照 `SourceRef`、`TargetRef` 与 `ResolvedSource`、`ResolvedTarget`。`Drawing.Attachments` 的 `Point`、`RouteSegment` 和 `RouteT` 描述可见连接点。

路径存在无法证明每个像素都可见。遮挡、线宽、虚线间隙、图标、文字和滤镜需要另行检查。切勿把裁切后的线段序号直接当成可编辑途经点。

## 连接标签

`SceneResult.ConnectorLabels` 和 `RenderReport.ConnectorLabels` 按 `connector_index` 关联，平行边也要保留原始序号。用 `label.rect` 和 `label.anchor` 查看最终位置。`typography` 记录度量，`placement` 记录范围和结论。

`clear-within-scope` 只保证 `scope` 内的净空。`blocked` 可从 `typography.conflicts` 查到阻挡主体、其他连线、箭头或标签。`part_id` 缺失时使用 `part_index`。`clearance_shortfall` 表示还差的间距。`unsupported` 不能当作已通过。

路由与箭头完成后才放置标签。已安全的位置保持不动，受阻时沿原路径搜索。二次曲线上的标签仍在曲线上。间距目标为 6 个 SVG 单位。若无可行位置，保留原位置并给出 `connector-label-placement`，不会为通过检查而截短文字。先调路由或拉开组件间距，再核对完整图。

## 平面图标题

`PlanLabels` 对应报告的 `plan_labels` 和 Studio 的 `planLabels`。按 `part_index`、`part_id` 关联节点。`lines[].source_line` 保留原行号。对照 `text`、`budget` 与 `overflow`。`within-budget` 表示满足空间预算，`unmeasured` 需要人工核实。`plan-label-fit` 与 `plan-label-placement` 分别指向尺寸和位置问题。

## 平面路径间距

`plan_route_crowding` 与 `EvaluatePlan` 的 `route_crowding` 记录间距。`crossings` 记录交叉，两者计数含义不同。只有 `status: complete` 且 `conflicts` 为空才可确认声明范围内无冲突。

按 `connector_index` 和 `peer_index` 查找两条线。`stroke-stroke`、`stroke-arrow`、`arrow-stroke`、`arrow-arrow` 区分线身与箭头。`area` 是安全区交集面积。共享端点的局部豁免半径为 `12 + (widthA + widthB)/2 + 6`。遇到 `plan-route-clearance-unresolved` 时先核对投影、几何和计算预算。

## 标题避让与局部移动

`placement.offset` 记录移动量。若仍有 `plan-title-blocked`，按 `retained_reason` 处理。

| 保留原因 | 操作 |
|---|---|
| `unmeasured-text` | 换用能测量全部字符的字体 |
| `infeasible-budget` | 扩大可用区域或缩短标题 |
| `no-safe-candidate` | 调整节点间距或改道 |
| `search-budget` | 缩小局部问题，保留人工复核 |

## 自动布线与未解决的标题

标题移动仍不安全时，自动路线可尝试绕行。检查其他标题、连接标签和交叉是否恶化。手工路径体现作者的意图，保留原路径时应修改源文件中的途经点。把新旧报告与两版图一起审阅。

## 等距净空与保守修复

`iso_route_crowding` 在共同投影坐标系内比较可见线段和三角形箭头。每侧扩展 3 个单位。方向余弦绝对值至少 0.98 且连续投影重叠超过 12 个单位时，记录 `parallel-stroke`。普通横向交叉不属于该警告。箭头接触另计。

遮挡顺序会影响可见线段。较早绘制的填充无法遮住后来的描边。半透明累积、主体描边、虚线空隙、文字和效果不在证明范围。无法判定的覆盖、无效几何或达到预算都可得到 `unresolved`。共享端点只在同一实例、已知世界坐标和提交点一致时局部豁免。同一对节点间的平行语义线仍需检查。

计算上限为 512 条路线、每条 512 点、65536 个计数顶点、100 万个裁切工作单位，每对元素每类最多 256 个相交片段。报告中的面积不能当成像素数。修复候选还要检查新引入的交叉，避免把局部重叠转移到远处。

## 协调布线

| 字段|解读 |
| --- | --- |
| `before`, `after` | 完整候选组合的前后评分，优先考虑物理冲突、标签、容量、交叉和重叠，再看路径变化、折点和长度。 |
| `conflicts` | 剩余冲突对，索引沿用源文件。 |
| `corridors` | 需求超过可用容量的走廊及其尺寸、宽度、需求和容量。 |
| `operations`, `budget` | 协调阶段的候选评估和未缓存几何比较次数及预算。 |
| `search_operations`, `search_budget` | 等距走廊搜索的比较次数及预算。 |
| `exhausted` | 是否因确定性工作上限而停止。 |
| `preferences` | 供回放和增量编辑使用的布局偏好，并非手工途经点。 |

若预算耗尽，先判断哪些连接和走廊仍有冲突。重新布置最拥挤的一组节点后再渲染，使用相同投影、宽度和布局状态做比较。
