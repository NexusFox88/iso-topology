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

[在 Studio 里操作](/zh/guides/studio) · [交付两种视图](/zh/guides/deliver) · [English](/examples/data-pipeline)
