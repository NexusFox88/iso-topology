---
title: "ClickHouse 分析平台 · 数据写入和报表查询分别由谁发起？"
sidebarTitle: "ClickHouse 分析平台"
description: "先找外部数据库和事件流进入 ClickHouse 的路径，再反向看哪些报表客户端发出查询。图中的读写都可能指向同一个服务，箭头旁的动词决定了如何理解它们。"
---

先找外部数据库和事件流进入 ClickHouse 的路径，再反向看哪些报表客户端发出查询。图中的读写都可能指向同一个服务，箭头旁的动词决定了如何理解它们。

[![ClickHouse 分析平台](/assets/clickhouse-hub.png)](/assets/clickhouse-hub.svg)

[下载可编辑模板](/assets/gallery/clickhouse-analytics.yaml) · [复制给 Agent 的修改要求](/zh/guides/start-from-gallery#clickhouse-analytics) · [打开原图](/assets/clickhouse-hub.svg)

## 从中心仓库向外读

[完整 YAML](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/clickhouse-hub/input.yaml) 把仓库放在五组集成之间。先读核心功能，再按组核对外围图标。这里画的是有哪些系统与仓库交互，副本数量、机器部署和各集成的兼容性仍需另行确认。

`hub` 容器放置标题、集成卡片和数据库。核心部件为标签预留了空间，连线固定到外轮廓端口。修改图标或扩展标题后，先在原比例查看文字，再沿连线反查端口是否仍然连接到预期的部件。

## 在副本里试一次

替换一个采集源和一个查询客户端，保留写入与查询的方向。

把采集源下线标在副本上。区分受影响的新数据与仍然可以读取的历史数据。

## 复现这张图

## 沿链路逐项核对

| 分区 | 核对的问题 |
|---|---|
| 数据库 | 哪些业务系统产生原始数据？ |
| 流与日志 | 哪些事件持续写入？ |
| 查询工具 | 谁发起交互式查询？ |
| 应用客户端 | 结果如何进入产品？ |
| 湖与存储 | 哪些数据在外部存储中保留？ |

下面使用仓库中的原始样例。先在空目录取得代码并构建工具，再复制图源。保留原始文件以便检查修改前后的路径。

```bash
git clone https://github.com/NexusFox88/iso-topology
cd iso-topology
git rev-parse HEAD   # record this revision if you need to reproduce it later
go build -o isotopo ./cmd/isotopo
./isotopo render samples/topology/clickhouse-hub/input.yaml ./out-clickhouse-hub
```

```bash
cp samples/topology/clickhouse-hub/input.yaml my-architecture.yaml
./isotopo serve my-architecture.yaml
```

```bash
./isotopo validate my-architecture.yaml
./isotopo render my-architecture.yaml ./out-custom
```

需要 PNG 时，安装 resvg 后按实际展示宽度导出。

```bash
resvg --width 1400 out-custom/topology.svg out-custom/topology.png
```

[在 Studio 里操作](/zh/guides/studio) · [交付两种视图](/zh/guides/deliver) · [English](/examples/clickhouse-architecture)
