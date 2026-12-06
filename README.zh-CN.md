<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/wordmark-dark.svg">
    <img src="docs/assets/wordmark-light.svg" alt="iso-topology" width="240" height="50">
  </picture>
</div>

<h1 align="center">说出你的架构。<br>让 Agent 画出来。</h1>

<p align="center">给现有 Agent 一段提示词，完成安装并看到架构图。<br>接着对话修改，或打开 Studio 微调。</p>

<p align="center">
  <a href="#让-agent-安装并出图"><strong>复制安装出图提示词</strong></a> ·
  <a href="https://iso-topology.mintlify.site/zh/quickstart#first-time-install-iso-topology">手动安装与接入</a> ·
  <a href="https://iso-topology.mintlify.site/gallery">浏览案例</a> ·
  <a href="README.md">English</a>
</p>

[![从可编辑 YAML 渲染的 ClickHouse 分析架构](docs/assets/clickhouse-hub.svg)](samples/topology/clickhouse-hub/input.yaml)

<p align="center"><sub>ClickHouse 分析架构 · 由 iso-topology 渲染 · <a href="samples/topology/clickhouse-hub/input.yaml">完整源码</a></sub></p>

**iso-topology 是为现有 Coding Agent 提供本地绘图能力的开源架构图工具。** Agent 完成安装、创建图源并出图；你描述需求，看到图，再接着改。可编辑项目和 SVG 留在本地，便于随代码维护。

## 让 Agent 安装并出图

在本地项目或放图的文件夹里，把下面这段发到 **Agent 的聊天框**。它需要能运行本地命令和保存文件；你可以替换其中的架构需求。

```text
请在这台电脑上安装 iso-topology，并用它帮我画一张知识库问答架构图：
文档导入、分块、向量索引；用户提问后检索相关内容，生成带引用的回答。
官方安装说明：https://iso-topology.mintlify.site/getting-started/01-install
请你完成安装检查、绘图和检查结果，把图片与可编辑项目保存在当前文件夹，
给我能直接打开的图片链接。不要只返回安装说明或源码。
```

**你应得到可打开的图片链接和可编辑项目。** 无需先配置 MCP 或手写 YAML；第一张图可以由 Agent 直接调用 CLI 完成。沿用现有 Agent 的模型账号，按客户端提示允许本地操作即可。例子中的组件只是画图对象，无需部署。

[完整快速开始](https://iso-topology.mintlify.site/zh/quickstart) · [希望自己安装？](https://iso-topology.mintlify.site/zh/quickstart#first-time-install-iso-topology)

## 在同一个项目上继续改

在同一段对话里接着说：

> 加一个回答缓存，画清楚缓存命中时如何跳过检索。保留已有组件，更新刚才保存的图。

想亲手微调时：

> 把这张图在本地 Studio 打开，我想自己微调一下。

打开 Agent 返回的本地链接，拖节点、改名称或调整连线。等待 **Auto-saved to file（已自动保存）** 后，回到 Agent：

> 重新读取 Studio 刚保存的项目。保留我改的名称和位置，再补一个可观测性组件，更新图片。

[观看 65 秒图源交接演示](https://iso-topology.mintlify.site/zh/guides/edit-ai-generated-diagrams)：实际 Agent 运行与浏览器截图，附四个阶段的图源下载。

## 手动安装与接入

不想让 Agent 安装？打开 **[手动安装与接入](https://iso-topology.mintlify.site/zh/quickstart#first-time-install-iso-topology)**，先运行 macOS / Linux 或 Windows 安装命令，再连接你现有的 Agent。原生安装无需 Go。

- **沿用现有客户端：** Codex、Claude Code、Cursor、Gemini CLI 等都有接入说明；也提供不预设客户端的通用本地 MCP 配置，以及无需 MCP 的 CLI 路径。[全部接入方式](https://iso-topology.mintlify.site/zh/guides/agent-clients)。
- **选择其他安装方式：** [原生压缩包、版本固定的 npx 包与 Go 安装](https://iso-topology.mintlify.site/zh/getting-started/01-install)。
- **只想使用 Studio：** 安装后运行 `isotopo studio`。它只在当前目录缺少 `architecture.yaml` 时创建示例，不覆盖已有文件。

## 也可以从五行代码开始

保存为 `scene.d2`：

```d2
user: User { shape: person }
api: API Gateway
db: Database { shape: cylinder }
user -> api: HTTPS
api -> db: query
```

通过上面的手动入口安装 CLI 后运行：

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
