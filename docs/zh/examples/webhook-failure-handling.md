---
title: "Webhook 失败处理 · 签名错误和重试耗尽应该去同一个地方吗？"
sidebarTitle: "Webhook 失败处理"
description: "收到事件后先验证来源，持久化成功后才能确认接收。签名不合法的请求在入口结束。已经确认接收的事件如果处理失败，走内部重试路径。"
---

收到事件后先验证来源，持久化成功后才能确认接收。签名不合法的请求在入口结束。已经确认接收的事件如果处理失败，走内部重试路径。

[![Webhook 失败处理](/assets/cases/webhook-failure-handling.png)](/assets/cases/webhook-failure-handling.svg)

[下载可编辑模板](/assets/gallery/webhook-recovery.yaml) · [复制给 Agent 的修改要求](/zh/guides/start-from-gallery#webhook-recovery) · [打开原图](/assets/cases/webhook-failure-handling.svg)

## 在副本里试一次

替换事件提供方，把签名拒绝与处理失败分开，持久化以后才确认接收。

分别模拟签名错误和下游超时。只有后者应该进入重试，重放同一个事件时再核对幂等键。

[在 Studio 里操作](/zh/guides/studio) · [交付两种视图](/zh/guides/deliver) · [English](/examples/webhook-failure-handling)
