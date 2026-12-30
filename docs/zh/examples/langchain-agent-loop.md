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

## 复现这张图

[安装 CLI](/zh/getting-started/01-install)，在下载的模板所在目录执行。将命令中的文件名与下载文件保持一致。

```bash
isotopo validate langchain-agent-loop.yaml
isotopo render langchain-agent-loop.yaml ./out-langchain-agent-loop
isotopo serve langchain-agent-loop.yaml
```

[在 Studio 里操作](/zh/guides/studio) · [交付两种视图](/zh/guides/deliver) ·

## 在工具返回处中断一次

检查点分别记录会话标识、上次完成的步骤与尚未交回模型的工具结果。让流程在工具调用完成后暂停，再从最近检查点恢复。先核对有没有重复执行已经成功的工具，再检查模型是否读到了同一个调用的返回值。对有副作用的操作应另外设置去重和人工确认。

[English](/examples/langchain-agent-loop)
