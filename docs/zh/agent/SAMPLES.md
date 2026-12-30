---
title: "可下载的节点和拓扑图源"
sidebarTitle: "样例图源"
description: "找到适合的节点或完整场景，打开原始输入并与对应的渲染结果对照。"
---

[下载 Leaf-Spine 网络工程](/assets/solutions/fabric.isotopo.json)。分别用 `isotopo render --projection top` 和 `--projection iso` 打开同一拓扑，对照[两种视图](/zh/solutions/data-center-network)。[仓库中的操作示例](https://github.com/NexusFox88/iso-topology/tree/main/samples)包含完整命令和 Git 对比。

## 使用源文件

点击名称打开对应输入。相同目录下的 `expected.svg` 是用于回归比对的渲染结果。先找最接近目标的结构，再看[操作示例](/zh/agent/RECIPES)了解各个字段。

## 单个节点

| 图源 | 可以观察的内容 |
|---|---|
| [`array2d`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/array2d/input.yaml) | 二维阵列 |
| [`array3d`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/array3d/input.yaml) | 三维阵列 |
| [`circle`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/circle/input.yaml) | 球体阴影与顶面标签 |
| [`cloud`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/cloud/input.yaml) | 外部云服务轮廓 |
| [`cloud-styled`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/cloud-styled/input.yaml) | 自定义云形状样式 |
| [`composite`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/composite/input.yaml) | 多部件组合 |
| [`custom-path`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/custom-path/input.yaml) | 自定义路径 |
| [`cylinder`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/cylinder/input.yaml) | 圆柱与存储轮廓 |
| [`effect-pipeline`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/effect-pipeline/input.yaml) | 多种效果叠加 |
| [`faces-demo`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/faces-demo/input.yaml) | 表面填充和细节 |
| [`group`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/group/input.yaml) | 带子项的分组 |
| [`hexprism`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/hexprism/input.yaml) | 六棱柱 |
| [`iso-text`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/iso-text/input.yaml) | 等距文字 |
| [`person`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/person/input.yaml) | 人物轮廓 |
| [`person-effects`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/person-effects/input.yaml) | 人物效果 |
| [`prism-walls`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/prism-walls/input.yaml) | 棱柱的可见侧面 |
| [`rack`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/rack/input.yaml) | 机架与插槽 |
| [`rectangle`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/rectangle/input.yaml) | 矩形基础部件 |
| [`wedge`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/wedge/input.yaml) | 楔形几何 |

## 完整拓扑

| 图源 | 可以观察的内容 |
|---|---|
| [`ai-platform`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/ai-platform/input.yaml) | AI平台与中心组件 |
| [`auto-flow`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/auto-flow/input.yaml) | 根据连线自动排版 |
| [`bodyocc-hidden-node`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/bodyocc-hidden-node/input.yaml) | 节点被完全遮挡时的诊断 |
| [`bodyocc-partial-shadow`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/bodyocc-partial-shadow/input.yaml) | 局部遮挡与阴影 |
| [`cjk-screen-label`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/cjk-screen-label/input.yaml) | 中文屏幕标签 |
| [`clickhouse-hub`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/clickhouse-hub/input.yaml) | ClickHouse上下游 |
| [`data-fabric`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/data-fabric/input.yaml) | 数据编排与分区 |
| [`depthsort-author-order`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/depthsort-author-order/input.yaml) | 按声明顺序绘制 |
| [`depthsort-cross-group`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/depthsort-cross-group/input.yaml) | 跨组深度排序 |
| [`devtool-pipeline`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/devtool-pipeline/input.yaml) | 开发工具流水线 |
| [`duckdb-handdrawn`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/duckdb-handdrawn/input.yaml) | DuckDB手绘风格 |
| [`eval-route-mixed`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/eval-route-mixed/input.yaml) | 混合路径评估 |
| [`group-content`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/group-content/input.yaml) | 分组内部的正文内容 |
| [`lakehouse-agent`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/lakehouse-agent/input.yaml) | 湖仓与Agent服务 |
| [`langchain-app`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/langchain-app/input.yaml) | LangChain应用链路 |
| [`microservice`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/microservice/input.d2) | 微服务的请求路径 |
| [`node-design-system`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/node-design-system/input.yaml) | 六种节点家族 |
| [`plan-view-2d`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/plan-view-2d/input.yaml) | 俯视投影 |
| [`platform-board`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/platform-board/input.yaml) | 平台组件面板 |
| [`rag-pipeline`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/rag-pipeline/input.yaml) | RAG检索链路 |
| [`repair-route-crossing`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/repair-route-crossing/input.yaml) | 连线交叉修复 |
| [`repair-route-tunnel`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/repair-route-tunnel/input.yaml) | 穿过节点的路径修复 |
| [`structured-nodes`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/structured-nodes/input.yaml) | 结构化标题与字段 |
| [`technical-system`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/technical-system/input.yaml) | 技术架构系统 |
| [`theme-clean-light`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/theme-clean-light/input.yaml) | 浅色主题 |
| [`theme-clickhouse-dark`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/theme-clickhouse-dark/input.yaml) | ClickHouse深色主题 |
| [`theme-handdrawn-paper`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/theme-handdrawn-paper/input.yaml) | 纸张与手绘效果 |
| [`theme-navy-glass`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/theme-navy-glass/input.yaml) | 深蓝玻璃效果 |
| [`training-compute`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/training-compute/input.yaml) | 训练计算资源 |
| [`vpc-boundary`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/vpc-boundary/input.yaml) | VPC边界 |
