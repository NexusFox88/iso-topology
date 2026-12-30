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

## 复现这张图

[安装 CLI](/zh/getting-started/01-install)，在下载的模板所在目录执行。将命令中的文件名与下载文件保持一致。

```bash
isotopo validate duckdb-analysis.yaml
isotopo serve duckdb-analysis.yaml
```

[在 Studio 里操作](/zh/guides/studio) · [交付两种视图](/zh/guides/deliver) ·

## 区分数据文件和执行进程

在空目录里只保留查询声明需要的文件。运行一次查询后替换一个输入分区，再看结果是否改变。检查输出路径有没有被通配符重新读入。若连续运行两次的行数翻倍，先核对读写目录和追加策略。

[English](/examples/duckdb-file-analysis)
