---
title: "多张架构图如何保持一致：共享清单与 CI 生成"
sidebarTitle: "多视图一致性"
description: "用同一份组件清单生成请求图和管理关系图，检测图源漂移，再通过 GitHub Actions 更新两张 SVG。附可运行示例与编辑边界。"
---

如果两张图的节点和连线完全相同，只需维护**一份工程**。用 `--projection top` 导出平面图，用 `--projection iso` 导出等距图。[用机房网络试一次](/zh/solutions/data-center-network)，还能在 Git 里核对改动的端口。

如果两张图的箭头含义不同，可以把共同的 ID 和标签保存在一份清单里，再按各自的关系规则生成图源。这样改名或增减副本时，就不用在两个文件里重复维护同一事实。[English](../../guides/keep-diagram-views-consistent.md)。

[可运行示例仓库](https://github.com/NexusFox88/iso-topology-diagrams-example/tree/main/multi-view)用 Kubernetes 请求视图和管理视图演示这套流程。Python 生成器属于该示例仓库；iso-topology 本身没有自动同步任意图文件或扫描真实集群的功能。

## 收银台流程变了，汇报图也要跟着改

[下载支付工程和五张视图](https://nexusfox88.github.io/iso-topology/files/9fe5677364a4f5de0fab0126a0dda1bbfb7302ad8bdc3ca2d02166d875e52dc3/payment-views.zip)。打开 `views.html`，对照 `view-payment.svg` 和 `view-writes.svg`。顾客可以先看到返回页，订单要等另一条路径上的支付事件通过校验才会确认。

![收银台分成两路，顾客返回页面，支付事件校验后确认订单。](/assets/handoffs/payment.png)

汇报图省略了购物车，把风控合并到收银台。工程概览保留全部 9 个节点。只想改汇报图上的 Checkout，就改 `views.yaml` 中 `briefing` 的 `labels.api`。要在所有图里修改 API，用 Studio 编辑 `project.isotopo.json`。用 0.30.0 或更高版本生成到新目录。

```sh
isotopo bundle project.isotopo.json updated --views views.yaml
isotopo bundle project.isotopo.json updated --views views.yaml --check
```

可以在 `manifest.json` 里查原始连线和隐藏的节点。在 Studio 里导出两种视图与工程时，选 **添加读者视图** 添加视图规则。压缩包里保留完整图源，对外分享时请只发已经审过的单张图。

[核对支付回调](/zh/solutions/payment-processing) · [下载 AWS 汇报页](/zh/solutions/aws-multi-az) · [把端口表交给施工同事](/zh/guides/switch-shutdown)

## 把同一份布线图交给下一班同事

下载[门店工程](/assets/solutions/store-pilot.isotopo.json)，在 Studio 里打开。选 **导出 → 两种视图与工程**，以 **Router** 为起点、**Till 2** 为终点。切换平面和等距视图，两张图里都应经过 **SW-02**。如果有多条路线，选 **按顺序选择连线**，通过端口逐段确认。

写下换线说明，再下载 ZIP。把两张原图和两张路径图一起发给同事，方便对方核对另一台收银机。工程包含源文件、注释和布局，对外分享前请检查这些内容。

以下命令先导出，再用相同的输入文件、参数和工具版本复核。

```bash
isotopo bundle store-pilot.isotopo.json handoff --from edge --to lane2
isotopo bundle store-pilot.isotopo.json handoff --from edge --to lane2 --check
```

用 `handoff/README.txt` 核对端点。在装有 CLI 的机器上运行 `isotopo studio handoff/project.isotopo.json`，断网也能继续编辑。复核通过说明这套文件彼此匹配。要判断实际换了哪根线，仍需[与旧工程对比](/zh/articles/verify-architecture-diagram-changes)。

## 共享组件身份，分别定义关系

[Kubernetes 双视图教程](../examples/kubernetes-architecture.md)说明了 Service 到 Pod 的请求关系，与 ReplicaSet 到 Pod 的拥有关系为何不同。两张图共享概念副本，但不能共享一套不加区分的箭头含义。

示例由 `inventory.json` 保存 Pod ID、标签、范围和状态，`scripts/views.py` 分别定义固定对象、连线和位置，生成两个 JSON 图表文档与一份范围说明，再交给渲染器生成 SVG。

| 修改位置 | 影响的结果 | 需要核对 |
| --- | --- | --- |
| 清单中的 ID、标签 | 两个图源里的对应 Pod | 身份与名称一致 |
| 清单中的副本列表 | 两个视图的节点与对应边 | 两图描述同一组概念副本 |
| 生成器中的视图规则 | Service 或 ReplicaSet 连线 | 箭头语义正确 |
| 渲染器固定版本 | 导出的 SVG | 布局和渲染差异 |

清单格式由示例自行定义，生成文件才是 iso-topology 图表文档。两者都不是 Kubernetes 资源清单，不应执行 `kubectl apply`。范围说明单独保存，不向 DSL 添加未定义字段。

## 跑一次实际修改

克隆[示例仓库](https://github.com/NexusFox88/iso-topology-diagrams-example)，准备 Python 3.10 或更高版本，以及共享清单工作流固定版本的渲染器，然后执行：

```bash
python3 -m unittest discover -s scripts -p test_views.py -v
python3 scripts/views.py
python3 scripts/views.py --check
ISOTOPO_BIN=/absolute/path/to/isotopo bash scripts/render-views.sh
```

生成器只使用 Python 标准库。`--check` 不写文件，只报告缺失或漂移的生成结果。渲染脚本会重新生成两个模型、验证并渲染两张图。

把 `multi-view/inventory.json` 里一个 Pod 改名，保留 ID，再运行渲染脚本。一起审阅清单、两个生成图源和两张 SVG。如果目前少于三个 Pod，也可以新增一个唯一 ID 的副本。示例布局限制为一至三个 Pod，这是教学模板的边界，不是渲染器限制。

## 让 CI 更新派生文件

示例的[工作流](https://github.com/NexusFox88/iso-topology-diagrams-example/blob/main/.github/workflows/multi-view.yml)检查改名传播、漂移检测和非法 ID，构建固定版本渲染器，再上传包含清单、图源、范围说明和 SVG 的 `shared-inventory-views` 产物。

PR 只提供产物，不回推生成文件。只修改清单的提交合入 main 后，工作流可以提交两份图源与两张图片的更新。若分支保护拒绝机器人推送，应下载产物并走正常评审流程。

这同步的是**已编写清单 → 图表文档 → 图片**，没有把应用代码或真实集群自动同步进清单。代码依据如何收集，见[从代码生成架构图](./architecture-diagrams-from-code.md)。

## 手工编辑应该改哪里

直接修改生成 JSON，会被下一次生成覆盖。要保留可复用规则，应修改生成器；要得到独立绘图，就把文档复制到生成目录外，再用 Studio 修改。复制品成为新的可编辑源头，不再自动跟随原清单。

把清单用于自己的集群时，按对应部署核对 Pod 标签、selector 和 ownerReferences。

[继续编辑 AI 生成的图](./edit-ai-generated-diagrams.mdx) · [构图指南](./build.md) · [发布图像](../../getting-started/05-publishing.md)

如果多张图描述不同时间的系统状态，请明确区分：[当前架构与目标架构](./current-and-target-architecture.md)。

## 切换视图时跟住 Till 2

在 Studio 的导出菜单中选择**两种视图与工程 → 定位对象**。下载后也可以打开 `views.html`。在图上或对象列表中选中 Till 2，按 → 进入等距图，按 ← 返回。原路径继续高亮，顶面轮廓跟随选中的对象。

带本地图形符号、等高且对齐的长方体设备之间采用直连时，交付包可以包含 `turn.svg`，从平面图到等距图播放一次。其他几何、品牌图标或路由需要不同处理时，定位器直接切换两幅原图。分段绘制的连线或无法嵌入的素材可能不支持交互预览，两幅原始静态图仍会保留。
