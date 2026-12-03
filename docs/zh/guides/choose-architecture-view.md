---
title: "C4 容器图、部署图、请求流程图，该画哪一种？"
sidebarTitle: "选择架构视图"
description: "按问题选择系统上下文、容器、部署或请求交互视图，用两份可编辑 Report 服务图源理解逻辑元素与部署实例，并明确 iso-topology 的适用边界。"
---

先确定这张架构图要回答什么问题：系统上下文图解释使用者与相邻系统，容器图解释应用和数据存储，部署图解释某个环境中的实例放在哪里，动态或时序视图解释一次具体交互的顺序。**等距和俯视是画面的呈现方式，不决定这些语义。** [English](../../guides/choose-architecture-view.md)。

iso-topology 可以将 D2、YAML 或 JSON 中的结构渲染为可编辑架构草图，支持本地和 Agent 修改。它不导入 Structurizr DSL，也不校验 C4 模型语义。若核心需求是维护可复用的 C4 架构模型，可先评估以此为目标的 [Structurizr DSL](https://docs.structurizr.com/dsl)。

## 让一个视图回答一个主要问题

| 读者的问题 | 适合的视图 | 暂时不混入的细节 |
| --- | --- | --- |
| 谁在用我们的系统？它依赖哪些外部系统？ | [系统上下文](https://c4model.com/diagrams/system-context) | 内部类、主机和详细协议 |
| 哪些应用与数据存储负责完成工作？ | [容器视图](https://c4model.com/diagrams/container) | 特定环境的副本数和主机配置 |
| 这些实例在测试或生产环境中运行在哪里？ | [部署视图](https://c4model.com/diagrams/deployment) | 无关的代码组织 |
| 一次报表请求经过哪些步骤？先后关系是什么？ | [动态视图](https://c4model.com/diagrams/dynamic)或时序图 | 系统所有无关交互 |

这不是 C4 全部视图的目录。选择能解释当前问题的最小集合即可。在容器图上加几个服务器图标，并不自动得到清晰的部署图：读者仍然需要分清应用、应用实例和承载实例的基础设施。

## 第一张：两个逻辑容器

虚构的 Report 系统包含一个生成报表的 Go 应用，以及一个保存结果的 PostgreSQL 数据存储。[C4 的 container](https://c4model.com/abstractions/container) 指应用或数据存储，**不等于 Docker 容器**。

![逻辑容器教学图：Report 系统内的 Go 应用 Report API 生成报表，并通过 PostgreSQL 协议读写保存结果的 Report store](../../assets/architecture-container-view.svg)

[可编辑 YAML](../../assets/architecture-container-view.yaml) · [完整 SVG](../../assets/architecture-container-view.svg) · [PNG](../../assets/architecture-container-view.png)

虚线边界表示软件系统；方块表示应用，圆柱表示数据存储。箭头从应用指向它依赖的数据存储，标明读写操作和协议。箭头不表示数据只能单向流动。这张简化的内部草图省略了响应和报表使用者。

图中没有声明进程、机器或副本数量。无论测试与生产如何部署，`Report API` 都可以继续指向同一个逻辑应用。

## 第二张：放到两台测试环境主机上的实例

换一个问题：这些逻辑元素的实例运行在哪里？本例将一个应用实例放入 App host 虚拟机，将一个数据存储实例放入 Data host 虚拟机。图上明确标注 **Illustrative / not observed**：这是虚构的 staging 环境，不是对真实部署的观测。

![虚构 staging 部署图：Report API 的一个实例位于 App host 虚拟机，通过 PostgreSQL 协议访问 Data host 虚拟机中的 Report store 实例](../../assets/architecture-deployment-view.svg)

[可编辑 YAML](../../assets/architecture-deployment-view.yaml) · [完整 SVG](../../assets/architecture-deployment-view.svg) · [PNG](../../assets/architecture-deployment-view.png)

这次虚线边界表示虚拟机，内部方块和圆柱表示实例。箭头继续表示应用依赖关系。仅凭这张图不能推导出网络安全、TLS 配置、高可用或复制保障。

| 第一份图源的逻辑元素 | 第二份图源的实例 | 本例的部署位置 |
| --- | --- | --- |
| `report_api` | `report_api_1` | 虚构 staging 的 App host 虚拟机 |
| `report_store` | `report_store_1` | 虚构 staging 的 Data host 虚拟机 |

两份 YAML 是分别编写的。上表对应关系由作者维护，渲染器不会推断或自动同步。多个视图共有的事实可参考[共享清单实践](./keep-diagram-views-consistent.md)；观测到的基线与尚未实现的方案还应区分[当前状态和目标状态](./current-and-target-architecture.md)。

## 请求流程还需要交互顺序

上面的 API → store 只说明存在依赖，不说明事务何时开始、返回什么结果、失败后怎么办。

先写出虚构的“一次生成报表”步骤：调用者提交请求，API 计算报表，API 写入结果，存储确认写入，API 返回报表标识。这些是假设，需要用自己的实现核实。若实际系统异步处理，交互约定就需要另写。

若重点是先后与回复关系，可以评估 [Mermaid 时序图](https://mermaid.js.org/syntax/sequenceDiagram.html)，或用带有顺序标记的 C4 [动态视图](https://c4model.com/diagrams/dynamic)描述一次场景。把静态图切换为俯视，并不会自动增加时序信息。

## 复现与修改

可以先按[安装说明](../getting-started/01-install.md)准备 CLI，也可以使用 Git 和 Go 1.25 或更高版本构建：

```bash
git clone https://github.com/NexusFox88/iso-topology
cd iso-topology
git rev-parse HEAD
go build -o isotopo ./cmd/isotopo
./isotopo validate docs/assets/architecture-container-view.yaml
./isotopo validate docs/assets/architecture-deployment-view.yaml
./isotopo render docs/assets/architecture-container-view.yaml ./out-container
./isotopo render docs/assets/architecture-deployment-view.yaml ./out-deployment
```

每个输出目录含有 `topology.svg` 和 HTML 预览。记下源码版本；Windows 使用 `isotopo.exe`。复制 YAML 后运行 `isotopo serve your-copy.yaml`，即可在本地 Studio 修改副本；Studio 会把接受的源码修改保存到所服务的文件。

试着把数据存储实例移入 App host 边界：部署图会变化，逻辑容器图未必需要改变。再试着把报表生成拆成独立 worker 应用：逻辑视图会变化，还需要重新检查部署映射和请求场景。两种修改都是移动或增加方块，表达的架构决定却不同。

## 先审语义，再审外观

C4 的[记法说明](https://c4model.com/diagrams/notation)允许不同视觉样式，同时强调标题、元素类型、职责、技术和关系需要清楚。这里两张图是原创教学草图，不是完整 C4 合规性的证明。

发布自己的版本前检查：

- 图上是否写明范围？部署图是否写明环境及证据状态？
- 能否分清逻辑应用、它的实例，以及承载实例的主机？
- 每种箭头是否只有清晰的含义，且与方向一致？
- 标签与说明能否在不依赖颜色的情况下解释结构？
- 哪些代码、配置或观测支持这些关系？哪些仍是假设？

`validate` 成功说明图表文档通过检查，不能证明这些系统事实。要求 Agent 保持选定视图、引用依据，并将未知关系保留为待核实，而不是补上看似合理的连线。

[比较开源工具](./open-source-architecture-diagram-tools.md) · [构图、样式与导出](./build.md) · [从代码依据到架构图](./architecture-diagrams-from-code.md)
