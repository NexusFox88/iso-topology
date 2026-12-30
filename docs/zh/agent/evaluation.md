---
title: "同一组绘图任务在三个工具中的表现"
sidebarTitle: "工作流评测"
description: "对照 27 次 CLI 任务与独立的 MCP 回归实验，了解验证标准、环境故障和样本限制。"
---

2026 年 12 月 2 日，iso-topology 维护者用同一套任务比较了三种 CLI 工作流。这是小规模自测，结果只覆盖指定的客户端、版本和任务。

[查看任务、原始图源、SVG、事件和校验记录](https://github.com/NexusFox88/iso-topology/tree/main/docs/assets/evidence/2026-12-02)

## 如何比较

Codex CLI 0.162.1 使用 `gpt-6-astra` 和中等推理强度。每个工具的每项任务重复三次。新会话限时 240 秒，在同一台 macOS arm64 机器上最多并发两次。运行前提供对应工具的最小语法示例和命令。

| 任务|验收内容 |
|---|---|
| A 首张图 | User → API → Database，稳定 ID、两条边及 HTTPS 和 query 标签。 |
| B RAG | Docs → ETL → Embedder → Vector DB，App → Retriever → LLM，Retriever → Vector DB。七个节点和六条边。 |
| C 续改 | 加 Cache 和两条边并保留 API 到数据库的连接，改名为 Public API，下一轮增加 Monitor 并保留改名。 |

| 工具及版本|通过|A 中位数|B 中位数|C 中位数（两轮） |
|---|---:|---:|---:|---:|
| iso-topology `395a5bb`, YAML CLI with `--readable` | 9/9 | 49.49 s | 45.08 s | 87.32 s |
| D2 `0.8.1-HEAD`, local binary SHA recorded | 9/9 | 29.00 s | 28.56 s | 62.76 s |
| Mermaid CLI `12.2.0`, Mermaid `12.4.1` | 9/9 | 60.11 s | 71.69 s | 145.00 s |

三个工具都通过了规定的结构和修改保留检查。耗时为中位数，任务 C 包含两次操作。数据不能说明其他模型、项目或输出尺寸的质量。

## 保留安装故障

Mermaid 首次安装尚未结束就开始了测试。依赖随后被移除，五个任务目录已经建立。原始记录保存在 `comparison/environment-failures`。重新完整安装并确认能够渲染后，才执行九次正式任务。各工具均未计入安装时间，环境故障不计为绘图失败。

## 在实际宽度看输出

![首次生成的 RAG 图](/assets/evidence/2026-12-02/comparison/runs/iso/B-r1/B/out/topology.svg)

对照相同节点和有向边，再在预期文档宽度下检查标签与箭头。结构正确仍可能出现阅读困难。

## MCP 能力发现回归

这是另一组实验，不能并入上述 27 次任务。

| 观察项|原配置|精简能力发现后 |
|---|---:|---:|
| 任务完成 | 12/12 | 12/12 |
| 含客户端封装的典型响应 | 65,643 字节 | 2,113 字节 |
| 会话延迟中位数 | 64.36 秒 | 55.66 秒 |

精简能力响应后，完成数保持不变。样本规模有限，不能把延迟变化单独归因于响应大小。

## 哪些失败要加入回归

早期例子使用了无效的节点和形状结构。[固定测试输入](https://github.com/NexusFox88/iso-topology/tree/main/cmd/isotopo-mcp/testdata)要求服务指出错误并拒绝渲染。先修语法和结构，再检查结果。成功生成图像仍应阅读剩余警告。

## 怎么选

用自己项目的第一张图、一次局部修改和跨会话续改做对照。固定工具版本、任务和检查规则，分别记录安装耗时、运行耗时和实际输出。
