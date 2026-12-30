---
title: "DuckDB 文件分析 · 一条本地查询依赖哪些源文件？"
sidebarTitle: "DuckDB 文件分析"
description: "在这张图里，文件是输入，DuckDB 在应用进程中执行 SQL。数据文件的所在位置决定读取路径，查询结果的落点取决于导出操作。"
---

在这张图里，文件是输入，DuckDB 在应用进程中执行 SQL。数据文件的所在位置决定读取路径，查询结果的落点取决于导出操作。

[![DuckDB 文件分析](/assets/articles/mermaid-isometric/03-duckdb-hero.png)](/assets/articles/mermaid-isometric/03-duckdb.svg)

[下载可编辑模板](/assets/gallery/duckdb-analysis.yaml) · [复制给 Agent 的修改要求](/zh/guides/start-from-gallery#duckdb-analysis) · [打开原图](/assets/articles/mermaid-isometric/03-duckdb.svg)

## 在副本里试一次

替换 CSV 和 Parquet 文件名。保留嵌入式查询边界，检查报表仍来自相同查询。

模拟替换一个 Parquet 文件。先确认读取该文件的查询，再核对导出目标没有被顺带改掉。

[在 Studio 里操作](/zh/guides/studio) · [交付两种视图](/zh/guides/deliver) · [English](/examples/duckdb-file-analysis)
