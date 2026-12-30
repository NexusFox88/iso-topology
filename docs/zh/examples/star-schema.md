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

## 复现这张图

[安装 CLI](/zh/getting-started/01-install)，在下载的模板所在目录执行。将命令中的文件名与下载文件保持一致。

```sql
SELECT p.category_name, SUM(f.net_amount) AS sales
FROM fact_sales AS f
JOIN dim_product AS p ON p.product_key = f.product_key
GROUP BY p.category_name;
```

[在 Studio 里操作](/zh/guides/studio) · [交付两种视图](/zh/guides/deliver) ·

## 用字段关系复核图上的箭头

![逻辑表之间的主外键关系](/assets/cases/star-schema-logical.svg)

[字段图源](/assets/cases/star-schema-logical.json) · [查看练习 SQL](https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/cases/star-schema.sql)

先确认事实表一行代表什么，再检查外键能否唯一对应每个维度成员。按日期和商品分别汇总，核对连接前后的订单数与金额，防止重复计入。 在隔离的练习数据库中查看示例定义后再运行。

[English](/examples/star-schema)
