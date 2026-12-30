---
title: "DeepSeek 工具调用 · 模型提出调用请求之后，谁真正执行工具？"
sidebarTitle: "DeepSeek 工具调用"
description: "模型返回工具调用请求，宿主应用检查参数并执行，结果回到下一次模型请求。区分发起请求和执行调用，可以准确标出权限检查与失败处理的位置。"
---

模型返回工具调用请求，宿主应用检查参数并执行，结果回到下一次模型请求。区分发起请求和执行调用，可以准确标出权限检查与失败处理的位置。

[![DeepSeek 工具调用](/assets/cases/deepseek-tool-loop.png)](/assets/cases/deepseek-tool-loop.svg)

[下载可编辑模板](/assets/gallery/deepseek-tool-loop.yaml) · [复制给 Agent 的修改要求](/zh/guides/start-from-gallery#deepseek-tool-loop) · [打开原图](/assets/cases/deepseek-tool-loop.svg)

## 在副本里试一次

为工具调用增加失败返回路径，保留宿主执行和模型继续回答的边界。

模拟工具超时。把错误返回到宿主，检查图中没有一条绕过宿主直接访问工具的捷径。

[在 Studio 里操作](/zh/guides/studio) · [交付两种视图](/zh/guides/deliver) · [English](/examples/deepseek-tool-loop)
