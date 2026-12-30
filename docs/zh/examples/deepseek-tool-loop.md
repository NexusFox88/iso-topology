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

## 复现这张图

[安装 CLI](/zh/getting-started/01-install)，在下载的模板所在目录执行。将命令中的文件名与下载文件保持一致。

```bash
isotopo validate deepseek-tool-loop.yaml
isotopo render deepseek-tool-loop.yaml ./out-deepseek-tool-loop
isotopo serve deepseek-tool-loop.yaml
```

[在 Studio 里操作](/zh/guides/studio) · [交付两种视图](/zh/guides/deliver) ·

## 分开记录决定和执行

为每次模型返回的工具调用保留调用标识，在应用侧按标识记录参数校验、执行和结果回传。模型给出调用建议后，运行时仍要核查权限。测试时让工具返回一次失败，再检查失败结果有没有被关联到原调用。若重试会产生副作用，先核实幂等条件和终止规则。

[English](/examples/deepseek-tool-loop)
