---
title: "命令行参考"
sidebarTitle: "CLI 命令"
description: "按任务查找命令、输入文件、选项、退出码和输出目录。"
---

第一次使用时，先运行 `isotopo doctor` 检查安装，再按[可运行示例](/zh/reference/examples)生成第一张图。查找可选参数时打开[完整参数索引](/zh/reference/options)。

## 安装与资源

用 `isotopo version` 核对当前版本，`isotopo setup --list` 查看可用的客户端配置。新建画布时运行 `isotopo studio --blank new.yaml`。下列命令都以 `isotopo` 开头。

| 命令 | 用途 |
|---|---|
| `setup CLIENT --print` | 在写入前查看配置内容。 |
| `cloud official` · `cloud search QUERY` · `cloud template NAME` | 查找服务图标和起始模板。 |
| `cloud index` · `cloud check` · `cloud diff` · `cloud install` | 构建、检查、对比和安装图标包。 |
| `cloud audit` · `cloud extract` · `cloud insert` | 核对服务引用，在不同图纸间复用分组。 |
| `appearance list` · `appearance build` · `appearance apply` | 选择、创建或替换节点外观。 |
| `bridge < request.json` | 从标准输入读取 JSON 请求。 |

## 布局与审阅

### `isotopo design` 保存布局

```bash
isotopo design [--state layout-state.json] [--purpose overview|explanation|deployment] [--width 960] [--readable] [--reflow] <input> <output-dir>
isotopo design --deliver [--expect-graph FILE] [--review-title TEXT [--review-summary TEXT]] <project.isotopo.json> <output-dir>
```

对自动布局的等距图使用 `--readable`，按目标宽度调整字号和布线。要[离线分享与评审](/zh/guides/share-a-diagram)，对已保存的工程执行 `--deliver`。从 `current.json` 找到通过检查的版本，打开其中的 `read.html`。指定评审标题后还会单独生成 `review.svg`。

提供 YAML、JSON 或 D2 图源。引擎先测量内容，再布线并比较有限个布局候选。未指定主题时会使用 `technical-v1`。显式尺寸、位置、布局规则、端口和途经点优先。

```bash
isotopo design architecture.yaml out
# Edit architecture.yaml, retaining stable IDs, then reuse the accepted state:
isotopo design --state out/layout-state.json architecture.yaml next
# Deliberately recompose unlocked nodes:
isotopo design --state next/layout-state.json --reflow architecture.yaml reflowed
```

`topology.svg` 用于展示。`source.yaml`（也可能为 JSON 或 D2）保留原始图源。`layout-state.json` 保存上次接受的布局。`project.isotopo.json` 把两者合在一起，适合分享和重新打开。

```bash
isotopo serve out/project.isotopo.json
isotopo design out/project.isotopo.json reopened
```

在 Studio 中修改后，下一次调用要读回最新的源文件和状态。只传旧状态会丢失手工移动。`--reflow` 重新排列未锁定节点。Go 使用 `DesignScene` 的 `Previous`，MCP 将状态作为 `iso_design.previous` 传入。

| 用途 | 默认宽度 | 适合 |
|---|---|---|
| `overview` | 960 px | 默认，总览 |
| `explanation` | 1280 px | 讲解单条路径 |
| `deployment` | 1600 px | 部署细节，为布线预留更多空间 |

`--purpose` 会保存在工程里。切换用途会选取对应宽度，显式 `--width`（160 至 10000 像素）优先。更改用途不会自动重排。`report.json` 中的 `display` 根据 SVG 变换和视口缩放估算字号，列出最小文字和按 12 px 目标推算的建议宽度。字形、裁切、对比度和字体回退仍需目检。退出码 0 表示生成成功，解析、校验、状态或读写失败时返回 1。

### `isotopo review` 比较工程

```sh
isotopo review before.isotopo.json after.isotopo.json
isotopo review before.isotopo.json after.isotopo.json --json > review.json
```

使用两个版本为 1、各含一个复合场景的项目。保持节点 ID、用途和显示宽度稳定。也可以用 `review` 对照两个 draw.io 文件。

| 字段|检查内容 |
| --- | --- |
| `nodes` | 节点路径增删、字段及父级局部 XYZ 坐标变化。显式位置可能遮盖已保存的移动。 |
| `connections` | 有向连接增删、保留数量及字段变化。改端口会替换连接，改标签保留标识。 |
| `routes` | 已保留连接的路径差异、未变数量及未核实项。新线没有基线。 |
| `project_fields` | 主题、画布或布局历史的变化。 |
| `before` 和 `after` | 两次回放诊断。差异为空时仍可能有旧警告。 |

空的变更列表可能省略。先查 `routes.changed`，再查 `routes.unverified`。平行连接无法唯一匹配、缺少等距轨迹或用途与宽度不同，都可能导致无法核实。退出码 0 只表示比较完成，参数错误、文件不可读或版本不支持时返回 2。[复现队列变更](/zh/articles/edit-architecture-diagrams-with-ai)。

### `isotopo import jaeger` 导出离线调用链报告

使用 Node.js 22 或更新版本。第一条命令按文件顺序列出请求编号和 Span 统计，第二条导出选中的请求。输出目录必须是新目录。详见[导入 Jaeger 追踪](/zh/integrations/jaeger)。

```bash
isotopo import jaeger trace.json --list
isotopo import jaeger trace.json --trace 1 --out review
```

### `isotopo network` 机架与线缆

下载[机房清单](https://github.com/NexusFox88/iso-topology/blob/main/network/testdata/office.yaml)，保存为 `current.network.yaml`。用 `.network.yaml` 后缀可在 Studio 打开网络编辑器。

```sh
isotopo network schedule current.network.yaml
isotopo network trace current.network.yaml C03
isotopo network impact current.network.yaml device:access_a
isotopo network move current.network.yaml C17 access_a:A08 access_b:B08 > candidate.yaml
isotopo network verify current.network.yaml candidate.yaml C17 access_a:A08 access_b:B08
isotopo network render current.network.yaml handoff --focus C17 --failure device:access_a
```

版本 1 包含 `racks`、`devices`、`cables` 和根交换机或路由器 `root`。设备要有唯一 ID、名称、类型、机架、起始 U 位、高度和端口。配线架端口一一配对，每个 `device:port` 只接一根线。

- `schedule` 输出 CSV。`trace` 沿配线架配对关系追踪。`impact` 接受 `device:`、`rack:`、`cable:` 或 `domain:` 的单一故障。仍可达的设备也可能失去冗余。
- `move` 向标准输出写新清单。用 `verify` 核实只有批准的端口变更，出现其他差异会返回非零值。
- `render` 向新目录写入离线查看器和图纸。`--move` 预演迁移，`--check` 检查交付文件集合。

### `isotopo drift` 核实资源标识

```sh
isotopo drift proposed.isotopo.json bindings.yaml --kubernetes cluster.yaml --terraform values.json
```

用版本 1 的绑定文件关联图中部件和资源标识。可单独或同时提交已渲染的 Kubernetes 清单与 Terraform show JSON。先处理缺失或重复的标识，资源存在也无法证明实际网络连通。[查看绑定示例](/zh/guides/add-cache-without-reflow)。

## 导出与发布检查

### 按受众拆分视图

给 `isotopo bundle` 传入 `--views views.yaml`，可从一个工程生成多张视图。复查每张图保留的节点和连接，防止隐藏重要依赖。

### `isotopo bundle` 交付两种投影

```bash
isotopo bundle project.isotopo.json out
isotopo bundle project.isotopo.json out --check
```

使用新目录或空目录。先检查清单中的端口，再向同事交付工程、平面图、等距图和离线查看器。`--check` 用于核对输出。

| 选项|效果 |
| --- | --- |
| `--png` | 为每张完整视图添加 PNG，先安装 resvg。 |
| `--from edge --to lane2` | 按节点 ID 指定唯一有向路径，额外输出两种高亮 SVG。 |
| `--edges 1,4` | 按本次修订中从零开始的序号指定有序连接，编辑后须复核端口。 |
| `--note "Check the second register"` | 附上一条交接说明。 |

### `isotopo verify` 执行批准规则

```sh
go build -o ./isotopo ./cmd/isotopo
./isotopo verify docs/assets/solutions/store-current.isotopo.json docs/assets/solutions/store-pilot.isotopo.json --expect tools/diagram_review/rules/store.json --json
```

传入两个版本 1 项目和独立的 JSON 规则。[收银机示例](https://github.com/NexusFox88/iso-topology/blob/main/tools/diagram_review/rules/store.json)只批准替换指定连接。基线和规则应该保存在受信任的分支。

| 规则|含义 |
| --- | --- |
| `nodes.add` 和 `nodes.remove` | 稳定 ID 路径数组，嵌套节点用审阅结果中的转义路径。还要检查 `added_nodes` 的具体内容。 |
| `nodes.labels` | 把已有 ID 映射到新标签，漏改和改错都失败。 |
| `connections.add` 和 `connections.remove` | 按 `from` 和 `to` 精确比较，换端口需要一删一增。 |
| `preserve.positions` | 默认 true。关闭后允许移动，锁、样式和项目设置仍要核对。 |
| `preserve.routes` | 默认 true。关闭后允许改道，歧义平行线仍不能唯一匹配。 |

退出码 0 表示 `pass`，1 表示 `violation`，2 表示 `unverified` 或输入有误。已知违规优先于证据不足。不要将无法核实的结果当作通过。

### `isotopo render` 生成 SVG 和嵌入文件

```
isotopo render [--layout dagre|elk] [--projection iso|top] [--readable] [--theme <name>] [--no-repair] [--report] <input> <output-dir>
```

| 参数|含义 |
|---|---|
| `--layout dagre` | 默认折线布局。 |
| `--layout elk` | 正交折线，尝试避开障碍。 |
| `--projection iso` | 默认等距图。 |
| `--projection top` | 覆盖画布投影，显示忽略高度的平面轮廓和正交线。 |
| `--readable` | 在未指定的位置补足正向屏幕标签、对比底色和内边距。 |
| `--theme <name>` | 套用内置主题，名称见能力表的 `themes`。 |
| `--no-repair` | 跳过自动修复。 |
| `--report` | 写入 `report.json`。 |
| `<input>` | YAML、JSON、D2 路径或标准输入 `-`。 |
| `<output-dir>` | 写入整图和 `nodes/` 下的分部件文件。 |

`--layout` 只用于 D2。渲染前的校验信息会写到标准错误。检查标签遮挡、容器内子项占用超过 90% 和圆角形状侧面配色等警告。

| 退出码|含义 |
|---|---|
| 0 | 有非空场景且无校验错误。 |
| 3 | 存在校验错误或没有可渲染场景。 |
| 1 | 解析或读写失败。 |

仅有警告时仍可成功。返回 3 时，即使目录里存在文件也不要直接发布。

```bash
# .d2 with dagre auto-layout
isotopo render scene.d2 ./out

# .d2 with ELK orthogonal routing
isotopo render --layout elk scene.d2 ./out-elk

# YAML composite
isotopo render scene.yaml ./out

# Stream a generated DSL through stdin
gen-dsl | isotopo render - ./out
```

## 排查与修复

### `isotopo capabilities` 查询能力

```
isotopo capabilities
```

| 键|内容 |
|---|---|
| `version` | 能力契约版本，区别于 CLI 发行版本。 |
| `workflows` | CLI、MCP 和 Go 入口、设计配置及布局状态。 |
| `inputs` | 输入扩展名和含义。 |
| `layouts` | D2 布局引擎。 |
| `shapes` | 形状名称与别名。 |
| `primitives` | 分组、堆叠和标注等组合能力。 |
| `style_keys` | 配色、描边、文字、效果的字段。 |
| `themes` | 内置主题。 |
| `enums` | 封闭取值集合。 |

```bash
isotopo capabilities | jq '.shapes[].iso_name'
# "circle", "cloud", "composite", "cylinder", "group", …

isotopo capabilities | jq '.primitives[] | {name, syntax}'
```

### `isotopo validate` 检查结构

```
isotopo validate <input>
```

读取每个问题的严重程度、路径、原因和修复建议。

```json
{
  "issues": [
    {
      "severity": "error",
      "path": "nodes.scene.parts[2].shape",
      "message": "unknown shape \"cilinder\"",
      "suggest": "cylinder"
    }
  ]
}
```

| 退出码|含义 |
|---|---|
| 0 | 通过。 |
| 2 | 只有警告，仍可渲染。 |
| 3 | 有错误，需先修复。 |

```bash
isotopo validate scene.yaml > /tmp/issues.json
if [ "$?" = "3" ]; then
    # Apply suggestions, re-emit DSL, re-validate
    ...
fi
isotopo render scene.yaml ./out
```

### `isotopo evaluate` 比较布局

```bash
isotopo evaluate <input> [output-dir]
```

分别阅读 `plan` 和 `iso`。同一份图在两个投影下的障碍和折线可能不同。先在同一投影下比较修改前后结果。

| 指标|含义 |
|---|---|
| `crossings` | 不相邻边之间的交叉数。 |
| `edges_through_nodes` | 穿过无关节点的边数。 |
| `backward_edges` | 逆主流向的边数。 |
| `node_overlaps` | 节点占地重叠。 |
| `total_bends` / `total_edge_len` / `max_edge_len` | 折点数、总长度、最长边。 |
| `flow_axis` | 推断的主流向。 |

```bash
# scorecard only
isotopo evaluate scene.yaml | jq '.iso'

# scorecard + annotated plan.svg with crossings/tunnelling in red
isotopo evaluate scene.yaml ./out
```

### `isotopo repair` 预览或保存修复

```bash
isotopo repair scene.yaml
isotopo repair scene.yaml --write
isotopo repair scene.yaml --compose --write
```

默认只输出报告。`--write` 写回文件，`--compose` 额外尝试有限的对齐调整。返回 0 表示没有修复项，2 表示找到了修复项，即使已经写回也一样。用 `--no-repair` 查看原始渲染，`--report` 保存变更记录。

### `isotopo snapshot` 导出 PNG

```bash
isotopo snapshot scene.yaml ./out
```

按 SVG 的 viewBox 生成 `topology.png`。需要 resvg 或 ImageMagick，可传 `--no-repair` 和 `--report`。

### `isotopo preview` 截取局部

```bash
isotopo preview scene.yaml ./selection.svg api db
```

按节点 ID、包含子项的容器或 `edge:N` 选择连接。输出路径使用 `-` 时将 SVG 写到标准输出。

## 本地编辑与动画

### `isotopo serve` 启动 Studio

```bash
isotopo serve scene.yaml          # default port 8731
ISOTOPO_PORT=9000 isotopo serve scene.yaml
```

打开 [Studio](/zh/guides/studio)，悬停对照源文件，滚轮缩放，按住 Alt 拖动平移，双击空白复位。编辑后自动渲染，也可以按 Cmd 或 Ctrl 加回车。导出使用画布当前内容。静态 `topology.html` 无法提供本地文件同步和实时编辑。参阅 [HTTP 接口](/zh/reference/http)。

### `isotopo motion` 校验与导出

```bash
isotopo motion validate project.isotopo.json story.motion.yaml --json
isotopo motion changes before.isotopo.json project.isotopo.json replay --expect expect.json
isotopo motion export project.isotopo.json story.motion.yaml demo --projection iso --frames 150,4400
isotopo motion export project.isotopo.json story.motion.yaml film --video mp4 --cover 4400 --captions
isotopo motion export project.isotopo.json story.motion.yaml loop --video gif --size 800x450 --fps 10 --loop
```

保留项目与独立的动画文件。先验证场景 ID 和时长，再按需要选择帧、视频、封面和字幕。[动画字段](/zh/reference/fields)与 [Go 接口](/zh/reference/api)分别说明声明方式与程序调用。
