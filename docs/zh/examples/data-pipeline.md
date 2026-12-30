---
title: "数据管道 · 哪些事件能进入报表，哪些必须隔离？"
sidebarTitle: "数据管道"
description: "订单事件先落到原始记录，再经质量检查分成合格和隔离两支。新增消费者时先问清它需要原始数据还是经过检查的结果。"
---

订单事件先落到原始记录，再经质量检查分成合格和隔离两支。新增消费者时先问清它需要原始数据还是经过检查的结果。

[![数据管道](/assets/cases/data-pipeline.png)](/assets/cases/data-pipeline.svg)

[下载可编辑模板](/assets/gallery/data-pipeline.yaml) · [复制给 Agent 的修改要求](/zh/guides/start-from-gallery#data-pipeline) · [打开原图](/assets/cases/data-pipeline.svg)

## 在副本里试一次

沿着质量检查标记合格与隔离分支。确认报表只消费通过检查的数据。

从报表逆向追到入口。若路径绕过质量检查，即使总连接数相同，也需要退回这次修改。

## 复现这张图

## 沿链路逐项核对

| 阶段 | 如何验证 |
|---|---|
| 原始日志 | 能否按标识重放原事件？ |
| 质量检查 | 哪条规则接受或拒绝这条记录？ |
| 隔离区 | 错误原因和原始记录能否对应？ |
| 清洗后的订单 | 同一订单是否只计入一次？ |
| 营收报表 | 口径和刷新时间是否明确？ |
| 风险特征 | 特征是否只使用当时可见的数据？ |

[安装 CLI](/zh/getting-started/01-install)，在下载的模板所在目录执行。将命令中的文件名与下载文件保持一致。

```bash
isotopo validate data-pipeline.yaml
isotopo render data-pipeline.yaml ./out-pipeline
isotopo serve data-pipeline.yaml
```

[在 Studio 里操作](/zh/guides/studio) · [交付两种视图](/zh/guides/deliver) · [English](/examples/data-pipeline)
