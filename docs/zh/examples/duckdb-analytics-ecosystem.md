---
title: "DuckDB 分析生态"
sidebarTitle: "DuckDB 分析生态"
description: "同一套数据既有采集来源，也有查询和导出客户端。先从中心沿写入方向找到输入，再核对哪些消费者只读结果。"
---

同一套数据既有采集来源，也有查询和导出客户端。先从中心沿写入方向找到输入，再核对哪些消费者只读结果。

[![DuckDB 分析生态](/assets/duckdb-handdrawn.png)](/assets/duckdb-handdrawn.svg)

[下载完整图源](https://raw.githubusercontent.com/NexusFox88/iso-topology/main/samples/topology/duckdb-handdrawn/input.yaml)。保存为 `input.yaml` 后，在同一目录运行下面的命令。

```sh
isotopo design input.yaml draft
isotopo studio draft/project.isotopo.json
```

## 区分谁提供数据、谁执行查询

先用手指沿一条输入关系走到 DuckDB，再换一条路径从分析客户端回到执行查询的位置。数据文件所在的位置、运行 DuckDB 的进程和展示结果的界面可以各不相同。读这张生态图时，不能仅凭图标相邻就推断它们共用一台机器。

改图时挑一份真实文件，标明谁写入、由哪个进程读取、哪个客户端消费结果。只保留实际使用的集成。若同一客户端负责转换和导出，为两条边分别写明动作，防止读者把导出文件当成上游输入。

## 做一次改动

替换一组输入源，保留查询和转换两组关系。需要展开进程边界时，继续看[本地查询工作台](/zh/examples/duckdb-workbench)。

[检查连线与端口](/zh/guides/connections) · [保留手动布局](/zh/guides/preserve-diagram-layout)

## 把样例换成自己的数据源

```text
用 draw-iso-diagram 读取 DuckDB 样例，保留原文件。
https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/duckdb-handdrawn/input.yaml
先问清楚我的数据源和结果使用方，再修改本地副本。
保留纸张风格，核对每条连接，导出 SVG 并保存可重开的工程。
```

## 复现这张图

安装 CLI，确认图源已下载到当前目录，再对照原图检查投影与连线。

```bash
npm install -g @nexusfox88/iso-topology@latest
isotopo doctor
```

```bash
isotopo render --no-repair --report duckdb.yaml ./out-duckdb
isotopo studio duckdb.yaml
```

[English](/examples/duckdb-analytics-ecosystem)
