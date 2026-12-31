---
title: "LangChain SQL Agent 架构图：两笔订单为什么算出了 90 元？"
sidebarTitle: "SQL Agent 查重"
description: "两张 30 元的小票，Agent 算出了 90 元。跟着图查出多算的那一行。"
mode: "wide"
---

[对比三条 SQL 的结果](https://nexusfox88.github.io/claude-code-architecture-diagrams/#sql)。依次选择 Join、Distinct 和 Exists，Agent 走过相同的步骤，金额却从 90 变成 30、再变成 60。[运行 SQLite 示例](https://github.com/NexusFox88/claude-code-architecture-diagrams/blob/main/check.py)核对明细。

[让 Agent 改图](#让-agent-修改这张图) · [下载工程](/assets/field-notes/langchain-sql-agent.isotopo.json) · [放大 SVG](/assets/field-notes/langchain-sql-agent.svg) · [下载练习包](https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/labs/field-notes-v1.zip)

[![从问题开始，选表、读表结构、拟定 SQL、检查、执行并回答](/assets/field-notes/langchain-sql-agent.png)](/assets/field-notes/langchain-sql-agent.svg)

[在浏览器里把 Check 改成 Compile](https://nexusfox88.github.io/iso-topology/?example=sql)。用 **Show original** 对照连线，回到修改稿后点 **Editable project**，可在 Studio 接着改。

分析师问：“含茶叶的订单，整单金额一共是多少？” 图中橙色的 Check 通过后，查询顺利执行，金额却算错了。先看看哪些明细进入了求和。

## 先把求和去掉

沿着图从上往右读。Agent 先找表、看结构，再拟定查询。橙色的 Check 能保证什么？[LangChain 官方教程](https://docs.langchain.com/oss/python/langchain/sql-agent)用模型检查常见错误。为了能在本地重复实验，这里用 SQLite 的 `EXPLAIN` 检查语句能否编译。下面三种写法都能通过。

| 订单 | 整单金额 | 商品明细 |
| --- | ---: | --- |
| 41 | 30 | 两行茶叶 |
| 42 | 30 | 一行茶叶 |
| 43 | 12 | 一行蛋糕 |

```sql
SELECT o.id, o.total
FROM orders o
JOIN items i ON i.order_id = o.id
WHERE i.sku = 'tea'
ORDER BY o.id
```

结果里的订单号是 **41、41、42**。把整单金额相加，第一笔订单就算了两次。换成 `SUM(DISTINCT o.total)` 又只剩 30 元，因为两张小票恰好同价。

每笔订单只需要判断一次是否含有茶叶。让明细表回答这个问题，在订单表上求和。

```sql
SELECT SUM(o.total)
FROM orders o
WHERE EXISTS (
  SELECT 1 FROM items i
  WHERE i.order_id = o.id AND i.sku = 'tea'
)
```

现在结果是 **60 元**。如果想知道茶叶本身卖了多少钱，这两张表还缺每行商品的金额。

## 本地复现

下载练习包，解压后在包含 `requirements.txt` 的目录运行 `python3 sql_agent/totals.py`。只用 Python 标准库就能看到 90、30、60 三个结果。要看 LangChain 如何调工具，再运行下面的命令。

使用 Python 3.11 和 POSIX 终端。安装依赖需要联网，练习用固定的模型消息驱动真实的 LangChain 工具调用，数据在本地生成，无需模型密钥。

```bash
python3.11 -m venv .venv
. .venv/bin/activate
python -m pip install -r requirements.txt
python -m sql_agent.trace
```

保留这两张同价小票作为回归用例。一张有重复商品，另一张与它同价，恰好能识别两种错误。还可以[看看多 Agent 怎么拆分工具](/zh/examples/langchain-multi-agent)。

## 让 Agent 修改这张图

在空目录里把下面这段话交给能运行终端命令的编程助手。

```text
如果没有 isotopo，用 npm install -g @nexusfox88/iso-topology@latest 安装。
下载以下工程并保留原件。
https://iso-topology.beauty/assets/field-notes/langchain-sql-agent.isotopo.json
在 edit.isotopo.json 副本中把 Check 节点改名为 Compile。保留原 ID、布局、配色和全部 6 条连线。
运行 isotopo design edit.isotopo.json out
运行 isotopo review langchain-sql-agent.isotopo.json out/project.isotopo.json
检查标签和箭头，给我看 SVG 和工程。
```

自己微调时，下载工程，在下载目录运行 `isotopo studio langchain-sql-agent.isotopo.json`。保存前检查所有 6 条连线是否仍指向原来的节点。

[LangChain 应用总览](/zh/examples/langchain-agent-architecture) · [工具循环和检查点](/zh/examples/langchain-agent-loop) · [Studio 使用指南](/zh/guides/studio)

[比较 SQL 检查节点的两份提案](/zh/articles/sql-agent-diagram-review)

## 从问题追到执行结果

| 环节 | 检查项 |
|---|---|
| 问题 | 先确认指标粒度和预期汇总口径 |
| 表与结构 | 核对主键、外键和连接基数 |
| 草拟 SQL | 检查一对多关联是否放大金额 |
| 校验 | 区分语法正确与业务正确 |
| 执行与回答 | 与订单级别基准逐行对照 |

```text
join → compiles → 90 → wrong
distinct → compiles → 30 → wrong
exists → compiles → 60 → matches
```
