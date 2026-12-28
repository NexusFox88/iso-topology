---
title: "从代码生成架构图：先找依据，再建立可编辑模型"
sidebarTitle: "从代码到架构图"
description: "区分代码分析、架构建模和图像渲染，用文件与符号依据指导 Agent 生成可维护的架构图，跟随代码变化更新图源。"
---

让 Agent 沿着仓库中的一个请求，找出处理它的服务、存储和调用关系，再画成可编辑的架构图。把参考过的文件记在图源旁，后续代码变化时就能找到需要更新的部分。[English](../../guides/architecture-diagrams-from-code.md)。

Agent 负责读代码并编写图源，iso-topology 负责验证和渲染。先选一个你熟悉、能够核对的子系统。

## 新增了 Service，图里漏画了怎么办？

[解压 Redis 练习包](/zh/guides/add-cache-without-reflow)。Kubernetes 清单里已经有这个 Service，原工程里却没有对应节点。下面的命令会在审查前发现这个遗漏。

```sh
isotopo drift before.isotopo.json bindings.yaml --kubernetes cluster.yaml --terraform values.json
```

把同一项检查放进 CI，输入改成待合并的工程。如果资源 ID 消失了，就跟着部署变更核对改名或删除。检查通过再更新图片。可以直接复用[映射表和示例输入](https://github.com/NexusFox88/iso-topology-diagrams-example/tree/main/cache-change)。

## 先确定要回答的问题

| 读者的问题 | 优先查看的证据 | 不应直接推断 |
|---|---|---|
| 系统有哪些部署单元？ | 部署文件、服务入口、环境配置 | 每个源码 package 都是独立服务 |
| 一个请求经过哪些组件？ | 路由注册、处理函数、实际客户端调用 | 仓库里存在的客户端都会处理这个请求 |
| 代码有哪些模块边界？ | 模块、导入关系、公开接口、架构测试 | 静态依赖图等于完整运行时架构 |
| 数据怎样流动？ | 生产者、消费者、持久化调用与配置 | 同一条箭头可以同时代表调用、订阅与部署 |

第一张图可以只解释一个请求路径。范围明确后再增加细节，比把所有文件都变成节点更容易读。

## 给图保留一份证据记录

在图源旁保存 Markdown，记录检查的 commit、实际文件或符号、支持的结论，以及尚未解决的问题。例如：

```text
版本：<实际检查的 commit>
视图：<某个请求或部署范围>

组件/关系 | 文件或符号 | 观察到的事实 | 未解决的问题
<API→存储> | <真实位置> | <实际调用> | <环境配置待确认>
```

用实际文件和观察结果替换表格中的占位内容。未知关系标为待核实，计划中的组件标为提案。把这份记录保存为独立 Markdown 文件，与 `architecture.yaml` 放在一起。

## 给 Agent 的任务要有边界

可以把下面的要求交给具有仓库读取权限和 CLI／MCP 工具的 Agent：

```text
为这个具体问题生成图：<问题>。
读取当前仓库并记录版本。
为每个组件和关系列出文件或符号依据，单独列出不确定项。
不要猜测服务或连线；先查询运行中渲染器的能力再编写 YAML。
保存唯一的可编辑图源，以及独立的证据记录。
验证、渲染并检查标签和箭头；报告仍需人确认的地方。
后续修改前重新读取最新图源，不沿用旧对话中的文件内容。
```

渲染前，按记录中的文件核对 Agent 整理的组件和连接。

## 建模后再渲染

从[构图指南](./build.md)或[现有示例](../../agent/SAMPLES.md)开始，保持节点 ID 稳定，在说明中明确箭头含义。将模型保存为 `architecture.yaml` 后使用：

```bash
isotopo validate architecture.yaml
isotopo render architecture.yaml ./out
isotopo serve architecture.yaml
```

先阅读验证结果：退出码 0 表示干净，2 表示警告，3 表示错误。渲染后检查 `out/topology.svg`。最后一条命令启动本地编辑器，可解析的修改会保存到绑定文件；要发布更新后的 SVG，需要再次渲染。

<span id="自动重绘不等于自动理解代码变更" />

## 随代码更新图源

[CI 示例仓库](https://github.com/NexusFox88/iso-topology-diagrams-example)演示了如何在 YAML 修改后自动更新 README 图片。应用代码到图源的对应关系由作者维护。

应用代码变化时，在同一个评审中更新证据记录和图源，并由了解该部分系统的人确认关系。保留检查版本和未决问题，下一位贡献者才能接着维护。

[开源工具选型](./open-source-architecture-diagram-tools.md) · [本地渲染与数据边界](./local-rendering-and-data.md) · [Agent 工作流](../../agent/workflow.md)

若尚未分清逻辑应用与部署实例，可先[选择架构视图](./choose-architecture-view.md)，再让 Agent 开始构图。
