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

[在 Studio 里操作](/zh/guides/studio) · [交付两种视图](/zh/guides/deliver) · [English](/examples/rag-pipeline)
