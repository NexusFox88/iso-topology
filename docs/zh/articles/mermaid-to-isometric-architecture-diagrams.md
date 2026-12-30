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

## 把“看起来差不多”变成可检查的条件

以第一张图为例，从 Mermaid 读出下面的边，先不要看另一张图。把每个起点与终点写成一对，再从 YAML 的 `connectors` 独立提取一次。按出现次数比较，缺一条或方向相反都算不同。

```mermaid
flowchart LR
  client[Client] --> api[API]
  api --> db[(Postgres)]
  api --> cache[(Redis)]
  api --> queue[Queue]
  queue --> worker[Worker]
  worker --> db
```

| 保持一致 | 刻意改变 |
|---|---|
| 组件 ID 与完整标签 | 平面形状与等距几何 |
| 有向连接 | 节点位置和线条路径 |
| 顶面颜色与文字颜色 | 深度、侧面阴影和视觉强调 |
| 连线颜色与设定线宽 | 端口和布线通道 |
| 字体家族与图标 | 画面中的空间分组 |
| 分组成员 | 组织边界的表现方式 |

平行边要保留次数。例如移除 API 到数据库的直连，同时再加一条 Worker 到数据库的边，总数不变，写入语义已经改变。对照时还要检查标签，避免把读取和写入当作同一件事。

## 选一个工程继续改

| 任务 | 放大比较 | 在 Studio 重开 | 图源 |
|---|---|---|---|
| API 与后台任务 | [并排图](/assets/articles/mermaid-isometric/01-service-comparison.svg) | [服务工程](/assets/editable-comparisons/01-service.isotopo.json) | [YAML](/assets/articles/mermaid-isometric/01-service.yaml) |
| RAG 入库与检索 | [并排图](/assets/articles/mermaid-isometric/02-rag-comparison.svg) | [RAG 工程](/assets/editable-comparisons/02-rag.isotopo.json) | [YAML](/assets/articles/mermaid-isometric/02-rag.yaml) |
| DuckDB 文件分析 | [并排图](/assets/articles/mermaid-isometric/03-duckdb-comparison.svg) | [DuckDB 工程](/assets/editable-comparisons/03-duckdb.isotopo.json) | [YAML](/assets/articles/mermaid-isometric/03-duckdb.yaml) |

先在空目录下载已保存的工程。想复现原作者的摆放时，从这个文件开始。单独加载 YAML 会重新计算位置。

```bash
curl -fL https://iso-topology.beauty/assets/editable-comparisons/01-service.isotopo.json -o service.isotopo.json
isotopo design service.isotopo.json ./out
isotopo serve out/project.isotopo.json
```

再从第一轮项目继续调整。保持 ID 不变，只改 API 的显示名称。若让 Agent 操作，也可以复制本节末尾的两条原始指令。

```bash
isotopo design out/project.isotopo.json ./revised
isotopo serve revised/project.isotopo.json
```

### 如何判断第二次编辑成功

从磁盘重开最新版，检查服务 ID、组成员和 API 的所有出边。把复杂图切到俯视图，检查折线是否穿过其他部件。能通过语法校验的文件仍有可能把箭头接到错误的组件上。

<details>
<summary>复制两轮操作的英文指令</summary>

```text
Install iso-topology if needed using the official guide:
https://iso-topology.beauty/getting-started/01-install

Download this editable project into the current folder as service.isotopo.json:
https://iso-topology.beauty/assets/editable-comparisons/01-service.isotopo.json

Use isotopo design to write the SVG and saved project into ./out.
Inspect the labels and connections.
Keep the saved component positions, colors and routes.
Give me links to the SVG and editable project, and open the project in
local Studio on out/project.isotopo.json so I can rename the API component.
```

```text
Read out/project.isotopo.json from disk. Change the api component's label
from API to App. Keep every ID, connection, icon, color and authored
position. Keep the current layout_state as the input to the next design.
Save a new project, render it, and reopen the returned project.
Check that the SVG contains the new label and that the six connections
and existing positions remain. Return the files and remaining issues.
```

</details>

### 这种方法适用于哪些场景？

需要直接在 Git 里审查关系或调用顺序时，可保留 Mermaid。需要选择节点、保留布局或交接工程时，可以维护对应的 YAML 和工程文件。三组案例都是教学示例，不能直接作为厂商部署方案使用。SVG 适合发布，继续编辑时请保留工程。

<div role="navigation" className="iso-next-post" aria-label="继续阅读"><a href="/zh/articles/architecture-diagram-from-text"><small>接着读</small>用九行 D2 画出一个 AI 应用 →</a></div>
