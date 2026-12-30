---
title: "雪花模型 · 从销售追到品类，需要几次连接？"
sidebarTitle: "雪花模型"
description: "从销售事实沿商品维度再到品类，地理层次则通过门店继续向外。多一层关系使维护独立属性更方便，也会给查询增加一次连接。"
---

从销售事实沿商品维度再到品类，地理层次则通过门店继续向外。多一层关系使维护独立属性更方便，也会给查询增加一次连接。

[![雪花模型](/assets/cases/snowflake-schema.png)](/assets/cases/snowflake-schema.svg)

[下载可编辑模板](/assets/gallery/snowflake-schema.yaml) · [复制给 Agent 的修改要求](/zh/guides/start-from-gallery#snowflake-schema) · [打开原图](/assets/cases/snowflake-schema.svg)

## 在副本里试一次

为产品类别增加一个属性，保留商品与类别之间的关系，检查事实表没有新增捷径。

比较星型模型里的同一个查询。从事实表出发数一遍到达品类所需的连接，检查是否意外增加了第二条关联路径。

[在 Studio 里操作](/zh/guides/studio) · [交付两种视图](/zh/guides/deliver) · [English](/examples/snowflake-schema)
