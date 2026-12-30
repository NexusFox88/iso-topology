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

## 做一次改动

把检索工具换成你自己的服务。检查调用和返回是否都穿过正确的边界。需要展开一次请求时，继续看[执行循环](/zh/examples/langchain-agent-loop)。

[检查连线与端口](/zh/guides/connections) · [保留手动布局](/zh/guides/preserve-diagram-layout)

[English](/examples/langchain-agent-architecture)
