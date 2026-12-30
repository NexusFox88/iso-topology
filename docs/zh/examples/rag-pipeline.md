---
title: "文档检索与回答 · 回答过时，先查文档更新还是在线检索？"
sidebarTitle: "文档检索与回答"
description: "文档变化时，沿分块、嵌入和写入索引追踪版本。收到问题时，从检索结果反查本次请求使用了哪些片段。两条链在索引相遇，更新时间可能不同。"
---

文档变化时，沿分块、嵌入和写入索引追踪版本。收到问题时，从检索结果反查本次请求使用了哪些片段。两条链在索引相遇，更新时间可能不同。

[![文档检索与回答](/assets/cases/rag-glass.png)](/assets/cases/rag-glass.svg)

[下载可编辑模板](/assets/gallery/rag-two-paths.yaml) · [复制给 Agent 的修改要求](/zh/guides/start-from-gallery#rag-two-paths) · [打开原图](/assets/cases/rag-glass.svg)

## 在副本里试一次

加一份文档来源，检查它只进入索引构建链，在线请求不应直接访问原文件。

选一个旧答案，记录索引中的版本、检索到的片段和发给模型的内容。找出第一次出现差异的位置。

## 复现这张图

[安装 CLI](/zh/getting-started/01-install)，在下载的模板所在目录执行。将命令中的文件名与下载文件保持一致。

```bash
isotopo validate rag-two-paths.yaml
isotopo render rag-two-paths.yaml ./out-rag
isotopo serve rag-two-paths.yaml
```

```bash
isotopo render --projection top rag-two-paths.yaml ./out-rag-plan
```

[在 Studio 里操作](/zh/guides/studio) · [交付两种视图](/zh/guides/deliver) ·

## 用一次回答核对两条路径

打开[完整图源](/assets/cases/rag-glass.json)，从文档向索引追踪切分、向量化与写入，再从问题向模型追踪召回与回答。把同一个片段的版本记录在检索返回与模型输入里，检查中间有没有过滤或截断。[用四个对照样本排查](/zh/examples/google-cloud-rag-evaluation)。

[English](/examples/rag-pipeline)
