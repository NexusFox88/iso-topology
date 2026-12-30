---
title: "Google Cloud RAG · 答案正确，Gemini 看到了正确版本的文档吗？"
sidebarTitle: "Google Cloud RAG"
description: "同一个退货政策可能先后有两个版本。按请求 ID 对照搜索返回的片段、过滤与截断后发给模型的片段，以及最终回答里的引用。新文档进入索引和被本次请求采用是两个检查点。"
---

同一个退货政策可能先后有两个版本。按请求 ID 对照搜索返回的片段、过滤与截断后发给模型的片段，以及最终回答里的引用。新文档进入索引和被本次请求采用是两个检查点。

[![Google Cloud RAG 的两条请求路径](/assets/cloud-traces/google.png)](/assets/cloud-traces/google.svg)

[播放路径演示](/assets/cloud-traces/google.mp4) · [下载可编辑工程](/assets/cloud-traces/google.isotopo.json)

## 第 21 天和第 35 天，答案分别能证明什么？

旧政策允许 45 天退货，新政策只允许 30 天。顾客在第 21 天提问，读到任何一版的 Gemini 都可能答对。把日期改成第 35 天，两版的判断才会分开。这里约定所有测试订单适用新版。真实订单应先明确按购买日还是申请日选择政策。

**蓝线负责更新。** Cloud Storage 的对象事件经 Pub/Sub 到 Cloud Run 函数。函数分段、生成向量，再向 AlloyDB 写入片段和版本。等新版本写全后再切换生效标记。旧向量仍在库中时，必须能查到本次请求使用的生效版本。

**绿线负责回答。** 在演示的 6.5 秒处跟着问题生成向量，随后查看 AlloyDB 返回了哪些片段。核对索引端和请求端的模型版本、维度与配置。记录拼装提示词时实际留下的片段，排除正确段落被截短或去重的情况。

**黄线负责复核。** 用独立的参考样本比对版本、最终上下文和回答。若只有回答正确，先查证据链，再决定这条用例是否通过。

## 在工程里重现问题

先保留答案，只换掉进入提示词的文档版本。用一条单独的评估路径比对期望版本和实际输入。模型答对时，也应能指出用错版本的请求。

[在 Studio 对照两个版本](/zh/guides/studio) · [导出平面图与等距图](/zh/guides/deliver)

## 在同一个请求上收集证据

| 边界 | 需要保留的证据 |
|---|---|
| 测试样本 | 案例 ID、评估批次、预期版本与答案 |
| 检索返回 | 按相关性排序的片段 ID 和版本 |
| 最终模型输入 | 过滤、截断之后仍进入上下文的片段 ID 与版本 |
| 模型回答 | 请求 ID、模型版本、归一化后的判定与引用 ID |

下面的 SQL 内置四个对照样本。观察同一份证据在每个边界是否保留，1 表示命中，0 表示未命中。

```sql
WITH cases AS (
  SELECT 'A' AS id, 21 AS days, 2 AS expected_rev,
         1 AS search_rev, 1 AS prompt_rev, 1 AS answer
  UNION ALL SELECT 'B', 35, 2, 2, 1, 1
  UNION ALL SELECT 'C', 35, 2, 2, 2, 1
  UNION ALL SELECT 'D', 35, 2, 2, 2, 0
)
SELECT id,
  CASE WHEN search_rev = expected_rev THEN 1 ELSE 0 END AS search_ok,
  CASE WHEN prompt_rev = expected_rev THEN 1 ELSE 0 END AS context_ok,
  CASE WHEN answer = (CASE WHEN days <= 30 THEN 1 ELSE 0 END)
       THEN 1 ELSE 0 END AS answer_ok
FROM cases
ORDER BY id;
```

| 案例 | 检索 | 上下文 | 答案 | 接下来检查 |
|---|---|---|---|---|
| A | 0 | 0 | 1 | 核对索引生效版本和检索过滤条件 |
| B | 1 | 0 | 0 | 检查去重与提示词组装 |
| C | 1 | 1 | 0 | 检查最终提示、生成结果和答案解析 |
| D | 1 | 1 | 1 | 留作通过的对照样本 |

## 下载并核对图源

```sh
curl -fLO https://iso-topology.beauty/assets/cloud-traces/google.isotopo.json
sed 's/label: RAG app/label: Prompt v2/' google.isotopo.json > google-test.isotopo.json
isotopo review google.isotopo.json google-test.isotopo.json --json
isotopo design --purpose explanation --width 1680 google-test.isotopo.json rendered
```

[English](/examples/google-cloud-rag-evaluation)
