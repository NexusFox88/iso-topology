---
title: "ClickHouse 分析平台 · 数据写入和报表查询分别由谁发起？"
sidebarTitle: "ClickHouse 分析平台"
description: "先找外部数据库和事件流进入 ClickHouse 的路径，再反向看哪些报表客户端发出查询。图中的读写都可能指向同一个服务，箭头旁的动词决定了如何理解它们。"
---

先找外部数据库和事件流进入 ClickHouse 的路径，再反向看哪些报表客户端发出查询。图中的读写都可能指向同一个服务，箭头旁的动词决定了如何理解它们。

[![ClickHouse 分析平台](/assets/clickhouse-hub.png)](/assets/clickhouse-hub.svg)

[下载可编辑模板](/assets/gallery/clickhouse-analytics.yaml) · [复制给 Agent 的修改要求](/zh/guides/start-from-gallery#clickhouse-analytics) · [打开原图](/assets/clickhouse-hub.svg)

## 在副本里试一次

替换一个采集源和一个查询客户端，保留写入与查询的方向。

把采集源下线标在副本上。区分受影响的新数据与仍然可以读取的历史数据。

[在 Studio 里操作](/zh/guides/studio) · [交付两种视图](/zh/guides/deliver) · [English](/examples/clickhouse-architecture)
