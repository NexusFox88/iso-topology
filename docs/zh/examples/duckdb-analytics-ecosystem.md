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

## 做一次改动

替换一组输入源，保留查询和转换两组关系。需要展开进程边界时，继续看[本地查询工作台](/zh/examples/duckdb-workbench)。

[检查连线与端口](/zh/guides/connections) · [保留手动布局](/zh/guides/preserve-diagram-layout)

[English](/examples/duckdb-analytics-ecosystem)
