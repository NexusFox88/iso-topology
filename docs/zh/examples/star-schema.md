---
title: "星型模型 · 同一笔销售由哪些维度描述？"
sidebarTitle: "星型模型"
description: "先写清一行事实代表一笔销售还是一条商品明细，再看四个维度的关联键。维度描述这条事实的时间、商品、客户和门店。"
---

先写清一行事实代表一笔销售还是一条商品明细，再看四个维度的关联键。维度描述这条事实的时间、商品、客户和门店。

[![星型模型](/assets/cases/star-schema.png)](/assets/cases/star-schema.svg)

[下载可编辑模板](/assets/gallery/star-schema.yaml) · [复制给 Agent 的修改要求](/zh/guides/start-from-gallery#star-schema) · [打开原图](/assets/cases/star-schema.svg)

## 在副本里试一次

为销售增加一个门店属性。保留事实表粒度，检查维度表和事实表之间的键。

把门店所在城市补到门店维度。确认事实表仍然只通过门店键关联，汇总前后的事实行数需要用数据校验。

[在 Studio 里操作](/zh/guides/studio) · [交付两种视图](/zh/guides/deliver) · [English](/examples/star-schema)
