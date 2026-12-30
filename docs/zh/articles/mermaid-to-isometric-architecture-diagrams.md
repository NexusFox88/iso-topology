---
title: "从 Mermaid 到等距图，怎样确认架构没变？"
sidebarTitle: "Mermaid 与等距图"
description: "对照 API、RAG 和 DuckDB 三组真实渲染结果，核对每条有向连接，再下载源文件复现。"
---

<div className="iso-post-meta"><a href="/zh/blog">全部文章</a><a href="/articles/mermaid-to-isometric-architecture-diagrams" hrefLang="en">English</a></div>

一张架构图换了布局，怎样知道它还在说同一件事？先把图上的颜色、图标和坐标放到一边，逐条记录“起点 → 终点”。同一对节点有多条关系时，每条都要记下来。

这三组示例各有一份 Mermaid 源文件和一份独立编写的 YAML。两边使用对应的颜色，方便核对。这里比较的是两种表达方式，渲染时各自读取自己的源文件。

## API 的同步写入和后台写入

![六个组件在 Mermaid 和等距图中保留相同的六条有向连接](/assets/articles/mermaid-isometric/01-service-comparison.png)

API 可以直接写 Postgres，也会把任务发往 Queue，再由 Worker 写入 Postgres。若只沿队列路径读图，就会漏掉直接写入。沿数据库的两条入边向上游找，应该分别找到 API 和 Worker。

[Mermaid 源码](https://nexusfox88.github.io/iso-topology/files/dde7823288938c64307ece0cc6651dea41b6fa8831587c80abbcaeb2983e3717/01-service.mmd) · [可编辑 YAML](/assets/articles/mermaid-isometric/01-service.yaml) · [完整 SVG](/assets/articles/mermaid-isometric/01-service.svg)

## RAG 的入库和检索

![文档处理和查询检索两条路径汇入同一向量库](/assets/articles/mermaid-isometric/02-rag-comparison.png)

文档经过处理和嵌入后写入向量库。应用发起请求时，检索器同时连接向量库和模型。两条路径共享存储，但图里没有从应用指向文档处理步骤的连线。把两条路径分开排列，可以更快找到这处区别。

[Mermaid 源码](https://nexusfox88.github.io/iso-topology/files/43140ab5b9e90490bfbac87d2cb33a97aec04fc2bb6087e42f56d75eb2b1c07e/02-rag.mmd) · [可编辑 YAML](/assets/articles/mermaid-isometric/02-rag.yaml) · [完整 SVG](/assets/articles/mermaid-isometric/02-rag.svg)

## DuckDB 的两个输入和三个出口

![CSV 和 Parquet 输入 DuckDB，结果分别用于笔记本、看板和导出](/assets/articles/mermaid-isometric/03-duckdb-comparison.png)

从文件看，CSV 和 Parquet 都进入 DuckDB。从结果看，Notebook、Dashboard 和 Export 各有一条独立连线。把 Notebook 与 Dashboard 放在一组时，仍然要保留单独的导出路径。

[Mermaid 源码](https://nexusfox88.github.io/iso-topology/files/c892aaad4756af850f2ef770dbbf5a358ce0644357027d767dd47c44c51441ce/03-duckdb.mmd) · [可编辑 YAML](/assets/articles/mermaid-isometric/03-duckdb.yaml) · [完整 SVG](/assets/articles/mermaid-isometric/03-duckdb.svg)

## 自己复现一次

[安装 CLI](/zh/getting-started/01-install)，将第一组 YAML 下载为 `01-service.yaml`，在同一目录运行下面的命令。

```bash
isotopo design 01-service.yaml out
isotopo studio out/project.isotopo.json
```

在 Studio 中把 Worker 改名为 Email Worker。保存并关闭后，再次打开同一份工程。检查 API 到 Postgres 的直连，以及 Queue 到 Worker、Worker 到 Postgres 的两条线。

如果讨论的重点是调用顺序、参与者和代码评审，保留 Mermaid 会更方便。需要强调组件分组、位置或同一份图的多次修改时，可以用等距图向团队展示，再用[平面图核对连接](/zh/solutions)。

<div role="navigation" className="iso-next-post" aria-label="继续阅读"><a href="/zh/articles/architecture-diagram-from-text"><small>接着读</small>用九行 D2 画出一个 AI 应用 →</a></div>
