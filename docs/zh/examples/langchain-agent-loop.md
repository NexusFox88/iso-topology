---
title: "LangChain 与检查点 · 工具返回结果后，谁来决定下一步？"
sidebarTitle: "LangChain 与检查点"
description: "读图时先从模型找到工具调用，再沿返回线回到下一次推理。一次请求可能绕行多次。检查点保存的是可供恢复的状态，不能代替工具本身的执行结果。"
---

读图时先从模型找到工具调用，再沿返回线回到下一次推理。一次请求可能绕行多次。检查点保存的是可供恢复的状态，不能代替工具本身的执行结果。

[![LangChain 与检查点](/assets/cases/langchain-agent-loop.png)](/assets/cases/langchain-agent-loop.svg)

[下载可编辑模板](/assets/gallery/langchain-agent-loop.yaml) · [复制给 Agent 的修改要求](/zh/guides/start-from-gallery#langchain-agent-loop) · [打开原图](/assets/cases/langchain-agent-loop.svg)

## 在副本里试一次

加入检索工具。保持工具结果回到模型的循环，保留会话状态和检查点边界。

让检索工具返回空结果，标出应当继续的分支。确认恢复会话时仍能找到先前的状态。

[在 Studio 里操作](/zh/guides/studio) · [交付两种视图](/zh/guides/deliver) · [English](/examples/langchain-agent-loop)
