---
title: "还没写 Terraform，先把架构方案画出来并完成评审"
sidebarTitle: "先设计，再写 Terraform"
description: "从一份报表服务需求比较同步执行和队列方案，根据评审增加失败任务分支。附可编辑源文件、效果图和下一次修改的方法。"
---

先明确要做的决策。例如，报表应该由 API 在请求期间生成，还是交给 Worker？在选择云资源、编写 Terraform 之前，就可以画出这两个方案来讨论。[English](../../guides/design-architecture-before-terraform.md)。

本例使用虚构的需求和三张可编辑图。图中都是提案，下方需求是这次练习的输入。

## 把需求交给 Agent

第一次使用时，先完成[安装和 Agent 配置](/zh/quickstart)，然后把下面这段话粘贴给已连接的编程 Agent：

```text
用 iso-topology 帮我评审一个报表服务方案。

用户提交报表请求，稍后取回结果。有些报表需要几分钟。
请求可能集中到达。进程重启后，报表不能丢失。
运维需要找到失败的任务，并决定是否重试。
目前还没有选择云厂商，也没有 Terraform。

画两个方案：A，由 API 执行工作；B，API 把工作交给队列，
Worker 生成并保存报表。相同组件保持 ID 和配色一致。
这两张图先只展示任务向前传递的路径，都标明“提案，尚未部署”。

单独列出待定事项：状态与结果查询、存储、任务标识、重试、
重复执行和访问控制。保存两个可编辑项目并导出 SVG。
检查图后，说明需要什么依据才能在两个方案中做出选择。
```

Agent 编写图源，你检查图是否表达了需求。把假设保存在项目旁。渲染器能检查图本身，任务持久性和重试正确性仍需要实现层面的证据。

## 比较两条任务路径

### 方案 A：在 API 内执行

![同步报表提案：Client 提交工作给 Report API，API 执行并写入 Reports](../../assets/proposal-sync.svg)

[可编辑图源](../../assets/proposal-sync.yaml) · [PNG](../../assets/proposal-sync.png)

执行路径比较短，但耗时任务仍在 API 进程中。评审时需要讨论请求超时、取消和进程重启后的处理。图上的组件少，并不能证明它满足持久性要求。

### 方案 B：通过队列交给 Worker

![队列报表提案：Client、Report API、Queue、Worker 和 Reports](../../assets/proposal-queue.svg)

[可编辑图源](../../assets/proposal-queue.yaml) · [PNG](../../assets/proposal-queue.png)

接受请求与完成任务在这里分开。队列能否承接突发流量，取决于容量与 Worker 的处理速度。图中没有指定消息产品或交付保证；Queue → Worker 表示工作交付，也适用于 Worker 轮询队列的实现。

| 评审问题 | 方案 A | 方案 B |
| --- | --- | --- |
| 报表在哪里执行？ | API 进程 | Worker |
| 调用方等待什么？ | 确定是否一直等到执行完成 | 定义接受响应，以及查询状态、结果的方式 |
| 请求集中到达怎么办？ | 检查 API 容量与准入限制 | 检查队列限制、积压时长和 Worker 容量 |
| 重启后保留什么？ | 明确已接受任务与进度保存在哪里 | 验证所选队列、Worker 与结果存储的行为 |
| 团队需要运维什么？ | API 执行与存储 | API、队列、Worker 与存储 |

两张图都省略了状态查询与响应消息。确认客户端约定之前，还需要补充交互视图，并在评审记录中保留这些省略项。

## 落实一条具体评审意见

评审者提出：“重试后仍然失败的任务，需要有地方查看。”让 Agent 读取**方案 B 最新保存的项目**：

```text
读取方案 B 的最新项目。新增 Failed jobs，并从 Worker 连到它。
保留现有组件的 ID、配色和位置。
这条边表示应用在重试耗尽后交出失败任务，不假定某种消息系统
会自动完成死信转移。
把重试次数、失败元数据、重放负责人和幂等策略记为待定事项。
导出结果，并重新打开修改后的项目。
```

![评审后的方案在 Worker 旁增加 Failed jobs，已有组件保留位置](../../assets/proposal-queue-reviewed.svg)

[修改后的图源](../../assets/proposal-queue-reviewed.yaml) · [PNG](../../assets/proposal-queue-reviewed.png)

下载示例中的这次修改只增加 `failed_jobs` 和 Worker → Failed jobs 连线。原有五个组件的 ID、标签、配色和编写的位置都保留。橙色分支区分失败任务与正常路径；重试条件写在评审说明中，图源本身不是工作流执行规则。

重新打开项目，检查正常与失败两条路径。手动移动过组件时，按[保留人工布局的流程](../../guides/preserve-diagram-layout.md)保存项目的布局状态。评审接受之前，决策保持“提议”；接受之后也仍需跟踪实施状态。

## 在本地打开这些示例

下载上面的图源，让 Agent 校验、渲染并在本地 Studio 打开。已经[安装 CLI](../getting-started/01-install.md)时，也可以对修改后的文件运行：

```bash
isotopo validate proposal-queue-reviewed.yaml
isotopo render proposal-queue-reviewed.yaml ./out-reviewed
isotopo serve proposal-queue-reviewed.yaml
```

输出目录包含 `topology.svg` 和 HTML 预览。Studio 修改的是提供给它的文件。这几个示例将位置直接保存在 YAML 中；项目还包含布局状态时，通过 **Export → Project file** 保留完整交接文件。

进入实施阶段后，把已经接受的组件和关系对应到代码或基础设施证据。保留提案历史，再发布独立的[当前状态图](./current-and-target-architecture.md)。同一模型的呈现方式，可以继续比较[俯视图与等距视图](../concepts/why-isometric.md)。
