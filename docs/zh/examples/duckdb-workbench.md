---
title: "DuckDB 工作台 · 本地文件与对象存储在哪里汇合？"
sidebarTitle: "DuckDB 工作台"
description: "本地文件和对象存储由同一进程中的 DuckDB 查询，Arrow 表示输出结果。把存储画在进程外，可以区分远程读取耗时和本地执行耗时。"
---

本地文件和对象存储由同一进程中的 DuckDB 查询，Arrow 表示输出结果。把存储画在进程外，可以区分远程读取耗时和本地执行耗时。

[![DuckDB 工作台](/assets/cases/duckdb-workbench.png)](/assets/cases/duckdb-workbench.svg)

[下载可编辑模板](/assets/gallery/duckdb-workbench.yaml) · [复制给 Agent 的修改要求](/zh/guides/start-from-gallery#duckdb-workbench) · [打开原图](/assets/cases/duckdb-workbench.svg)

## 在副本里试一次

换一个对象存储输入。保持 DuckDB 在进程内执行，标明导出结果供谁消费。

把对象存储标为不可用。找出仍然只依赖本地文件的操作，保留应用与嵌入式引擎的边界。

## 复现这张图

[安装 CLI](/zh/getting-started/01-install)，在下载的模板所在目录执行。将命令中的文件名与下载文件保持一致。

```bash
isotopo validate duckdb-workbench.yaml
isotopo render duckdb-workbench.yaml ./out-duckdb-workbench
isotopo serve duckdb-workbench.yaml
```

[在 Studio 里操作](/zh/guides/studio) · [交付两种视图](/zh/guides/deliver) · [English](/examples/duckdb-workbench)

## 在工程副本中试一试

<a id="edit-duckdb"></a>

**DuckDB** · [`duckdb.isotopo.json`](/assets/plates/duckdb.isotopo.json)

突出本次分析使用的 S3 数据源。

<a id="edit-duckdb-local"></a>

**DuckDB · Local files** · [`duckdb-local.isotopo.json`](/assets/plates/duckdb-local.isotopo.json)

突出从 Parquet 文件到 DuckDB 的进程内路径。
