---
title: "湖仓与模型服务 · 训练数据和在线请求在哪里分开？"
sidebarTitle: "湖仓与模型服务"
description: "先看批量和实时数据进入哪一层，再沿模型版本追踪到服务。训练读取历史数据，在线请求访问已部署的模型。分别标注这两类依赖能解释为何重新训练后预测没有立即改变。"
---

先看批量和实时数据进入哪一层，再沿模型版本追踪到服务。训练读取历史数据，在线请求访问已部署的模型。分别标注这两类依赖能解释为何重新训练后预测没有立即改变。

[![湖仓与模型服务](/assets/lakehouse-agent.png)](/assets/lakehouse-agent.svg)

[下载可编辑模板](/assets/gallery/lakehouse-serving.yaml) · [复制给 Agent 的修改要求](/zh/guides/start-from-gallery#lakehouse-serving) · [打开原图](/assets/lakehouse-agent.svg)

## 在副本里试一次

增加一个批量数据源，保留训练与服务之间的边界，检查在线请求不会经过训练任务。

更新训练任务但保留线上版本。比较两个工程，确认服务的版本引用没有被自动改写。

## 复现这张图

## 沿链路逐项核对

| 环节 | 要追踪的对象 |
|---|---|
| 数据接入 | 输入系统和采集批次 |
| 湖仓 | 清洗版本、训练集与表快照 |
| 推理服务 | 部署模型、版本和响应 |
| Agent 应用 | 请求、工具调用与返回的结果 |

[安装 CLI](/zh/getting-started/01-install)，在下载的模板所在目录执行。将命令中的文件名与下载文件保持一致。

```bash
isotopo validate lakehouse-serving.yaml
isotopo serve lakehouse-serving.yaml
```

[在 Studio 里操作](/zh/guides/studio) · [交付两种视图](/zh/guides/deliver) · [English](/examples/lakehouse-model-serving)
