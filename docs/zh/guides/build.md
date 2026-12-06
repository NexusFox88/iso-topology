---
title: "\u9009\u62e9\u683c\u5f0f\u3001\u5b89\u6392\u5e03\u5c40\u5e76\u68c0\u67e5\u7ed3\u679c"
sidebarTitle: "\u6784\u56fe\u3001\u98ce\u683c\u4e0e\u5bfc\u51fa"
description: "\u7528 YAML\u3001\u5e03\u5c40\u6a21\u5f0f\u3001\u5206\u7ec4\u3001\u7aef\u53e3\u548c\u4e3b\u9898\u5b8c\u6210\u5e38\u89c1\u67b6\u6784\u56fe\u4efb\u52a1\u3002"
---

D2 适合简洁关系图；YAML 适合 Agent 修复和 Studio 编辑；JSON 适合程序生成。

新图优先使用 `isotopo design input.yaml out` 或 MCP `iso_design`：只描述组件和关系，由引擎测量内容并比较实际布线后的布局。将生成的 `project.isotopo.json` 用 `isotopo serve out/project.isotopo.json` 打开，可保留布局状态、撤销和重开结果。

![默认设计流程生成的等距图](/assets/default-design.svg)

[完整尺寸](/assets/default-design.svg) · [完整图源](/assets/default-design.yaml)。图源没有手写坐标、尺寸或主题。

[节点家族](/assets/node-design-system.svg)和[结构化节点](/assets/structured-nodes.svg)展示可复用的材质、面细节、标题、正文与表格。窄屏为概览；细读请打开完整 SVG。

## 从完整 YAML 开始

下载[三节点示例](/assets/first-diagram.yaml)，保存为 `input.yaml`：

```bash
isotopo render input.yaml ./out
isotopo serve input.yaml
```

修改一个标签，确认图更新和源文件保存，再逐步增加复杂度。

文档样例统一展示等距图。全部 23 张维护样例由仓库源码生成并校验；可在[样例库](/gallery)查看成图，在[图源记录](/assets/diagrams.json)核对源文件与图片的哈希。开发预览可能包含最新发行版之后的改动。

## 选择布局

| 意图 | 写法 |
| --- | --- |
| 连线决定整体排布 | `layout: {mode: auto}` |
| 一排组件 | `layout: {mode: row, gap: 2}` |
| 网格面板 | `layout: {mode: grid, cols: 3}` |
| 核心与周边组件 | `layout: {mode: ring}`，第一个子项为核心 |
| 指定相对关系 | `place: {rightOf: api, gap: 2}` |

给 group 添加嵌套 parts 表达服务边界。先使用自动尺寸，避免固定容器容不下新增组件。间距以布局单元计算，不是屏幕像素。

## 连线与风格

使用稳定 ID 连接组件。`orthogonal` 沿等距轴布线；`orthogonal2` 可尝试避障。手动端口和途经点表达明确意图，也会限制自动修复。

同一高度、使用自动端点的 `orthogonal` 连线会优先尝试畅通的直线或单次转弯路径，并检查等距投影中的实际组件轮廓和其他连线。无需手动添加路径点来启用；[微服务示例](/examples/microservices)展示了未修改 D2 图源的默认结果。显式端口、连接面、弯折和路径点仍保留作者意图，跨高度连线保留升降段。

主题统一默认颜色与文字；preset 复用重复组件风格。用轮廓、比例、面分区和克制的色彩表达真实差异；同级节点保持同等视觉权重，避免装饰性发光。长文字使用注释或屏幕方向标签。

## 检查后再发布

```bash
isotopo validate input.yaml
isotopo evaluate input.yaml
isotopo repair input.yaml --compose --write
isotopo render --report input.yaml ./out
isotopo snapshot input.yaml ./out
```

逐步执行并检查结果。repair 会写回 YAML，应先备份。snapshot 需要外部光栅化工具；不可用时人工查看 SVG。检查关系、文字、连线、箭头和遮挡，评分不能证明业务架构正确。

SVG 用于支持矢量的文档；PNG 用于需要位图的场景。PDF 需要外部转换器。保存作者源码，以便下一次修改。

[格式参考（英文）](/guides/choose-format) · [布局指南（英文）](/guides/layout) · [主题参考（英文）](/reference/dsl-theme) · [导出指南（英文）](/getting-started/05-publishing)

## 正文面板与用途

`isotopo design --purpose overview architecture.yaml out` 面向 960px 的 README；
`explanation` 使用 1280px，`deployment` 使用 1600px 并增加自动候选的连线空间。
`--width` 可指定目标宽度。Studio 和[本地浏览器构建](/guides/local-browser-build)中的用途选择使用同一引擎，
项目文件保存用途与宽度，后续编辑、撤销和重开都保留它们。用途不会删减架构。

未指定主题、尺寸和内容布局的矩形正文节点默认采用浅层信息面板。
`content.layout: panel` 可在自定义主题中显式启用；`faces` 保留旧版侧面正文。
标题、正文和表格先按真实文本测量，再决定继承尺寸；明确指定的尺寸仍然有效。
圆柱等形状保留自身轮廓，不支持正文行时会报告问题，不能把没有画出的内容当成简洁。

![自动测量的服务正文面板](/assets/content-services.svg)

[打开完整 SVG 阅读正文](/assets/content-services.svg) · [下载架构源](/assets/content-services.yaml)。
576px 及更窄展示为概览，正文应通过完整图阅读。

报告会定位碎行、高塔、同级信息节点比例悬殊和过长构图。保存前还要查看实际图形，
并验证加入节点、加长标题后无关区域是否稳定；字号测量不代表字体回退和视觉可读性已经合格。
