---
title: "从第一次绘图到交付的常见问题"
sidebarTitle: "常见问题"
description: "根据图源、编辑、导出和 Agent 接入中的具体问题查找解决办法。"
---

## 可以直接让 Agent 绘图吗？

可以。先[接入现有客户端](/zh/integrations)。有终端权限时使用 CLI，支持 stdio 时也可以使用 [MCP](/zh/agent/MCP)。

## 能从代码仓库自动生成架构图吗？

让 Agent 检查仓库中的入口、配置和调用关系，再生成图源。引擎可以检查图源和渲染结果，业务依赖仍需用代码、部署配置或运行记录核实。

## 本地渲染是否意味着数据不会离开机器？

渲染器与模型客户端分别运行。请检查客户端发送的上下文、工具输出和模型服务的处理方式。[查看数据边界](/zh/guides/local-rendering-and-data)。

## Agent 生成的图可以继续改吗？

保留 `.isotopo.json` 工程，再用 [Studio](/zh/guides/studio) 打开。只有导出图片时无法恢复完整编辑状态。

## 选 D2、YAML 还是 JSON？

简短关系图用 D2，手动排版和修复用 YAML，程序生成可以用 JSON。[对比支持范围](/zh/guides/choose-format)。

## 怎样表达服务边界和副本？

用[嵌套分组](/zh/getting-started/03-grouping)表达边界，使用 [stack 和标注](/zh/getting-started/04-replicas-annotations)表示副本与数量。

## 每个节点都需要坐标吗？

不需要。先试[自动布局或相对位置](/zh/guides/layout)，只为必须固定的部件指定坐标。

## 为什么拖动之后不再自动排列？

拖动可能将布局关系转换成显式位置。撤销操作，或在副本里[恢复图源声明](/zh/concepts/source-and-layout)。

## Studio 会自动保存吗？

本机服务会将可解析且非空的修改保存到绑定文件。静态 HTML 的草稿保留在浏览器中。查看保存状态后再切换编辑者。

## 标签和连线为什么仍会重叠？

检查可用宽度、手动途经点、标签长度和布局间距。按[质量检查](/zh/guides/quality)逐项排查。

## 为什么有 SVG 却生成不了 PNG？

快照还需要受支持的栅格化工具。运行 `isotopo doctor`，参考[导出指南](/zh/getting-started/05-publishing)。

## 安装 latest 后为何找不到文档中的选项？

网站跟随主分支。运行 `isotopo version`，并确认路径中没有旧版命令。查看[安装说明](/zh/getting-started/01-install)。

## 导出的 SVG 可以直接当编辑器用吗？

SVG 用来展示。交互预览可打开 `topology.html`，需要写回工程时使用 Studio。

## 怎样把绘图能力嵌入自己的应用？

用 [Go API](/zh/reference/api) 在程序内绘图，或查看[应用接入](/zh/guides/embed)。从[最小示例](/zh/reference/examples)开始。
