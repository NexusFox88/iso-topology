---
title: "怎么选开源架构图工具"
sidebarTitle: "选择架构图工具"
description: "用一次报表查询改道，比较 Axoview、FossFLOW 和 iso-topology 的编辑方式。下载前后两个项目，在 Git 里查看改动。"
---

同事问，报表能不能改查只读副本？主库和副本都已经在图上了。你只想改一条箭头，订单写入路径得留在原位。

[打开练习，切换报表查询目标](https://nexusfox88.github.io/iso-topology/?example=replica)。点击 **Read from Replica**，观察绿色箭头。用 **Download SVG** 导出图片，下载项目后可以在 Studio 继续编辑。

## 画立体架构图，选哪个编辑器？

- **接线时需要匹配物理端口。** [Reticulyne 的设备目录](https://github.com/qant-au/reticulyne/blob/main/docs/catalogue.md)列出了接口和介质，可以从[办公室网络](https://github.com/qant-au/reticulyne/tree/main/samples)试起。
- **想打开浏览器就开始画云架构。** [Axoview](https://axoview.app/) 可以把同一张图切换为等距视图或平面视图，内置 AWS、Azure、Google Cloud 和 Kubernetes 图标。交接前可以和同事试一下[项目压缩包和紧凑格式](https://github.com/molikas/axoview)。
- **想离线拖拽排版。** [FossFLOW](https://developer.aliyun.com/article/1709735) 支持在浏览器里拖放组件。它有多个分支，团队最好用[选定的版本](https://github.com/LuxWise/fossflow)试一次 JSON 导出和重新导入。
- **想让 Agent 改图，在代码评审里看差异。** 用 iso-topology 把图源放进 Git，让 Agent 通过 [CLI](./cli-quickstart.mdx) 或 [MCP](../../agent/MCP.md) 修改。需要微调时，用[本地 Studio](./studio.md) 打开同一个项目。

本文由 iso-topology 维护者编写。2026 年 12 月 21 日，我们用 Axoview、FossFLOW 和 iso-topology 测试了项目交接，次日又在干净环境中重开了导出的文件。[English](../../guides/open-source-architecture-diagram-tools.md)

## 汇报用等距图，评审用平面图，要维护两份吗？

用 iso-topology，把[机房网络工程](/assets/solutions/fabric.isotopo.json)放进 Git。让 Agent 在这个文件里改线，再用同一份节点和连接分别导出平面拓扑图与 2.5D 等距图。在下载目录运行下面的命令。

```sh
npm install -g @nexusfox88/iso-topology@latest
isotopo render --projection top fabric.isotopo.json plan
isotopo render --projection iso fabric.isotopo.json racks
```

打开 `plan/topology.svg` 查路径，用 `racks/topology.svg` 找机柜。[机房维护案例](/zh/solutions/data-center-network)里，两种拆线方案都只剩五条连接，只有一种会让 Rack 01 断网。用 `isotopo review` 对照 Git 里的原版，可以查到断开的是哪两个端口。[在 GitHub Actions 里复现两次改动](https://github.com/NexusFox88/iso-topology-diagrams-example/tree/main/network-review)。

也可以挑一个熟悉的场景试试。每个案例都有两张图和生成它们的工程文件。

| 场景 | 评审时要核对的问题 |
|---|---|
| [AWS 多可用区](/zh/solutions/aws-multi-az) | API B 的写入是否跨区到达主库？ |
| [Azure 中心辐射网络](/zh/solutions/azure-hub-spoke) | 哪条分支能到达 SQL 私有终结点？ |
| [Google Cloud 工厂遥测](/zh/solutions/industrial-iot) | 数据进了归档，为什么没进 BigQuery？ |
| [支付处理](/zh/solutions/payment-processing) | 浏览器已经返回，订单为什么还没更新？ |

用[办公室换线练习](/zh/solutions/office-network)对照工单检查 Agent 的补丁。两份提案的网线数量一样，只有一份接对了交换机。

## 只改报表查询这条线

假设报表可以接受复制延迟。订单仍写入主库，主库仍向副本复制数据。沿着从 Reports 出发的绿色箭头看，两张图的差别就很清楚。

| 原来查主库 | 现在查副本 |
|---|---|
| ![报表读取主库，订单也写入主库](/assets/read-routing/primary.png) | ![报表改读副本，订单继续写入主库](/assets/read-routing/replica.png) |
| [起始项目](/assets/read-routing/primary.isotopo.json) · [图源](/assets/read-routing/primary.yaml) | [修改后项目](/assets/read-routing/replica.isotopo.json) · [图源](/assets/read-routing/replica.yaml) |

把起始项目下载到空目录。装好 Node.js 20+ 和 npm 后，在这个目录运行下面的命令查看原图。

```bash
npx --yes --package=@nexusfox88/iso-topology@latest isotopo studio primary.isotopo.json
```

关闭 Studio，把下面这段话发给同一目录下的 Coding Agent。

```text
用 iso-topology 编辑架构图，尚未安装时参考 https://iso-topology.beauty/zh/getting-started/01-install
打开 primary.isotopo.json，另存为 replica.isotopo.json。
把 Reports 的查询从 Primary 改到 Replica，四个节点都留在原位。
保留订单写入和主从复制两条线。新查询线从节点下方走，只拐一次弯。
重新打开副本并导出 SVG。给我看图源差异，说明还有哪些东西移动了。
```

下载示例里的两份 YAML 只差一行，改了连线两端的端口，加了一个拐点。[验证脚本](https://github.com/NexusFox88/iso-topology/blob/main/tools/check_editable_comparison_projects.py)会比对四个节点的位置、两条未修改连线的路径，以及每个项目重开前后的 SVG。这个示例在图源里写明了坐标。使用自动布局时，记得[把布局状态和图源一起保存](../../guides/preserve-diagram-layout.md)。

如果订单写入也被改到了副本，节点数和连线数都不会变。[下载排错练习](https://nexusfox88.github.io/iso-topology/files/7dafd1f23e5abe40886fa43c7da582a6fc2a897be3ae276feb21caf2b0795e0a/read-routing-v2.zip)，对照两份可编辑项目，用 Python 检查每条线的起点和终点。

## 给图片处理流程加一条失败分支

一张图片传进 S3，任务进入 SQS Jobs，Lambda 处理完把结果写回另一个桶。如果同一条消息反复被取出却始终没有处理成功，该从哪儿画线到死信队列？

从 **SQS Jobs** 引出。这里画的是[源队列的重驱动策略](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-dead-letter-queues.html)。Lambda 的一次异常不会直接把消息发往死信队列。

我们用相同的名字、配色和连接做了两版输入，在两个网页编辑器里分别导入、导出 JSON，再重开修改版。用 iso-topology 时，改的是 YAML，随后用保存的项目重新渲染。三款工具都保住了四个老节点的位置。交接时要留意的细节各不相同。

| 工具 | 交接时怎么检查 |
| --- | --- |
| [Axoview 3.10.4](https://github.com/molikas/axoview/releases/tag/v3.10.4) | 我们用本地构建复查了图标。第一次导入只看到连线，把自制符号放进 imported 集合后才显示正常。 |
| [FossFLOW 1.10.8](https://grujowmi.github.io/FossFlow/) | 在主菜单核对版本，导出 JSON，在新窗口导入后沿四条箭头检查方向。使用其他分支时，先用同一个文件和[本次测试的部署](https://github.com/Grujowmi/FossFlow/actions/runs/26289425485)对照。 |
| [iso-topology 36005f8](https://nexusfox88.github.io/iso-topology/files/42b3e07b37b07ef52faeb51b991661bad2eb5f27e36ddba47e9233ab1268c560/aws-comparison.txt) | 在 Git 里看新增的节点和边。图中坐标是预先指定的，自动布局还需要单独检查。 |

[下载六份项目、等尺寸截图和检查脚本](https://nexusfox88.github.io/iso-topology/files/a6c1e5e7edd181c404395cfa7a729ba83ddece91b6d608dca5b485fb7ba63658/aws-v2.zip)。解压后先运行 `python3 check.py`，核对节点名称、图标、连线方向和原有位置。已安装 iso-topology 时，再运行 `python3 check.py --render`，从两份项目重新出图。请在副本上做自己的修改。

脚本把 JSON 按键名排序后再比较。文件格式会影响差异行数。我们没有计时比较人工绘图。

## 浏览器里能看，放进文档还能看吗？

我们是 iso-topology 的维护者。用上面的同一份队列案例，先在两个编辑器中打开修改后的 JSON，再模拟浏览器断网，选择 **Download as SVG**。iso-topology 直接在禁用网络的本地进程中导出。三个文件在 Chromium 中都能看到五个节点。

| 这次使用的版本 | 用 resvg 0.47.0 转成宽 576 像素的 PNG |
| --- | --- |
| [Axoview 本地构建 43b343a](https://github.com/molikas/axoview/commit/43b343aab5874fe2208bb4716d8af1076f0b80dd) | 输出全透明 |
| FossFLOW 网页版 1.10.8 | 输出全透明 |
| iso-topology CLI 842d899 | 节点、标签和箭头可见 |

两份浏览器导出的 SVG 都含有 `foreignObject`。如果文档构建过程会转图，先用实际工具试一次，例如 `resvg --width 576 diagram.svg preview.png`。检查图片内容，即使命令成功退出也可能得到空图。这里测试了页面载入后的导出，没有测试离线首次启动网页。

## 从已有文件和团队习惯出发

| 你要完成的任务 | 候选工具与编辑方式 | 试用时保留什么、检查什么 |
|---|---|---|
| 为 README 或设计评审画等距架构插图 | **[iso-topology](../../concepts/features-and-limits.md)**：Agent 通过 CLI 或 MCP 操作，你可以在本地 Studio 调整。 | 保存 `.isotopo.json` 项目和源码。人工修改后重开，再让 Agent 继续改；导出 SVG 放进文档。 |
| 把 Terraform 描述的基础设施画出来 | **[TerraVision](https://github.com/patrickchugh/terravision)**：提供 Terraform 出图 CLI，以及云架构图 MCP 工作流。 | 选择包含真实网络边界的模块测试。安装需要 Graphviz 和 Git；Terraform 工作流还需要 Terraform。 |
| 让 Agent 写 YAML，在本地渲染云服务图 | **[archdraw](https://github.com/No1Joon/archdraw)**：YAML 转 SVG/PNG 的 CLI，提供 Schema 和 JSON 校验报告。 | 保留 YAML，检查服务图标解析、嵌套分组和改动的连线；渲染器本身不调用 LLM。 |
| 在 draw.io 里继续修改 | **[drawio-skill](https://github.com/Agents365-ai/drawio-skill)**：Agent skill，带 CLI 工作流、增量同步和可选 MCP 服务。 | 保留 `.drawio` 模型，人工移动后试一次其文档中的同步流程；导出工作流需准备 draw.io 桌面 CLI。 |
| 人与 Agent 修改同一张打开的画布 | **[OpenFlowKit](https://github.com/openflowkit/openflowkit)**：可视化画布、文本输入和实时 MCP 编辑。 | 保存并重开画布，再做第二次 Agent 修改；核对目标文档需要的导入、导出格式。 |
| 直接在 Markdown 文档中维护文本图 | **[Mermaid](https://mermaid.js.org/intro/)**：由文档平台或 CLI 渲染文本定义。 | 图源跟文档一起保存；先检查文档平台支持的语法和版本。 |

其他任务也有合适的候选：[D2](https://d2lang.com/tour/intro/) 提供声明式图语言和 CLI；[Diagrams](https://diagrams.mingrammer.com/docs/getting-started/installation) 使用 Python 和 Graphviz；[Structurizr DSL](https://docs.structurizr.com/dsl) 用于维护 C4 模型；讨论方案时可以用 [Excalidraw](https://github.com/excalidraw/excalidraw) 画草图。

## 等距插图，还是可以旋转的 3D 场景？

等距视图可以在固定阅读角度下，为小型架构图增加空间层次。下面这张 iso-topology 示例将 AWS 服务图标放在中性底座上，箭头表示应用流程，图中没有表达子网部署。

![包含 ALB、ECS API 和 Worker、SQS、RDS、ElastiCache 的 AWS 等距应用架构](/assets/aws-agent/after.png)

[打开完整 SVG](/assets/aws-agent/after.svg) · [下载可编辑项目](/assets/aws-agent/after.isotopo.json)

iso-topology 输出固定的等距或俯视投影。Studio 用于修改图中的内容和布局；它与旋转 3D 摄像机是两种操作。

如果演示需要自由旋转视角或播放 3D 场景动画，[iCraft Editor](https://github.com/gantFDT/icraft) 的文档列出了这些能力。采用前要看它的[当前许可证](https://github.com/gantFDT/icraft/blob/main/LICENSE)：标明为商业专有许可，因此不能仅因它有公开 GitHub 仓库，就将其作为满足开源要求的方案。

依赖关系密集时，也试试平面视图。在文档实际展示尺寸下检查箭头和文字。[Mermaid 与等距图示例（英文）](/articles/mermaid-to-isometric-architecture-diagrams)保持两边组件、关系和配色可比，便于判断哪种呈现更适合读者。

## 多加一个服务会怎样？

试试 [AWS 教程](/zh/guides/agent-isometric-cloud-architecture)。给 Worker 改名，再插入 SQS，检查改过的名字有没有留下来。图里提前给队列留了空位。也可以试试更小的[后台任务加队列示例](/zh/articles/edit-architecture-diagrams-with-ai)。[维护者评测](../../agent/evaluation.md)记录了 Mermaid、D2 和 iso-topology 各自的测试过程。

## 如果起点是代码或基础设施配置

想让图反映实际仓库，先确定每个组件和连接分别由哪些文件证明。工具原生解析 Terraform，与 Agent 阅读 Terraform 后编写图源，是两种不同的流程。iso-topology 的[从代码生成架构图指南](./architecture-diagrams-from-code.md)采用后者：Agent 读取依据，再编写图源；架构再次变化时，也要重新核对这些依据。

[把读写路径检查放进 GitHub Actions](/zh/articles/verify-architecture-diagram-changes)。
