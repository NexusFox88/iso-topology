---
title: "异步生成报表 · 任务什么时候才可以标成完成？"
sidebarTitle: "异步生成报表"
description: "提交请求和生成 PDF 分属两个时段。任务获准执行时文件还不存在。如果先把状态改成完成，再写文件，下载者会遇到空窗期。"
---

提交请求和生成 PDF 分属两个时段。任务获准执行时文件还不存在。如果先把状态改成完成，再写文件，下载者会遇到空窗期。

[![异步生成报表](/assets/cases/report-generation.png)](/assets/cases/report-generation.svg)

[下载可编辑模板](/assets/gallery/microservices.yaml) · [复制给 Agent 的修改要求](/zh/guides/start-from-gallery#microservices) · [打开原图](/assets/cases/report-generation.svg)

## 在副本里试一次

把 PDF 改成导出对账单。标出写文件和更新状态的先后，保留后台执行与下载两个阶段。

把写文件这一步标成失败。沿状态和下载路径反查，失败分支不应抵达可下载状态。

[在 Studio 里操作](/zh/guides/studio) · [交付两种视图](/zh/guides/deliver) · [English](/examples/microservices)
