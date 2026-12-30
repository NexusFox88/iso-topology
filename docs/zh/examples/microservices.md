---
title: "异步生成报表 · 任务什么时候才可以标成完成？"
sidebarTitle: "异步生成报表"
description: "提交请求和生成 PDF 分属两个时段。任务获准执行时文件还不存在。如果先把状态改成完成，再写文件，下载者会遇到空窗期。"
---

提交请求和生成 PDF 分属两个时段。任务获准执行时文件还不存在。如果先把状态改成完成，再写文件，下载者会遇到空窗期。

[![异步生成报表](/assets/cases/report-generation.png)](/assets/cases/report-generation.svg)

[下载可编辑模板](/assets/gallery/microservices.yaml) · [复制给 Agent 的修改要求](/zh/guides/start-from-gallery#microservices) · [打开原图](/assets/cases/report-generation.svg)

## 客户第一次拿到的是任务编号

Reports API 验证身份和报表范围，用幂等键创建任务。在同一笔数据库事务中写入任务和待发送事件，提交后再返回编号。负责投递的进程如果在发出事件后、记下成功状态前崩溃，就可能重复投递。Worker 按任务 ID 领取工作，重复消息也要能安全处理。

## 上传成功，状态更新失败怎么办？

黄色路径带来工作，蓝色路径提供本次报表的数据快照。沿红色构建器读到白色对象存储，确认文件写完后，绿色路径才记录 `ready` 和对象引用。上传与更新之间如果中断，按稳定的对象键或任务版本核对已有文件，再决定是否补写状态。

前端轮询同一个任务。API 每次都要复核归属，等待期间返回进度或重试提示。用图里的 `rpt_42` 分别追查任务行、源数据和生成文件，检查下载路径只在文件就绪后开放。

## 在副本里试一次

把 PDF 改成导出对账单。标出写文件和更新状态的先后，保留后台执行与下载两个阶段。

把写文件这一步标成失败。沿状态和下载路径反查，失败分支不应抵达可下载状态。

## 复现这张图

[安装 CLI](/zh/getting-started/01-install)，在下载的模板所在目录执行。将命令中的文件名与下载文件保持一致。

```bash
isotopo validate microservices.yaml
isotopo render microservices.yaml ./out-report
isotopo serve microservices.yaml
```

[在 Studio 里操作](/zh/guides/studio) · [交付两种视图](/zh/guides/deliver) ·

## 将提交和取回拆成两次请求

[提交报表任务](/assets/cases/report-submit.svg) · [图源](/assets/cases/report-submit.json)

提交调用成功时，系统可能刚接收任务。记录它返回的任务 ID。让 Worker 暂时停止，检查 API 是否还能接受任务，队列中的工作能否在恢复后继续。

[取回报表](/assets/cases/report-retrieve.svg) · [图源](/assets/cases/report-retrieve.json)

换一个用户查询同一任务 ID，检查返回范围。对照状态查询与结果下载两条路径，它们都要校验调用者和任务的归属。

[English](/examples/microservices)
