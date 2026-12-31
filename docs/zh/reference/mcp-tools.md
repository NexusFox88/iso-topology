---
title: "MCP 工具参数"
sidebarTitle: "工具参数"
description: "逐项查看本地 stdio 服务的工具输入类型、约束与枚举。"
---

字段来自 `tools/list`。子字段只在父对象内判断必填。具体操作还可能要求额外参数。项目应连同源文件内容一起传入。查看[工具返回值](/zh/agent/MCP)或[实际调用](/zh/reference/examples)。

## iso_capabilities

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `category` | `string` | 否 | 服务分类 |
| `limit` | `integer` | 否 | 每页条数 · ≥ `1` · ≤ `100` |
| `official` | `boolean` | 否 | 限已安装且核实的官方图标 |
| `offset` | `integer` | 否 | 跳过记录数 · ≥ `0` |
| `provider` | `string` | 否 | 服务商命名空间 |
| `query` | `string` | 否 | 按名称、缩写或别名查找 |
| `section` | `string` | 否 | 要获取的能力范围 · `quickstart`, `full`, `services`, `official`, `templates`, `motion`, `icons`, `themes`, `shapes` |
| `template` | `string` | 否 | 模板名，省略时列出模板 |

## iso_design

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `clone` | `string[]` | 否 | 要复制的分组或同级部件 ID · 项数 ≥ `1` |
| `component_label` | `string` | 否 | 本次插入分组的名称 |
| `deliver` | `boolean` | 否 | 核验版本，成功后更新 current.json |
| `dsl` | `string` | 是 | 完整图源文本，不能传文件路径 |
| `expected_graph` | `object` | 否 | 独立核对清单 |
| `expected_graph.edges` | `object[]` | 是 | 预期连线的端点、标签和箭头 |
| `expected_graph.nodes` | `object[]` | 是 | 预期节点的 ID、父级、形状、文字和图标 |
| `export_component` | `string` | 否 | 要导出的分组 ID |
| `format` | `string` | 否 | 图源格式，DSL 默认 YAML · `yaml`, `d2`, `json` |
| `insert_component` | `object` | 否 | 之前导出的组件 |
| `insert_template` | `string` | 否 | 手动布局 YAML 场景中的云模板 · 长度 ≥ `1` |
| `output_dir` | `string` | 否 | 服务端机器上的输出目录 |
| `previous` | `object` | 否 | 最近一次已接受的布局状态 |
| `previous.display_width` | `number` | 否 | 阅读宽度，单位像素 · ≥ `160` · ≤ `10000` |
| `previous.positions` | `object` | 是 | 部件 ID 与布局位置的映射 |
| `previous.positions.*.d` | `number` | 是 | 深度 |
| `previous.positions.*.h` | `number` | 是 | 高度 |
| `previous.positions.*.locked` | `boolean` | 否 | 锁定位置 |
| `previous.positions.*.w` | `number` | 是 | 宽度 |
| `previous.positions.*.x` | `number` | 是 | 对应世界坐标轴上的位置 |
| `previous.positions.*.y` | `number` | 是 | 对应世界坐标轴上的位置 |
| `previous.positions.*.z` | `number` | 是 | 对应世界坐标轴上的位置 |
| `previous.presentation` | `string` | 否 | 标签排版 · `compact`, `whole-words`, `reading-v1`, `reading-v2`, `reading-v3` |
| `previous.purpose` | `string` | 否 | 阅读用途与默认布局 · `overview`, `explanation`, `deployment` |
| `previous.version` | `integer` | 是 | 布局状态版本 · `1` |
| `previous_project` | `string` | 否 | 核对增量编辑时传入完整原工程 JSON 文本，替代 previous |
| `purpose` | `string` | 否 | 目标阅读场景 · `overview`, `explanation`, `deployment` |
| `readable` | `boolean` | 否 | 按阅读宽度排列自动布局的等距部件 |
| `reading_views` | `boolean` | 否 | 附加细节图与覆盖记录 |
| `reconnect` | `integer[]` | 否 | 复制时重连的外部边序号，从零开始 |
| `reflow` | `boolean` | 否 | 重排未锁定节点 · 默认 `false` |
| `repair_missing` | `boolean` | 否 | 仅在新版本中补齐有唯一原文依据的 YAML 连线 |
| `requirements` | `object` | 否 | 冻结的清单，或包含 brief 原文、nodes 和 edges 的对象。指定 previous_project 时只提交变更 |
| `review_summary` | `string` | 否 | 在评审标题下补充说明 |
| `review_title` | `string` | 否 | 另附带标题的评审 SVG |
| `width` | `number` | 否 | 显示宽度，单位为像素 · ≥ `160` · ≤ `10000` |

## iso_evaluate

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `dsl` | `string` | 是 | 完整图源文本，不能传文件路径 |
| `format` | `string` | 否 | 图源格式，DSL 默认 YAML · `yaml`, `d2`, `json` |

## iso_motion

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `action` | `string` | 是 | 要执行的操作 · `validate`, `preview`, `edit`, `export`, `changes` |
| `artifact` | `string` | 否 | 要返回的文件 · `diagram.motion.svg`, `diagram.svg`, `steps.txt`, `player.html`, `manifest.json` |
| `at_ms` | `integer` | 否 | 预览时间点，单位为毫秒 · ≥ `0` |
| `baseline` | `object` | 否 | 原始项目对象 |
| `change` | `object` | 否 | 拟修改的停顿 |
| `change.hold_ms` | `integer` | 是 | 新的停顿毫秒数 · ≥ `0` |
| `change.step` | `integer` | 是 | 从零开始的步骤序号 · ≥ `0` |
| `change.track` | `string` | 是 | 轨道 ID |
| `expect` | `object` | 否 | 批准的变更规则 |
| `motion_sha256` | `string` | 否 | 校验时的时间轴摘要 |
| `project` | `object` | 是 | 已保存的项目对象 |
| `project_sha256` | `string` | 否 | 校验时的项目摘要 |
| `projection` | `string` | 否 | 视图投影方式 · `iso`, `top` |
| `scene` | `string` | 否 | 场景 ID |
| `score` | `string` | 否 | 动画时间轴文本 · 长度 ≤ `262144` |

## iso_network

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `candidate` | `string` | 否 | 候选网络清单，需同时给出迁移操作 · 长度 ≥ `1` |
| `failure` | `string` | 否 | 单一设备、线缆、机架或故障域 · 长度 ≥ `1` |
| `inventory` | `string` | 是 | 原始网络清单 YAML 文本 · 长度 ≥ `1` |
| `move` | `object` | 否 | 单条获准的线缆迁移 |
| `move.cable` | `string` | 是 | 线缆 ID · 长度 ≥ `1` |
| `move.from` | `string` | 是 | 原端点 · 长度 ≥ `1` |
| `move.to` | `string` | 是 | 新端点 · 长度 ≥ `1` |
| `trace` | `string` | 否 | 要跨配线架追踪的线缆 ID · 长度 ≥ `1` |

## iso_node_appearance

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `action` | `string` | 是 | 要执行的操作 · `list`, `inspect`, `build`, `apply`, `reset` |
| `assembly` | `object` | 否 | 参数化部件装配声明 |
| `asset_file` | `string` | 否 | 已保存的外观 JSON 路径 |
| `brief` | `string` | 否 | 自定义配方的外观要求 · 长度 ≤ `4096` |
| `dsl` | `string` | 否 | 完整图源文本，不能传文件路径 |
| `format` | `string` | 否 | 图源格式，DSL 默认 YAML · `yaml`, `json`, `d2` |
| `name` | `string` | 否 | 外观资源名 · 长度 ≤ `256` |
| `node` | `string` | 否 | 目标节点 ID |
| `output_dir` | `string` | 否 | 服务端机器上的输出目录 |
| `preset` | `string` | 否 | 从列表中选择离线预设 ID |
| `previous` | `object` | 否 | 最近一次已接受的布局状态 |
| `recipe` | `string` | 否 | 自定义建模配方 · 长度 ≤ `65536` |

## iso_preview

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `dsl` | `string` | 是 | 完整图源文本，不能传文件路径 |
| `format` | `string` | 否 | 图源格式，DSL 默认 YAML · `yaml`, `d2`, `json` |
| `output_dir` | `string` | 否 | 服务端机器上的输出目录 |
| `projection` | `string` | 否 | 视图投影方式 · `""`, `top` |
| `selectors` | `string[]` | 是 | 节点 ID、分组或 edge:N |

## iso_render

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `dsl` | `string` | 是 | 完整图源文本，不能传文件路径 |
| `format` | `string` | 否 | 图源格式，DSL 默认 YAML · `yaml`, `d2`, `json` |
| `output_dir` | `string` | 否 | 服务端机器上的输出目录 |

## iso_repair

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `compose` | `boolean` | 否 | 启用有限的对齐修复 |
| `dsl` | `string` | 是 | 完整图源文本，不能传文件路径 |
| `format` | `string` | 否 | 图源格式，DSL 默认 YAML · `yaml` · 默认 `yaml` |

## iso_review

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `after` | `object` | 是 | 修改后的项目对象 |
| `after.format` | `string` | 否 | 图源格式 · `yaml`, `json`, `d2` |
| `after.layout_state` | `object` | 是 | 保存时的布局状态 |
| `after.source` | `string` | 是 | 完整图源 · 长度 ≥ `1` |
| `after.version` | `integer` | 是 | 工程格式版本 · `1` |
| `before` | `object` | 是 | 原始项目对象 |
| `before.format` | `string` | 否 | 图源格式 · `yaml`, `json`, `d2` |
| `before.layout_state` | `object` | 是 | 保存时的布局状态 |
| `before.source` | `string` | 是 | 完整图源 · 长度 ≥ `1` |
| `before.version` | `integer` | 是 | 工程格式版本 · `1` |
| `expect` | `object` | 否 | 批准的变更规则 |
| `expect.connections` | `object` | 否 | 允许的连接变更 |
| `expect.connections.add` | `object[]` | 否 | 新增连接 |
| `expect.connections.add[].from` | `string` | 是 | 起点 ID |
| `expect.connections.add[].to` | `string` | 是 | 终点 ID |
| `expect.connections.remove` | `object[]` | 否 | 删除连接 |
| `expect.connections.remove[].from` | `string` | 是 | 起点 ID |
| `expect.connections.remove[].to` | `string` | 是 | 终点 ID |
| `expect.nodes` | `object` | 否 | 允许的节点变更 |
| `expect.nodes.add` | `string[]` | 否 | 新增节点 ID |
| `expect.nodes.labels` | `object` | 否 | 按 ID 指定的预期标签 |
| `expect.nodes.remove` | `string[]` | 否 | 删除节点 ID |
| `expect.preserve` | `object` | 否 | 布局保持要求 |
| `expect.preserve.positions` | `boolean` | 否 | 保留原位置 · 默认 `true` |
| `expect.preserve.routes` | `boolean` | 否 | 保留原路线 · 默认 `true` |
| `expect.version` | `integer` | 是 | 规则版本 · `1` |

## iso_snapshot

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `dsl` | `string` | 是 | 完整图源文本，不能传文件路径 |
| `format` | `string` | 否 | 图源格式，DSL 默认 YAML · `yaml`, `d2`, `json` |
| `output_dir` | `string` | 否 | 服务端机器上的输出目录 |

## iso_validate

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `dsl` | `string` | 是 | 完整图源文本，不能传文件路径 |
| `format` | `string` | 否 | 图源格式，DSL 默认 YAML · `yaml`, `d2`, `json` |

## iso_views

| 参数 | 类型 | 必填 | 用途与约束 |
|---|---|---|---|
| `project` | `object` | 是 | 已保存的项目对象 |
| `views` | `string` | 是 | 版本 1 的受众视图 YAML · 长度 ≥ `1` |
