<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/wordmark-dark.svg">
    <img src="docs/assets/wordmark-light.svg" alt="iso-topology" width="240" height="50">
  </picture>
</div>

<h1 align="center">让 Agent 画架构图，随时接手修改。</h1>

让 Agent 用 CLI 或 MCP 生成等距架构图，在本地 Studio 拖动节点、调整连线。把 SVG 放进文档，把可编辑项目留在 Git 里。

**直接在浏览器试一次**　[把报表查询切到只读副本](https://nexusfox88.github.io/iso-topology/?example=replica) · [给 AWS 服务改名](https://nexusfox88.github.io/iso-topology/?example=aws)

免安装。修改后导出 SVG 和项目，再打开项目核对。离线起点有[读副本](docs/assets/read-routing/primary.isotopo.json)和 [AWS](docs/assets/aws-agent/before.isotopo.json)。

<p align="center">
  <a href="#给-agent-安装绘图-skill"><strong>安装绘图 Skill</strong></a> ·
  <a href="#让-agent-画第一张图">画第一张图</a> ·
  <a href="#手动安装">手动安装</a> ·
  <a href="https://iso-topology.beauty/gallery">作品示例</a> ·
  <a href="https://iso-topology.beauty/zh">文档</a> ·
  <a href="README.md">English</a>
</p>

[![用横向标签清晰标出文档摄取与实时检索路径的 2.5D 知识系统架构](docs/assets/articles/mermaid-isometric/02-rag-hero.svg)](docs/assets/articles/mermaid-isometric/02-rag.svg)

<p align="center"><sub>文档摄取 + 实时检索 · 已编写的样例，配有文章展示排版<br><a href="docs/assets/articles/mermaid-isometric/02-rag.svg">查看渲染的 SVG</a> · <a href="docs/assets/articles/mermaid-isometric/02-rag.yaml">查看图源</a></sub></p>

[比较架构图工具](https://iso-topology.beauty/zh/guides/open-source-architecture-diagram-tools) · [用 AWS 官方图标画 ECS 和 SQS](https://iso-topology.beauty/zh/guides/agent-isometric-cloud-architecture) · [看 Claude Code 读代码画图](https://iso-topology.beauty/zh/guides/claude-code-architecture-diagram)

<a id="让-agent-安装并出图"></a>

## 给 Agent 安装绘图 Skill

`draw-iso-diagram` 让 Agent 创建、检查和持续编辑 2.5D 等距架构图。把下面这段发到现有 Coding Agent 的聊天框：

```text
请安装 draw-iso-diagram Skill，包含完整参考文件：
https://github.com/NexusFox88/iso-topology-skills/tree/main/skills/draw-iso-diagram
用它画一张知识库问答系统的 2.5D 等距架构图：文档导入、分块、索引；
用户提问后检索相关内容，生成带引用的回答。检查成图，
把 SVG 和可编辑项目保存在当前文件夹，给我文件链接和 Studio 打开命令。
```

**手动安装 Skill：** 已有 Node.js 和 npm 时，在项目文件夹的终端运行：

```bash
npx --yes skills@latest add NexusFox88/iso-topology-skills --skill draw-iso-diagram
```

选择你使用的 Agent 和安装范围，然后开始一个新会话。把下面的绘图需求发给 Agent，并加上“使用 draw-iso-diagram”。Skill 会复用已连接的 MCP 或本地 CLI；缺少渲染器时，让 Agent 按随包指引安装。你不需要手写 YAML，也不必先配置 MCP。

[完整 Skill 安装与第一次修改](https://iso-topology.beauty/zh/agent/skill) · [查看开放的 Skill 源码](skills/draw-iso-diagram/SKILL.md)

没有 npm，或暂时不想安装 Skill？仍可直接使用下面的提示词，让 Agent 通过原生安装器完成出图。

## 让 Agent 画第一张图

在本地项目文件夹中打开 Coding Agent，把下面这段发给它。Agent 需要能运行命令、读写文件；你不需要编写图源。

```text
请按官方说明安装 iso-topology：
https://iso-topology.beauty/zh/getting-started/01-install

画一张后台任务系统的 2.5D 架构图：客户端调用 API；
API 使用 Redis 和 Postgres，并把任务交给 Worker；
Worker 把结果写入 Postgres。
检查成图，说明仍然存在的布局警告。
把 SVG 和可编辑的 .isotopo.json 项目保存到当前文件夹，
给我这两个文件的链接，以及在 Studio 打开项目的命令。
```

**打开 SVG 看结果，保留项目接着改。** 把系统描述换成你自己的即可。Agent 可以直接调用 CLI，也可以通过本地 MCP 接入；渲染器不需要额外的模型 API Key。

[快速开始](https://iso-topology.beauty/zh/quickstart) · [连接 Agent](https://iso-topology.beauty/zh/guides/agent-clients) · [供 Agent 阅读的安装指引](llms-install.md)

### 手动安装

已有 Node.js 20+ 和系统 `tar` 时，在终端运行：

```bash
npm install -g @nexusfox88/iso-topology@latest
isotopo doctor
```

然后把上面的画图需求发给 Agent。没有 Node 时，使用 [macOS、Linux 或 Windows 原生安装方式](https://iso-topology.beauty/zh/getting-started/01-install)。本地 stdio MCP 的通用启动命令为 `npx --yes @nexusfox88/iso-topology@latest`；具体配置见 [Agent 接入说明](https://iso-topology.beauty/zh/guides/agent-clients)。

## 第一张图之后，继续推进设计

让 Agent 读取保存的项目，再接着说：

> 在 API 和 Worker 之间加一个队列。保留已有节点的 ID 和位置，保存修改后的 SVG 和项目，说明这次改了什么。

[![添加队列前后的对照，原有五个节点保持原位置](docs/assets/articles/queue-edit/comparison.png)](docs/assets/articles/queue-edit/comparison.png)

这个可复现案例的起始布局为队列预留了空间。修改增加一个节点，把一条连线替换为两条；原有五个节点的位置不变，重新打开项目可以生成相同 SVG。报告仍保留一条布线净空警告。这是一次经过验证的编辑，不代表任意插入都无需重新安排布局。

[在 CI 里检查图的改动](https://iso-topology.beauty/zh/articles/verify-architecture-diagram-changes) · [修改前项目](docs/assets/articles/queue-edit/before.isotopo.json) · [修改后项目](docs/assets/articles/queue-edit/after.isotopo.json) · [图源差异](docs/assets/articles/queue-edit/change.diff) · [验证记录](docs/assets/articles/queue-edit/verification.json) · [复现方法](https://iso-topology.beauty/articles/edit-architecture-diagrams-with-ai)

<a id="在-studio-完成最后的调整"></a>

## 需要精调时，亲手接管画布

在本地 Studio 中打开保存的项目：

```bash
isotopo studio path/to/project.isotopo.json
```

如果使用 npx，而非原生或 npm 全局安装：

```bash
npx --yes --package=@nexusfox88/iso-topology@latest isotopo studio path/to/project.isotopo.json
```

![本地 Studio 的画布、视角切换、属性面板、图源和问题检查入口](docs/assets/studio.png)

移动节点、调整尺寸、修改标签和连线。拖动画布，在等距与俯视视角之间切换。等待保存确认，再让 Agent 读取最新项目继续修改。准备分享时，导出新的 SVG。

也可以直接运行 `isotopo studio`，从内置图开始；如果当前目录已有 `architecture.yaml`，Studio 会打开该文件。

双击节点，选择本地 SVG 或 PNG，即可[换上你们自己的 Logo](https://iso-topology.beauty/zh/guides/studio#换成自己的-logo)。Studio 把图片一起保存在项目里，队友离线打开也能继续编辑。

[Studio 使用指南](https://iso-topology.beauty/guides/studio) · [保留手动布局](https://iso-topology.beauty/guides/preserve-diagram-layout)

## 让视觉结构解释系统结构

用层级和分组表达边界，用图标和统一主题识别组件。以下均为有可编辑图源的现有样例。

### 逐个看清 Agent 应用的组成

[![放大组件标签的 LangChain 架构，包含客户端、模型、运行时、工具、检索和可观测性分组](docs/assets/langchain-app.svg)](docs/assets/langchain-app.svg)

从客户端进入 LangGraph 运行时，再连接模型、工具和检索。LangSmith 的可观测性分组通过单独的虚线相连。更大的节点表面为每个服务名称留出了阅读空间。

[查看 SVG](docs/assets/langchain-app.svg) · [可编辑图源](samples/topology/langchain-app/input.yaml) · [查看湖仓架构](docs/assets/lakehouse-agent.svg)

### 同样可编辑，另一种视觉表达

[![重新绘制并放大标签的 DuckDB 数据仓库架构，保留数据源、摄取、转换、BI 和 AI 分组](docs/assets/duckdb-handdrawn.svg)](docs/assets/duckdb-handdrawn.svg)

DuckDB 样例保留纸张纹理和手绘风格，用更大的标签和清晰分组展示数据来源、摄取、转换、商业智能与 AI。主题改变表达方式，架构仍然可以继续编辑。

[查看 SVG](docs/assets/duckdb-handdrawn.svg) · [可编辑图源](samples/topology/duckdb-handdrawn/input.yaml) · [ClickHouse 分析生态](docs/assets/clickhouse-hub.svg) · [调整图的风格](https://iso-topology.beauty/guides/styling)

## 把架构图留在工作流里

| 保留下来的内容 | 用途 |
| --- | --- |
| **SVG** | 放进 README、文档和设计评审。 |
| **可编辑的 `.isotopo.json` 项目** | 保存图源与布局状态，交给下一次 Agent 或 Studio 会话。 |
| **D2、YAML 或 JSON 图源** | 与代码一起检查、版本管理和评审；完整画布编辑流程使用 YAML。 |
| **诊断结果** | 根据渲染结果辅助检查和修改，不代表对架构设计本身的正确性认证。 |

渲染与 Studio 在本地运行。Coding Agent 使用自己的模型服务和数据策略。PNG 导出需要可选的栅格化工具，详见[导出说明](https://iso-topology.beauty/getting-started/05-publishing)。

<details>
<summary><strong>更喜欢直接写图源？从五行 D2 开始。</strong></summary>

保存为 `scene.d2`：

```d2
user: User { shape: person }
api: API Gateway
db: Database { shape: cylinder }
user -> api: HTTPS
api -> db: query
```

安装 CLI 后运行：

```bash
isotopo render scene.d2 ./out
isotopo serve scene.d2
```

打开 `out/topology.svg`，或打开 `serve` 打印的本地 URL 编辑图源并预览。这些服务是图中的内容，不是安装依赖。

[选择图源格式](https://iso-topology.beauty/guides/choose-format)

</details>

## 接入你的工程流程

| 工作方式 | 入口 |
| --- | --- |
| 给 Coding Agent 配置画图工具 | [客户端接入](https://iso-topology.beauty/zh/guides/agent-clients) · [MCP 参考](https://iso-topology.beauty/agent/MCP) · [Agent Skills](skills/README.md) |
| 在脚本中自动出图 | [CLI 参考](https://iso-topology.beauty/reference/cli) |
| 在 Go 中集成渲染与编辑 | [Go API](https://iso-topology.beauty/reference/api) · [包参考](https://pkg.go.dev/github.com/NexusFox88/iso-topology) |
| 编写完整场景 | [YAML 参考](https://iso-topology.beauty/reference/dsl-yaml) · [Agent 配方](https://iso-topology.beauty/agent/RECIPES) |

## 一起打磨它

带来一个真实系统、一份可复现的图源，或一个值得解决的视觉问题。反馈渲染问题时，请附上图源、预期效果和截图。

[贡献指南](CONTRIBUTING.md) · [工程架构](development/architecture.md) · [测试说明](development/testing.md) · [报告问题](https://github.com/NexusFox88/iso-topology/issues)

Apache-2.0 · [许可证](LICENSE)。第三方素材与品牌标识保留各自适用条款。

[Recorded Codex → Studio → Codex session: projects, checks and limits](https://iso-topology.beauty/agent/skill-session).
