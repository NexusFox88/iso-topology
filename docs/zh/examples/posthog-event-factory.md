---
title: "PostHog 事件分析 · 为什么看得见事件却看不到会话回放？"
sidebarTitle: "PostHog 事件分析"
description: "沿着一次点击跟踪分析事件，再回到浏览器追踪回放数据。事件计数增长只能说明分析链路可用。回放有自己的采集与存储，功能开关还有独立的求值过程。"
---

沿着一次点击跟踪分析事件，再回到浏览器追踪回放数据。事件计数增长只能说明分析链路可用。回放有自己的采集与存储，功能开关还有独立的求值过程。

[![PostHog 事件分析](/assets/cases/posthog-event-factory.png)](/assets/cases/posthog-event-factory.svg)

[下载可编辑模板](/assets/gallery/posthog-event-factory.yaml) · [复制给 Agent 的修改要求](/zh/guides/start-from-gallery#posthog-event-factory) · [打开原图](/assets/cases/posthog-event-factory.svg)

## 在副本里试一次

把一个 Web 事件源换成移动端。检查分析写入、回放存储和功能开关三条路径仍然独立。

在回放存储前标记故障。检查图中已有的分析数据还能不能被查询，并写出需要单独确认的开关依赖。

[在 Studio 里操作](/zh/guides/studio) · [交付两种视图](/zh/guides/deliver) · [English](/examples/posthog-event-factory)
