---
title: "LangChain 应用的系统边界"
sidebarTitle: "LangChain 应用的系统边界"
description: "把客户端、运行时、记忆和工具分开放。先找到用户请求，再沿调用关系找到真正执行工具的组件。"
---

把客户端、运行时、记忆和工具分开放。先找到用户请求，再沿调用关系找到真正执行工具的组件。

[![LangChain 应用的系统边界](/assets/langchain-app.png)](/assets/langchain-app.svg)

[下载完整图源](https://raw.githubusercontent.com/NexusFox88/iso-topology/main/samples/topology/langchain-app/input.yaml)。保存为 `input.yaml` 后，在同一目录运行下面的命令。

```sh
isotopo design input.yaml draft
isotopo studio draft/project.isotopo.json
```

## 从一次工具调用读懂六个分区

从客户端和 API 进入 `runtime`，先看 Agent 和记忆。接着沿实线分别找模型提供方、检索和工具或 MCP 服务。LangSmith 使用虚线，表示观测关系。排查调用失败时，先检查实际执行的路径，再看哪些观测记录可以解释失败。

[完整 YAML](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/langchain-app/input.yaml) 使用两列布局和 26 单位的基础字号。`heroBlue` 与 `trayHero` 让运行时从模型、检索和工具容器中突出。移动分组后要检查侧面锚点，避免工具、检索和观测三处连接挤在一起。

## 改成自己的运行时

先复制图源，再改 `agent` 的显示名。删除 `models` 中未使用的提供方以及引用它们的连接，按真实边界调整检索和工具。每轮只动一组，检查标签、连线和告警。Studio 会把可解析的改动写回绑定文件。这个样例只描述组件关系，运行它不会启动 LangChain 服务。

## 做一次改动

把检索工具换成你自己的服务。检查调用和返回是否都穿过正确的边界。需要展开一次请求时，继续看[执行循环](/zh/examples/langchain-agent-loop)。

[检查连线与端口](/zh/guides/connections) · [保留手动布局](/zh/guides/preserve-diagram-layout)

## 复现这张图

下面使用仓库中的原始样例。先在空目录取得代码并构建工具，再复制图源。保留原始文件以便检查修改前后的路径。

```bash
git clone https://github.com/NexusFox88/iso-topology
cd iso-topology
git rev-parse HEAD   # record this revision if you need to reproduce it later
go build -o isotopo ./cmd/isotopo
./isotopo render samples/topology/langchain-app/input.yaml ./out-langchain-app
```

```bash
cp samples/topology/langchain-app/input.yaml my-architecture.yaml
./isotopo serve my-architecture.yaml
```

```bash
./isotopo validate my-architecture.yaml
./isotopo render my-architecture.yaml ./out-custom
```

需要 PNG 时，安装 resvg 后按实际展示宽度导出。

```bash
resvg --width 1400 out-custom/topology.svg out-custom/topology.png
```

[English](/examples/langchain-agent-architecture)
