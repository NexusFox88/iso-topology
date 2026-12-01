<div align="center">

<img src="docs/assets/wordmark-light.svg" alt="iso-topology logo" width="300">

# iso-topology — 用代码画出设计稿级别的 2.5D 架构图

[![License: Apache 2.0](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](LICENSE)
[![Go 1.25](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Go Reference](https://pkg.go.dev/badge/github.com/MarkovWangRR/iso-topology.svg)](https://pkg.go.dev/github.com/MarkovWangRR/iso-topology)

**对 AI 说出你的需求，或者写下几行简单的代码，即可生成极具质感的 2.5D 等距架构图。**

![ClickHouse 实时分析架构](docs/assets/clickhouse-hub.png)

<sub>↑ 这张图就是“问”出来的：“画一个 ClickHouse 实时分析架构，用暗色玻璃风格”。接着再补充几句微调：“连线加粗改成虚线”、“背景加个斜向网格”、“点缀色用青柠色”。完整 YAML 样例可存进 Git，其中部分连线使用显式途经点。</sub>

`本地 SVG 渲染` · `Go CLI 与库` · `可视化 Studio` · `内置 200+ 精美图标` · `全样例 Golden 测试覆盖`

**[官方文档](https://iso-topology.mintlify.site/) · [快速上手](https://iso-topology.mintlify.site/quickstart) · [图例展示](https://iso-topology.mintlify.site/gallery)**

[English](README.md) · 简体中文

</div>

---

**iso-topology** 是开源 Go CLI 和库，用于从 D2、YAML 或 JSON 生成等距架构图。
SVG 在本地渲染，图的源码可以存进 Git。你可以使用 Studio 可视化编辑，
也可以通过七个 MCP 工具让 Agent 发现能力、生成场景、校验和渲染。

## 💡 手写？也完全没问题！

D2 适合描述节点和连线；YAML / JSON 支持自动布局、相对定位和显式坐标。复杂场景仍需检查文字、连线与遮挡。

下面是可以直接保存为 `scene.d2` 的完整示例：

```d2
user: User { shape: person }
api: API Gateway
db: Database { shape: cylinder }
user -> api: HTTPS
api -> db: query
```

运行下方安装和渲染命令即可生成 SVG。完整样例教程：
[ClickHouse 分析架构](https://iso-topology.mintlify.site/examples/clickhouse-architecture) ·
[LangChain Agent 架构](https://iso-topology.mintlify.site/examples/langchain-agent-architecture)。

## 🚀 60 秒极速上手

### 选项 A：自己动手（安装需要 Go 1.25 或更高版本）
```bash
# 1. 安装 CLI
go install github.com/MarkovWangRR/iso-topology/cmd/isotopo@latest

# 2. 随便写一段 d2 格式的关系流
echo 'user -> api -> db' > scene.d2

# 3. 渲染出图！
isotopo render scene.d2 ./out           # 输出包含 SVG、HTML 交互预览等

# 4. 边改边看
isotopo serve  scene.d2                 # 访问 localhost:8731 进入可视化 Studio 界面
```

### 选项 B：交给你的 AI Agent（Claude, Cursor 等）
安装 CLI 和 MCP 服务后，在支持的客户端中配置服务：

```bash
go install github.com/MarkovWangRR/iso-topology/cmd/isotopo@latest      # 渲染核心
go install github.com/MarkovWangRR/iso-topology/cmd/isotopo-mcp@latest  # MCP 服务
claude mcp add isotopo -- isotopo-mcp                                   # 一键接入 Claude Code
```

搞定后，直接在聊天框里对 AI 说：
> *“帮我画一个 ClickHouse 实时分析架构，用暗黑玻璃风格。”*
> *“把连线加粗，换成带渐变的虚线。”*
> *“背景加上斜向网格，顺便把节点的描边提亮一点。”*

Agent 可以调用工具完成布局、校验和渲染；发布前仍需目视检查结果。如果你不想配置 MCP，也可以直接运行本仓库里的 `scripts/install-skill.sh` 安装 Claude 技能。完整的系统提示词请参考 [PROMPT_TEMPLATE.md](docs/agent/PROMPT_TEMPLATE.md)。

## 🤖 专为 AI Agent 设计的“自我纠错”工作流

Agent 可以读取能力清单，并根据结构化诊断修订场景。自动修复覆盖已定义的几何问题，不能证明架构设计或全部视觉细节正确。

```bash
isotopo capabilities          # 给 AI 看的说明书：支持什么形状、什么参数（每次会话读一次即可）
isotopo validate scene.yaml   # 代码校验器：报错会精确到具体行，甚至包含“你是不是想拼写 xxx”的修复建议
isotopo evaluate scene.yaml   # 评分系统：客观评估是否有组件交叉、重叠或是失衡
isotopo repair   scene.yaml --compose --write   # 自动修复器：自动推开重叠的组件、吸附对齐，并把改动写回源文件
isotopo render   scene.yaml out
isotopo snapshot scene.yaml out                 # 附带生成光栅化的 png 供视觉核对
isotopo preview  scene.yaml out.svg core edge:3   # 局部预览功能
```

Agent 可以使用 `validate` → `evaluate` → `repair` 迭代处理诊断，再查看渲染结果。同一版本和相同资源下，Golden 测试检查样例 SVG 的字节一致性。

## ⚙️ MCP 服务接入

`isotopo-mcp` 将整个工作流打包成了 7 个标准 MCP (Model Context Protocol) 工具。Claude Desktop、Cursor 或是任何支持 MCP 的客户端，可在安装服务并配置可执行文件路径后接入画图能力：

```json
{
  "mcpServers": {
    "isotopo": { "command": "isotopo-mcp" }
  }
}
```

了解更多 MCP 配置细节：[docs/agent/MCP.md](docs/agent/MCP.md)。

## 🎨 Studio：在浏览器里沉浸式调校

```bash
isotopo serve input.yaml        # 打开 http://localhost:8731
```

![isotopo Studio](docs/assets/studio.png)

不想在终端里反复敲命令？直接在 Studio 里边改边看。
左边是实时渲染的 2.5D 场景，右边是可编辑的 YAML 代码，改动后更新预览。你甚至可以**直接用鼠标拖拽组件排版**、支持多选框选、一键切换“等距 / 2D 平面”视图、右键快捷修改样式，最后导出 SVG / PNG。在 serve 模式下，可解析的非空编辑会自动保存到绑定的源文件；修改前建议保留副本或 Git 版本。详见 [Studio 导览](docs/guides/studio.md)。

## ✨ 核心能力一览

- **18 种 2.5D 几何体**：方块、圆柱、棱柱（三/六/八面）、机架、阵列（1D/2D/3D）、云、人形、边界等，充分表达复杂的业务语义。
- **自动布局与相对定位**：用相对关系（`rightOf`, `behind`, `above`）或容器模式（`row`, `column`, `grid`, `ring`），甚至直接让图引擎自动排布（`auto`）；也支持显式坐标。
- **顶级的视觉样式**：支持毛玻璃半透明、逐面渐变、底纹（点阵/斜纹）、投影、辉光、圆角、胶片颗粒噪声（Grain），随心所欲定制风格。
- **专业的正交连线（Orthogonal Routing）**：连线支持沿等距网格进行避障路由（`orthogonal2`），支持自定义虚线、渐变色、途经点及标签。
- **一键切换 2D 俯视模式**：在渲染时加上 `--projection top`，设计稿级别的 2.5D 图瞬间降维成最清晰的 2D 架构说明图。一套代码，两种用途。（见 [2D 模式样例](samples/topology/plan-view-2d/input.yaml)）。
- **200+ 内置图标**：内置 150+ 个来自 [Simple Icons](https://simpleicons.org) 的大厂 logo，加 35 个手绘概念图。支持随意变色（例如 `/RRGGBB`）。

## 🖼️ 画廊：看看大家都在画什么

**ClickHouse 实时分析生态** —— 暗黑毛玻璃轮辐结构，炫酷的霓虹点缀。[源码](samples/topology/clickhouse-hub/input.yaml)
![ClickHouse 生态](docs/assets/clickhouse-hub.png)

**DuckDB 手绘风格数据架构** —— 温暖的纸张质感、等距网格和胶片颗粒。[源码](samples/topology/duckdb-handdrawn/input.yaml)
![DuckDB 手绘风](docs/assets/duckdb-handdrawn.png)

**Databricks 湖仓 + AI Agent** —— 品牌原生的高级感，暖白色画布上唯一的 Lava 橙红强调。[源码](samples/topology/lakehouse-agent/input.yaml)
![Databricks 湖仓](docs/assets/lakehouse-agent.png)

**训练算力消耗图** —— 用等距柱状图和虚线框，直观展示算力账单的“幽灵”体积。[源码](samples/topology/training-compute/input.yaml)
![训练算力柱状图](docs/assets/training-compute.png)

## 📦 作为 Go 语言库嵌入

你也可以把它当成一个普通的 Go package 引入你的系统里：

```go
import isotopo "github.com/MarkovWangRR/iso-topology"

// 把文本 DSL 直接渲染成 SVG
svg, issues, _ := isotopo.RenderSource("yaml", yamlBytes)

// 甚至支持对画板进行无状态的增删改查
op := isotopo.EditOp{Kind: "move", Target: "node", ID: "api", DWX: 50}
newSrc, svg, issues, _ := isotopo.ApplyOp("yaml", yamlBytes, op) // 编辑源码，原样保留注释
```

这套极其灵活的无状态编辑 API，正是支撑前面提到的强大交互式 Studio 的底层核心。[点击查看完整 API 文档](docs/reference/api.md) ([GoDoc](https://pkg.go.dev/github.com/MarkovWangRR/iso-topology))。

## 📚 详细文档

你想了解的一切都在 [docs/README.md](docs/README.md) 里：

- **入门必读：** [快速教程](docs/getting-started/01-install.md) · [常用写法速查](docs/agent/RECIPES.md) · [视觉设计指南](docs/guides/scene-design.md)
- **硬核参考：** [API 文档](docs/reference/api.md) · [CLI 命令](docs/reference/cli.md) · [YAML 语法](docs/reference/dsl-yaml.md) · [d2 语法](docs/reference/dsl-d2.md)
- **Agent 开发：** [能力清单](docs/agent/CAPABILITIES.md) · [提示词模板](docs/agent/PROMPT_TEMPLATE.md) · [MCP 指南](docs/agent/MCP.md)

## ❤️ 项目状态与开源参与

本项目是一个快速迭代中的个人开源项目。如果你要在生产代码中引入它，强烈建议锁定某个 tag 版本。欢迎各位提交 Issue 和 PR！

（请注意：在提交 PR 前务必跑一遍 `go test ./...`，任何微小的视觉漂移都会被极其严格的 Golden 测试拦下。）

**如果你用它画出了很棒的作品？** 欢迎开个 Issue 晒出你的截图和源码，我会把它加进画廊。如果它帮你省下了被 Figma 折磨的时间，**求点个 ⭐ 星星支持一下！**

---
*项目采用 Apache License 2.0。图中使用的第三方素材与品牌标识需遵守其适用条款。*

## 版本与使用边界

本文和官方文档跟随 `main`；`@latest` 安装最新标签版本，功能可能落后于文档。
需要当前文档功能时使用 `@main`，需要可重复构建时锁定已验证版本。
源码仓库现为 `NexusFox88/iso-topology`，Go module 路径仍保留
`github.com/MarkovWangRR/iso-topology`。

SVG 核心渲染在本地运行；PNG 快照和 PDF 导出需要额外渲染工具，远程图片可能需要联网。
Studio 是本地浏览器编辑器，导出的 SVG 是静态图。自动修复有边界，发布前仍需检查文字、
连线和遮挡。详见[功能与限制](https://iso-topology.mintlify.site/concepts/features-and-limits)。
