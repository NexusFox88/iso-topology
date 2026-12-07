---
title: "当前架构与目标架构怎么画"
sidebarTitle: "当前与目标状态"
description: "用可编辑 YAML 对照当前架构与提议目标，保留组件 ID，记录事实依据、决策状态和迁移待验证项，附图源与变更记录模板。"
---

把有事实依据的当前架构与提议的目标架构分别画出来。状态既要写在正文，也要写进图片；相同组件保留稳定 ID，并记录什么证据才能证明目标已经实现。用下方的过渡问题继续制定迁移步骤。[English](../../guides/current-and-target-architecture.md)。

本例把任务执行从 API 进程移到队列与 Worker 路径。两张图分别表示假设的起点和待讨论的方案。

系统还没开始实施时，可以先用[从需求到方案的流程](./design-architecture-before-terraform.md)比较两种设计、落实评审意见，再建立观测基线。

## 基线：API 自己执行任务

![教学基线：Client 向 API 提交任务，API 执行并写入 Results](../../assets/architecture-current.svg)

[下载 YAML](../../assets/architecture-current.yaml) · [打开 SVG](../../assets/architecture-current.svg) · [下载 PNG](../../assets/architecture-current.png)

API 接受任务请求、执行工作并保存结果。箭头表示**任务向前传递的路径**，本视图省略响应消息、结果查询、身份认证和基础设施细节。用于真实项目时，要提供支持这些关系的代码或部署依据。

## 目标：提议增加队列和 Worker

![提议目标，尚未部署：Client 经 API、Queue、Worker 把结果写入 Results](../../assets/architecture-target.svg)

[下载 YAML](../../assets/architecture-target.yaml) · [打开 SVG](../../assets/architecture-target.svg) · [下载 PNG](../../assets/architecture-target.png)

提案把向前路径改成 Client → API → Queue → Worker → Results。API 交出任务，Worker 执行并写入结果。Queue 到 Worker 的箭头表示任务交付方向，不指定某种消息系统采用推送还是轮询。

这也改变了交互约定：接受任务与完成任务成为两个不同事件。客户端怎样查询状态或结果，是这张简图尚未展开的问题。实施前还要确定重试策略，并测量任务完成延迟。

| 对照项 | 基线模型 | 提议目标 |
| --- | --- | --- |
| 共同组件 ID | `client`、`api`、`results` | 保留 ID 和编写的位置 |
| 任务执行位置 | API 进程 | 新增 `worker` |
| 向前路径 | API → Results | API → Queue → Worker → Results |
| 新增责任 | 本模型没有队列 | 队列运行与 Worker 生命周期 |
| 事实状态 | 假设的教学基线 | 尚未实现的教学提案 |

API 的标签从 `API + job` 改成 `API`，因为职责发生变化。稳定 ID 帮助读者识别这次变化，不代表行为完全一样。相近布局有利于对照；目标图需要更多空间时，仍可调整位置。

## 分开记录决策状态和实施状态

架构决策记录用于保留决策背景与后果。Michael Nygard 的 [ADR 原始介绍](https://cognitect.com/blog/2011/11/15/documenting-architecture-decisions)区分了提议与接受等决策状态，并保留被替代的记录。“方案已接受”与“有证据证明实现已运行”是两件事。

把[变更记录模板](https://raw.githubusercontent.com/NexusFox88/iso-topology/7cfbd37f7aaab11a9dc023de4d692616b72607eb/docs/assets/architecture-change-record.txt)放在图源旁，填写基线依据、决策状态、实施状态、迁移问题和实际验证结果。它是待填写的记录模板，不属于图表 DSL。

本例的实施状态应保持为“尚未开始”，预期收益在得到结果支持前仍是假设。真实项目还应保留源码版本或部署标识、观察日期和证据链接。迁移验证完成后发布新的观测基线，同时在历史中保留旧状态和提案。

## 补齐过渡过程，才形成迁移计划

这两张端点图没有规定发布机制。真实实施前还需要回答：

- 过渡期间，哪些请求或任务走旧路径，哪些走新路径？
- 切换路径或 Worker 失败时，已经接受的工作怎么办？
- 所选实现如何处理重试、重复工作和结果归属？
- 客户端约定的变化需要怎样兼容？
- 用什么证据决定继续或回滚，回滚时已经排队的任务怎么办？

根据系统实际情况，用过渡视图或操作说明记录答案。不要把两套箭头放进同一张无标注的图，让读者猜测两条路径是否同时启用。

## 复现并修改

使用[已安装的 CLI](../getting-started/01-install.md)，或准备 Go 1.25 及以上版本和 Git，从仓库构建：

```bash
git clone https://github.com/NexusFox88/iso-topology
cd iso-topology
git rev-parse HEAD
go build -o isotopo ./cmd/isotopo
./isotopo validate docs/assets/architecture-current.yaml
./isotopo validate docs/assets/architecture-target.yaml
./isotopo render docs/assets/architecture-current.yaml ./out-current
./isotopo render docs/assets/architecture-target.yaml ./out-target
```

保留执行时的 commit。Windows 下构建并调用 `isotopo.exe`。两个输出目录都包含 `topology.svg` 和 HTML 预览。先复制图源再修改；`isotopo serve your-copy.yaml` 将 Studio 绑定到副本，并保存接受的源码变化。要更新导出图片，需要重新渲染。

可以先保留 ID 改一个组件标签，再填写自己的事实依据，最后把提议的任务路径换成正在评审的设计。渲染器检查图表文档和几何关系，不会确认图片中的系统已经部署。

[保持多视图一致](./keep-diagram-views-consistent.md) · [从代码提取架构依据](./architecture-diagrams-from-code.md) · [发布图像](../../getting-started/05-publishing.md)
