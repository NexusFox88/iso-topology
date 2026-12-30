---
title: "数据平台会变，下一次改图从哪里开始？"
sidebarTitle: "让数据架构图可持续编辑"
description: "用 DuckDB、Databricks 和 Snowflake 分别讨论执行位置、模型交付和数据访问边界，再做一次只读 Agent 接入评审。"
---

<div className="iso-post-meta"><a href="/zh/blog">全部文章</a><a href="/articles/editable-data-architecture" hrefLang="en">English</a></div>

评审数据平台时，先把最容易引发分歧的问题写下来。查询跑在哪里？谁发布模型？新增的消费者能读哪些表？这三个问题分别决定了下面三张图里哪些连线值得留下。

## DuckDB 的查询跑在哪里

![文件进入本地分析流程，虚线表示另一条查询路径](/assets/articles/room-to-dream/01-duckdb.png)

从输入文件向右看，本地分析和 Athena 预览是两条可选路径。虚线表示备选方案。如果评审的是数据移动成本，还要单独标出文件位置和返回结果的大小。仅凭虚线无法推断发生了自动迁移。

## Databricks 的模型怎样进入应用

![数据基础、模型生命周期和在线服务分别成组](/assets/articles/room-to-dream/02-databricks.png)

把训练、注册、部署和线上调用拆开看。一次线上请求需要走过哪些节点？模型更新时才会触发哪些步骤？把运行路径与发布路径分别标清，就能避免读者误以为每次请求都会重新训练模型。

## Snowflake 的消费者能读什么

![业务数据、受控视图、BI 和只读 Agent 的访问关系](/assets/articles/room-to-dream/03-snowflake.png)

先从 BI 和只读 Agent 各自回溯一跳。两者应该通过哪些视图取数？是否有分支直接连到原始表？图里画出的边界需要再用角色授权和查询历史核实。

## 做一次范围明确的修改

![原有数据与 BI 路径保留，新增只读 Agent 分支](/assets/articles/room-to-dream/04-next-edit.png)

假设工单只批准接入一个只读 Agent。打开原始工程，记录已有 BI 路径，再加上从受控视图到新消费者的分支。检查三处变化。

1. 新分支是否经过指定视图。
2. 原有 BI 的上游是否保持不变。
3. 重新打开工程后，原有分组和标签是否还在原位。

[下载五组插图和可编辑源文件](https://nexusfox88.github.io/iso-topology/files/97705f053ce7693f26a45751f0df4df80354bc5e132f4838f37c8a2bf13e23ca/sources.zip)。将图源、布局和导出文件一起交付，下一位同事才能从这次评审通过的版本继续。

本文及示例由项目团队制作，使用了 AI 辅助写作与制图。

## 交付给下一位工程师时，留下怎样的依据？

试着把同一条需求放进三种架构。一个只读 Agent 要解释昨天的营收下降。先写出它能看哪些数据、在哪里执行查询、结果交给谁。三个答案会改变需要修改的连接。

**DuckDB 的执行位置。** 在分析脚本里跑查询时，把进程、输入文件与输出结果分开。给 Agent 一份已筛选的 Parquet 和允许读取整个目录有不同的数据边界。单独检查文件更新以后，分析进程读到的还是不是同一版本。

**Databricks 的交付链。** 将训练、模型发布和在线推理逐段核对。应用调用服务端点，并不意味着应用可以直接读取训练集。要求改图的人指出部署产物的版本、谁能发布它，以及切回前一版本时需要改变哪条路径。

**Snowflake 的访问范围。** 先画清哪一个角色通过视图读数据，再问它是否还存在绕过视图的访问路径。试用两个权限不同的身份核对行数与列集合。图上的单向箭头本身无法证明权限有效。

## 用第二次修改验收第一次交付

把原始工程复制到另一目录，让另一位编辑者只改一个数据源名称。重新打开工程，检查手动摆放的位置、分组和其余连接。若只有导出图片能重现，接下来每次改动都得重新辨认来源。保留版本化图源、可重开的工程和对应的展示图，能把这种风险提前暴露。

[用 DuckDB 核对文件分析路径](/zh/examples/duckdb-file-analysis) · [检查湖仓到在线服务的交接](/zh/examples/lakehouse-model-serving) · [比较两种维度模型](/zh/examples/snowflake-schema)

<div role="navigation" className="iso-next-post" aria-label="继续阅读"><a href="/zh/articles/sql-agent-diagram-review"><small>接着读</small>Agent 改了检查名称，还是绕过了检查？ →</a></div>
