<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/wordmark-dark.svg">
    <img src="docs/assets/wordmark-light.svg" alt="iso-topology" width="240" height="50">
  </picture>
</div>

<h1 align="center">架构看得见。<br>源码留得住。</h1>

<p align="center">开源架构图工具，图源随代码维护。<br>等距或俯视，让 Agent 与你继续编辑。</p>

<p align="center">
  <a href="https://nexusfox88.github.io/iso-topology/"><strong>免安装试用</strong></a> ·
  <a href="https://iso-topology.mintlify.site/zh/getting-started/00-onboarding">从 AI Agent 开始</a> ·
  <a href="https://iso-topology.mintlify.site/zh/quickstart">使用命令行</a> ·
  <a href="https://iso-topology.mintlify.site/gallery">浏览案例</a> ·
  <a href="README.md">English</a>
</p>

[![从可编辑 YAML 渲染的 ClickHouse 分析架构](docs/assets/clickhouse-hub.svg)](samples/topology/clickhouse-hub/input.yaml)

<p align="center"><sub>ClickHouse 分析架构 · 由 iso-topology 渲染 · <a href="samples/topology/clickhouse-hub/input.yaml">完整源码</a></sub></p>

**iso-topology 是开源架构图工具，可将 D2、YAML 或 JSON 转为等距或俯视 SVG。**
自己编写图源，或让 Agent 起稿，再用本地 Studio 调整 YAML，与项目代码一起维护。
Go CLI、库、浏览器演示和七个 MCP 工具共用同一套渲染引擎。

- **源码属于你。** 文本文件、本地 SVG 渲染，以及可在 Git 中审查的修改。
- **Agent 能检查自己的结果。** 查询能力、读取结构化诊断、修复源码、查看整图和局部预览。
- **细节可以继续打磨。** 自动布局生成初稿，分组、主题、路由和可视化编辑完成后续调整。

[观看 65 秒图源交接演示](https://iso-topology.mintlify.site/zh/guides/edit-ai-generated-diagrams)：实际 Agent 运行与浏览器截图，附四个阶段的 YAML 下载。

## 从你的任务开始

| 你想做什么 | 入口 |
| --- | --- |
| 不安装软件，先改一张图 | [浏览器演示](https://nexusfox88.github.io/iso-topology/)：修改模板，下载 YAML 与 SVG；无需账号或模型 API Key |
| 选择合适的开源架构图工具 | [工作流选型指南](https://iso-topology.mintlify.site/zh/guides/open-source-architecture-diagram-tools)：画布、文本图与 C4 模型的区别 |
| 根据代码仓库整理架构图 | [从代码到架构图](https://iso-topology.mintlify.site/zh/guides/architecture-diagrams-from-code)：先确认依据，再建模和渲染 |
| 让 README 图片跟随图源更新 | [可运行的 CI 示例](https://github.com/NexusFox88/iso-topology-diagrams-example)：修改图源、审阅 SVG、合并后更新 |

浏览器演示支持最多 40 个节点、64 KiB 的 YAML 图源，首次压缩引擎下载约 9 MB。
完整编辑流程使用本地 Studio。[本地渲染与数据边界](https://iso-topology.mintlify.site/zh/guides/local-rendering-and-data)。

## 从 Agent 开始

使用支持 MCP 的客户端，配合[预编译 CLI/MCP 二进制](https://iso-topology.mintlify.site/getting-started/01-install#prebuilt-cli-and-mcp-server-no-go-required)（无需 Go），或用 **Go 1.25+** 构建当前文档版本：

```bash
go install github.com/NexusFox88/iso-topology/cmd/isotopo@latest
go install github.com/NexusFox88/iso-topology/cmd/isotopo-mcp@latest
```

Claude Code 可运行：

```bash
claude mcp add isotopo -- isotopo-mcp
```

然后给 Agent 一个具体任务：

> 用浅色风格和 YAML 画 User → API Gateway → Database。先读取 iso_capabilities，
> 校验源码并检查结果。将源码保存为 diagrams/architecture/input.yaml，
> 渲染到 diagrams/architecture。返回 SVG、源码路径和未解决的问题。

接着说“在网关旁边加一个缓存”。Agent 修改同一份源码，检查后重新渲染。
自动修复支持 YAML；修复后的工具调用应继续使用返回的新源码。

[客户端连接与第一张图](https://iso-topology.mintlify.site/zh/getting-started/00-onboarding) ·
[七工具工作流（英文）](https://iso-topology.mintlify.site/agent/workflow) ·
[提供给 Agent 的文档索引](https://iso-topology.mintlify.site/llms.txt)

## 也可以从五行代码开始

保存为 `scene.d2`：

```d2
user: User { shape: person }
api: API Gateway
db: Database { shape: cylinder }
user -> api: HTTPS
api -> db: query
```

安装上面的 CLI 后运行：

```bash
isotopo render scene.d2 ./out
isotopo serve scene.d2
```

打开 `out/topology.svg` 查看结果，或访问 `serve` 打印的本地 URL，编辑源码并预览修改。
D2 适合快速描述关系；完整的可视化编辑和自动修复流程使用 YAML。

README 和文档跟随 `main`；`@latest` 安装最新标签，可能落后于文档。
需要可复现构建时固定已验证的提交。[安装与 PATH 帮助](https://iso-topology.mintlify.site/zh/getting-started/01-install)。

## 在 Studio 完成最后的调整

```bash
isotopo serve diagrams/architecture/input.yaml
```

![Studio 中的架构图、可编辑源码和本地保存状态](docs/assets/studio.png)

移动节点、修改标签与样式、调整连线，并对比等距和俯视视图。
交回 Agent 的仍然是同一份源码。

**本地编辑会自动保存。** Studio 将可解析的非空修改写入绑定文件。
实验前保留 Git 版本；要更新已有导出目录，需要再次渲染。
Agent 接手前应重新读取已保存的文件。

[Studio 使用指南](https://iso-topology.mintlify.site/zh/guides/studio) ·
[源码与保存机制（英文）](https://iso-topology.mintlify.site/concepts/source-and-layout)

## 一套引擎，多种视觉表达

<table>
  <tr>
    <td width="50%"><a href="samples/topology/duckdb-handdrawn/input.yaml"><img src="docs/assets/duckdb-handdrawn.svg" alt="纸张质感与手绘风格的 DuckDB 架构"></a></td>
    <td width="50%"><a href="samples/topology/lakehouse-agent/input.yaml"><img src="docs/assets/lakehouse-agent.svg" alt="以分层分组表达的湖仓与 AI Agent 架构"></a></td>
  </tr>
  <tr>
    <td><strong>DuckDB · 纸与墨</strong><br><a href="samples/topology/duckdb-handdrawn/input.yaml">查看源码 →</a></td>
    <td><strong>Lakehouse · 层次与系统</strong><br><a href="samples/topology/lakehouse-agent/input.yaml">查看源码 →</a></td>
  </tr>
</table>

用形状、分组、相对定位和自动布局组织结构，再用主题、语义角色、图标、逐面填色与连线路径调整表现。
当复杂图需要更清晰的关系表达时，可以切换为俯视投影。

[完整图库（英文）](https://iso-topology.mintlify.site/gallery) ·
[格式与布局](https://iso-topology.mintlify.site/zh/guides/build) ·
[能力与限制（英文）](https://iso-topology.mintlify.site/concepts/features-and-limits)

核心 SVG 渲染在本地运行，不需要浏览器；PNG 快照和 PDF 转换需要外部工具。
诊断可以帮助改善图形，但不能证明系统架构正确。发布前请检查实际结果。

## 接入你的工作流

| 你的任务 | 从这里开始 |
| --- | --- |
| 在应用中嵌入渲染与编辑 | [Go API](https://iso-topology.mintlify.site/reference/api) · [Go Reference](https://pkg.go.dev/github.com/NexusFox88/iso-topology) |
| 自动化生成架构图 | [CLI 参考](https://iso-topology.mintlify.site/reference/cli) |
| 连接 Agent | [MCP 参考](https://iso-topology.mintlify.site/agent/MCP) · [Agent Skills](skills/README.md) |
| 掌握场景格式 | [YAML 参考](https://iso-topology.mintlify.site/reference/dsl-yaml) · [Recipes](https://iso-topology.mintlify.site/agent/RECIPES) |

上表中的深入参考目前为英文。

## 参与项目

欢迎提交问题、可复现的场景和 Pull Request。报告视觉问题时，请附上源码、预期结果和截图。
提交代码前运行 `go test ./...`；Golden SVG 样例用于检测渲染变化。

[开发指南](CONTRIBUTING.md) · [报告问题](https://github.com/NexusFox88/iso-topology/issues) · [中文文档](https://iso-topology.mintlify.site/zh)

Apache-2.0 · [许可证](LICENSE)。第三方素材与品牌标识遵守各自适用条款。

## 安装与启动

[原生安装器与 npx 入口](https://iso-topology.mintlify.site/zh/getting-started/01-install)无需 Go 或模型 API Key。安装后运行 `isotopo doctor` 自检，运行 `isotopo studio` 打开本地编辑器；已有架构文件不会被覆盖。
