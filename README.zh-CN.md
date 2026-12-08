<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/wordmark-dark.svg">
    <img src="docs/assets/wordmark-light.svg" alt="iso-topology" width="240" height="50">
  </picture>
</div>

<h1 align="center">架构变了，图也能接着改。</h1>

<p align="center">把系统描述变成有层次的架构图。<br>让 Agent 继续修改，或在 Studio 亲手调整，把项目和代码一起留下。</p>

<p align="center">
  <a href="#让-agent-安装并出图"><strong>画第一张图</strong></a> ·
  <a href="https://iso-topology.mintlify.site/zh/getting-started/01-install">安装</a> ·
  <a href="https://iso-topology.mintlify.site/gallery">示例</a> ·
  <a href="README.md">English</a>
</p>

[![从可编辑 YAML 渲染的 ClickHouse 分析架构](docs/assets/clickhouse-hub.svg)](samples/topology/clickhouse-hub/input.yaml)

<p align="center"><sub>ClickHouse 分析架构 · 由 iso-topology 渲染 · <a href="samples/topology/clickhouse-hub/input.yaml">完整源码</a></sub></p>

**iso-topology 把 D2、YAML 和 JSON 转成可编辑的 2.5D 架构图。** 用它为 README 配图、讨论设计方案，或向同事讲清系统如何工作。工具在本地运行，提供 CLI、供 Coding Agent 调用的 MCP 工具、浏览器中的 Studio 编辑器，以及 Go 库。

- **讲清结构。** 用等距或俯视视图展示服务、分组和多个实例。
- **接着修改。** 让 Agent 增加队列，在 Studio 移动节点，再从保存的项目继续。
- **随代码维护。** 把图源放进 Git 一起评审，导出 SVG 放进文档。

## 让 Agent 安装并出图

在本地项目文件夹中打开 Coding Agent。它需要能运行命令、读写文件。把下面这段发给它，也可以换成你自己的系统：

```text
请按官方说明安装 iso-topology：
https://iso-topology.mintlify.site/zh/getting-started/01-install

画一张知识库问答架构图：文档导入、分块、建立索引；
用户提问后检索相关内容，生成带引用的回答。
检查成图，把 SVG 和可编辑的 .isotopo.json 项目保存到当前文件夹，
给我这两个文件的链接。
```

打开返回的 SVG 查看结果，保留项目供下一次修改。Agent 可以直接调用 CLI；支持 MCP 的客户端也可以按[接入说明](https://iso-topology.mintlify.site/zh/guides/agent-clients)配置工具。

[完整快速开始](https://iso-topology.mintlify.site/zh/quickstart)

<a id="在-studio-完成最后的调整"></a>

## 在同一个项目上继续改

在同一段对话里接着说：

> 加一个回答缓存，画清楚缓存命中时如何跳过检索，保留已有组件。

接着在 Studio 打开保存的项目：

```bash
isotopo studio path/to/project.isotopo.json
```

此命令适用于原生或 npm 全局安装；若 Agent 使用 npx，请使用它返回的完整启动命令，或参照下方手动安装。

![Studio 中的架构图、可编辑源码和本地保存状态](docs/assets/studio.png)

打开终端打印的本地 URL。移动节点、修改名称、调整连线，等待保存确认。让 Agent 接手时，先请它读取刚保存的项目；准备分享时，再导出最新的 SVG。

[Studio 使用指南](https://iso-topology.mintlify.site/zh/guides/studio) · [保留手动布局（英文）](https://iso-topology.mintlify.site/guides/preserve-diagram-layout) · [试着增加队列（英文）](https://iso-topology.mintlify.site/articles/edit-architecture-diagrams-with-ai)

## 手动安装与接入

已有 Node 20+ 和系统 tar？在终端安装最新版本：

```bash
npm install -g @nexusfox88/iso-topology@latest
isotopo doctor
```

之后可直接运行本文的 `isotopo` 命令。不想全局安装时，使用 `npx --yes --package=@nexusfox88/iso-topology@latest isotopo studio path/to/project.isotopo.json` 打开 Agent 保存的项目。没有 Node 时选择下面的原生安装。

在 macOS、Linux 或 Windows 上[安装原生 CLI](https://iso-topology.mintlify.site/zh/getting-started/01-install)，然后运行：

```bash
isotopo doctor
isotopo studio
```

打开终端打印的本地 URL，开始编辑入门示例。如果当前文件夹已有 `architecture.yaml`，Studio 会使用这个文件。

安装指南也提供 **npx** 和 **Go** 安装方式。连接 Codex、Claude Code、Cursor 等 Agent 时，按[客户端接入说明](https://iso-topology.mintlify.site/zh/guides/agent-clients)操作。

## 也可以从五行代码开始

保存为 `scene.d2`：

```d2
user: User { shape: person }
api: API Gateway
db: Database { shape: cylinder }
user -> api: HTTPS
api -> db: query
```

用已安装的 CLI 渲染：

```bash
isotopo render scene.d2 ./out
isotopo serve scene.d2
```

图片位于 `out/topology.svg`。打开 `serve` 打印的本地 URL，可以编辑源码并预览修改。D2 适合简洁地描述关系；需要完整画布编辑时，使用 YAML。

[格式与布局](https://iso-topology.mintlify.site/zh/guides/build) · [发布到 README（英文）](https://iso-topology.mintlify.site/getting-started/05-publishing)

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

用分组和层次讲清归属，用图标标识服务，用统一主题保持风格。连线密集时，可以切换为俯视图。

[浏览图库（英文）](https://iso-topology.mintlify.site/gallery) · [构图与样式](https://iso-topology.mintlify.site/zh/guides/build) · [导出 SVG、PNG 或 PDF（英文）](https://iso-topology.mintlify.site/getting-started/05-publishing)

## 接入你的工作流

| 你的任务 | 从这里开始 |
| --- | --- |
| 在应用中嵌入渲染与编辑 | [Go API](https://iso-topology.mintlify.site/reference/api) · [Go Reference](https://pkg.go.dev/github.com/NexusFox88/iso-topology) |
| 自动化生成架构图 | [CLI 参考](https://iso-topology.mintlify.site/reference/cli) |
| 连接 Agent | [MCP 参考](https://iso-topology.mintlify.site/agent/MCP) · [Agent Skills](skills/README.md) · [Glama 工具目录](https://glama.ai/mcp/servers/NexusFox88/iso-topology) |
| 掌握场景格式 | [YAML 参考](https://iso-topology.mintlify.site/reference/dsl-yaml) · [Recipes](https://iso-topology.mintlify.site/agent/RECIPES) |

上表中的深入参考目前为英文。

## 参与项目

欢迎提交问题、可复现的场景和 Pull Request。报告视觉问题时，请附上源码、预期结果和截图。
提交代码前运行 `go test ./...`；Golden SVG 样例用于检测渲染变化。

[开发指南](CONTRIBUTING.md) · [测试覆盖率](development/testing.md#public-statement-coverage) · [报告问题](https://github.com/NexusFox88/iso-topology/issues) · [中文文档](https://iso-topology.mintlify.site/zh)

Apache-2.0 · [许可证](LICENSE)。第三方素材与品牌标识遵守各自适用条款。
