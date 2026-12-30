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

## 复现这张图

[安装 CLI](/zh/getting-started/01-install)，在下载的模板所在目录执行。将命令中的文件名与下载文件保持一致。

```sql
SELECT c.category_name, SUM(f.net_amount) AS sales
FROM fact_sales AS f
JOIN dim_product AS p ON p.product_key = f.product_key
JOIN dim_category AS c ON c.category_key = p.category_key
GROUP BY c.category_name;
```

[在 Studio 里操作](/zh/guides/studio) · [交付两种视图](/zh/guides/deliver) ·

## 用字段关系复核图上的箭头

![逻辑表之间的主外键关系](/assets/cases/snowflake-schema-logical.svg)

[字段图源](/assets/cases/snowflake-schema-logical.json) · [查看练习 SQL](https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/cases/snowflake-schema.sql)

从事实表沿商品维度继续追踪到品类。检查每级的主键和外键，并在每一步对比事实行数与金额。遇到同一个下级成员对应多个上级成员时，先确认业务上的多重归属规则。 在隔离的练习数据库中查看示例定义后再运行。

[English](/examples/snowflake-schema)
