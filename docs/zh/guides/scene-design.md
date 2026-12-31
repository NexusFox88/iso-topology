---
title: "怎样让一张架构图在下一次修改后仍然清楚"
sidebarTitle: "场景设计"
description: "从读者的任务出发，选择投影、比例、信息面板和节点家族，用一次真实改动检验布局。"
---

先用稳定 ID 写下组件、分组和关系，运行 `isotopo design default-design.yaml out`，或调用 `iso_design`。下图没有手写坐标、尺寸或主题。第一轮先看设计器如何根据内容测量尺寸并选择布线。

![三节点默认布局](/assets/default-design.svg)

[完整图](/assets/default-design.svg) · [下载图源](/assets/default-design.yaml)

## 给视觉元素分配明确的含义

**轮廓区分类别。** 用浅矩形表达服务、圆柱表达存储。需要强调网关或算力时，可以选棱柱或机架。同类节点保持接近的比例，让内容测量决定具体尺寸。

**表面表达结构。** 让顶面和侧面的明暗保持同一光照方向。需要展示插槽、分层或端口时再增加细节。避免让装饰线条和真实连线混淆。

**文字优先。** 短标题、几行接口或一张小表可以放在部件里。完整查询和长解释放在正文里。只有需要说明故障、变更或审阅重点时才特别强调某个节点。

## 先选最终阅读宽度

用 `--purpose overview` 生成 960 像素总览，用 `explanation` 在 1280 像素下说明路径，用 `deployment` 在 1600 像素下检查部署。`--width` 可以覆盖默认值。Studio 和[本地浏览器编辑器](/zh/guides/local-browser-build)都可以选择用途。切换用途后检查布局，不要删掉真实存在的连接来适应版面。

## 把图交给下一位维护者

[用可编辑工程练习一次评审](/zh/guides/share-a-diagram)。沿着测试结果找到调用者，再切到平面图核对同一条线。

如果工程使用自动布局，可以按读者实际看到的宽度排一版等距图。

```sh
isotopo design --readable --width 960 architecture.yaml preview
isotopo serve preview/project.isotopo.json
```

在 Studio 里顺着几条关键路径检查箭头和标签。保存工程，点开文件名菜单，选择「检查并导出版本」。导出目录就在工程旁边，名称以 `.exports` 结尾。也可以从命令行导出到指定目录。

```sh
isotopo design --deliver preview/project.isotopo.json releases
```

`releases/current.json` 指向最近一次成功导出的目录。把整个目录交给同事。手机上打开 `read.html`，选一条连线就能放大查看沿途节点。要接着编辑，先把 `project.isotopo.json` 复制到工作目录，保留原交付件。检查失败时，上一次成功导出的目录和指针保持不变。

在 Studio 打开工程副本，选择「按阅读宽度重新构图」试排，撤销可恢复原布局。新图使用 `--readable` 时，若未指定用途和宽度，14 个部件以内按 960 px 排版，更多部件按 1600 px 排版。手选图标优先。想留空时，给部件写上 `icon: ""`。

在 `read.html` 选择一条连线，可以从起点逐步看到终点。如果每条有向连线都能在平面图中对应，点「平面」就能带着当前选择切换视图。按 Esc 返回总图。离线分享时，把 `plan.svg` 和 `topology.svg` 留在阅读页旁边。

做评审时，在导出命令里加上 `--review-title "订单处理" --review-summary "沿订单事件追踪库存变化。"`。单独生成的 `review.svg` 会为图中带标签的虚线列出图例，普通 SVG 保持原样。MCP 对应字段是 `review_title` 和 `review_summary`。

已有评审确认的关系清单时，加上 `--expect-graph expected.json`。文件格式可参考以前交付清单中的 `graph` 对象，预期变更需独立核对。节点包含 ID、所属组、名称、形状和可选的解析后图标 URI。连线包含带端口的起点和终点、标签及箭头。平行边逐条计数。没有预期清单时，只核对输入与成图是否一致。换字体后还需要按目标宽度目视检查。

新建等距图时，如果至少有 3 条连接，且没有指定坐标、端口或折弯，`isotopo design` 和 MCP 的 `iso_design` 可以自动按阅读宽度排版。已有工程优先使用保存的布局，手动指定的走线会保留。

在这种布局里，分组图最多支持 32 个部件（含分组）和 48 条连线。新建的无分组图有 21 到 64 个部件时，自动模式最多支持 96 条连线。可以用[服务监控示例](/zh/guides/share-a-diagram)练习追踪交叉的线路。

下一次修改时，用 `--state` 传入原工程。调用 MCP 时，提交修改后的源文，并将上次返回的布局作为 `previous`。用 `deliver: true` 检查新版本，也可以传入 `expected_graph` 核对预期关系。想尝试重新布局，用 `--reflow` 输出到另一个目录。

## 设计有反馈环的 Data + AI 系统

![数据接入、Agent 服务与评估反馈](/assets/data-ai-feedback.svg)

[完整图](/assets/data-ai-feedback.svg) · [下载架构源](/assets/data-ai-feedback.yaml)

先找从数据接入到服务的正向路径，再找评估反馈如何返回。下面的指令让 Agent 在已有工程上新增一个连接到 Traces 的 Audit 组件，保留既有关系并重新打开验证。

```text
Use the Data + AI example to create a deployment diagram at 1600px.
Keep every component and relationship. Save the SVG and editable project.
Then add an Audit component connected to Traces, using the saved project
as the starting point. Inspect labels, arrows and crossings, and reopen
that project to verify the edit.
```

也可以手动生成第一版。

```bash
curl -fsSL https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/data-ai-feedback.yaml -o data-ai-feedback.yaml
isotopo design --purpose deployment --width 1600 data-ai-feedback.yaml out/data-ai
isotopo studio out/data-ai/project.isotopo.json
```

打开 `report.json`，检查分组间的路径与交叉。自动设计会比较布线后的候选结果，保留显式位置、尺寸与路径约束。先解决间距和层级，再决定是否使用自定义外观。

### 只调整排版

保留原主题，局部修改 `theme.text` 或对应部件的文字样式。更换字体后按目标宽度重新检查换行和箭头。随后[保存并重开](/zh/guides/preserve-diagram-layout)。

## 给正文足够的表面

下面是节点内部的内容片段。面板适合接口路径、服务职责或少量字段。需要自定义主题时显式设置 `content.layout: panel`。保留传统侧面内容时使用 `faces`。

```yaml
content:
  layout: panel
  header: Order service
  rows:
    - POST /orders
    - Publishes OrderCreated
    - 'Owner: Commerce'
```

![订单服务与存储的信息面板](/assets/content-services.svg)

[完整图](/assets/content-services.svg) · [图源](/assets/content-services.yaml)

圆柱等形状保留自己的轮廓。想解释存储字段时，在它旁边放一个信息节点。窄屏下先看分区，细读时打开原图。

![接口字段与数据库](/assets/content-table.svg)

[完整图](/assets/content-table.svg) · [图源](/assets/content-table.yaml)

## 复用节点家族

![六种节点家族](/assets/node-design-system.svg)

同一职责沿用同一组几何和材质。先定义主题，再用部件级覆盖表达例外。下面的组合可以作为起点。

```yaml
theme: {use: technical}
nodes:
  scene:
    shape: composite
    parts:
      - {id: api, shape: rectangle, preset: instrument, label: API}
      - {id: worker, shape: rectangle, preset: compute, label: Worker}
      - {id: store, shape: cylinder, preset: planned, label: Storage}
    connectors:
      - {from: api, to: worker, routing: orthogonal}
      - {from: worker, to: store, routing: orthogonal}
```

![标题、行和表格单元的不同分布](/assets/structured-nodes.svg)

## 调整构图时保留架构

把变更前的 ID、分组和有向边列出来。新增节点后，逐条比较原来的路径。避免为了对齐而改变箭头含义。手工端口与路径点越多，后续自动调整的空间越小。

## 交付前再试一次编辑

1. 在最终宽度下检查最长标题、中文、箭头和表格行。查看报告中的碎行、过高节点和比例异常。
2. 试着延长一个标题，或增加一个部件。检查邻居有没有被遮挡，反馈路径能否追踪。
3. 重开保存的工程，确认手工位置仍在。把图源、工程和展示图片一起交付。

[布局指南](/zh/guides/layout) · [主题与文字](/zh/reference/dsl-theme) · [渲染诊断](/zh/reference/diagnostics)
