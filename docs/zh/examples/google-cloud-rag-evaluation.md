---
title: "Google Cloud RAG · 答案正确，Gemini 看到了正确版本的文档吗？"
sidebarTitle: "Google Cloud RAG"
description: "同一个退货政策可能先后有两个版本。按请求 ID 对照搜索返回的片段、过滤与截断后发给模型的片段，以及最终回答里的引用。新文档进入索引和被本次请求采用是两个检查点。"
---

同一个退货政策可能先后有两个版本。按请求 ID 对照搜索返回的片段、过滤与截断后发给模型的片段，以及最终回答里的引用。新文档进入索引和被本次请求采用是两个检查点。

[![Google Cloud RAG 的两条请求路径](/assets/cloud-traces/google.png)](/assets/cloud-traces/google.svg)

[播放路径演示](/assets/cloud-traces/google.mp4) · [下载可编辑工程](/assets/cloud-traces/google.isotopo.json)

## 在工程里重现问题

先保留答案，只换掉进入提示词的文档版本。用一条单独的评估路径比对期望版本和实际输入。模型答对时，也应能指出用错版本的请求。

[在 Studio 对照两个版本](/zh/guides/studio) · [导出平面图与等距图](/zh/guides/deliver)

[English](/examples/google-cloud-rag-evaluation)
