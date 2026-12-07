---
title: "让 Agent 画一张 AWS 架构图"
sidebarTitle: "绘制 AWS 架构图"
description: "从 ECS 应用画起，再加入 SQS，保留已有节点位置。提供 AWS 官方图标、修改前后项目和本地 Studio 操作步骤。"
---

把应用的组成告诉 Coding Agent，得到一张可以继续修改的架构图。这个例子从运行在 ECS 上的 API 和后台 Worker 开始，再在两者之间加入 SQS 队列。

![AWS 应用：客户端经过 ALB 访问 ECS API，API 连接 ElastiCache、RDS 和 ECS Worker](/assets/aws-agent/before.svg)

[查看完整 SVG](/assets/aws-agent/before.svg) · [下载可编辑项目](/assets/aws-agent/before.isotopo.json) · [English](/guides/agent-isometric-cloud-architecture)

图中使用 [AWS 官方架构图标](https://aws.amazon.com/architecture/icons/)及其原始类别色，配合白色等距底座。这张图说明应用之间的关系；需要讨论 VPC、子网和可用区时，可以另外画一张部署视图。

## 让 Agent 画出第一张图

在允许 Agent 保存文件的项目目录中，把这段请求粘贴到它的聊天窗口：

```text
如果尚未安装 iso-topology，请按照官方说明安装：
https://iso-topology.mintlify.site/getting-started/01-install

画出这个待讨论的 AWS 应用方案：
Client → Application Load Balancer → 运行在 Amazon ECS 上的 API。
API 使用 Amazon RDS for PostgreSQL 和 Amazon ElastiCache。
API 调用同样运行在 ECS 上的 Worker，Worker 将结果写入 RDS。

从这个可编辑示例开始：
https://iso-topology.mintlify.site/assets/aws-agent/before.isotopo.json
保留示例的 AWS 官方图标、白色背景和灰色连线。
将项目保存到本地，渲染并检查文字、箭头。
给我 SVG 和可编辑项目的文件链接，不要只返回图源文本。
```

Agent 会下载项目并在本地出图。完成后应当得到一张图片或 `topology.svg` 链接，以及 `project.isotopo.json`。项目包含图源、布局状态和内嵌图标，下一次修改可以接着使用。

如果习惯自己安装，先完成 [Quickstart 中的安装步骤](/zh/quickstart#first-time-install-iso-topology)，再发送同一段请求。能执行命令的 Agent 可以直接使用 CLI；需要结构化工具调用的客户端也可以[接入 MCP](/agent/clients)。

## 接着加一个队列

在同一个聊天中继续：

```text
打开刚才保存的 AWS 架构图，在 API 和 Worker 之间加入 Amazon SQS：
API → SQS → Worker。保留其他关系和已有节点位置。
SQS 图标和样式参考这个项目：
https://iso-topology.mintlify.site/assets/aws-agent/after.isotopo.json

修改我已经保存的项目，重新渲染，让我看到变化。
保存更新后的项目，再重新打开，确认修改还在。
```

![加入 SQS 后的 AWS 应用：API 将任务放入队列，Worker 消费任务，原有服务保持位置](/assets/aws-agent/after.svg)

API 现在把任务提交到 SQS，由 Worker 消费。数据库和缓存的连接保持原样。这里的箭头表示任务流向；实际接收消息时，由 Worker 轮询 SQS。

[查看修改后的完整 SVG](/assets/aws-agent/after.svg) · [下载修改后的项目](/assets/aws-agent/after.isotopo.json) · [查看图源差异](https://raw.githubusercontent.com/NexusFox88/iso-topology/bbec870957a27d18668f72e692ed937d98d6370b/docs/assets/aws-agent/change.diff.txt)

示例为 SQS 留出了空间，修改前后六个原有节点的坐标一致。两份项目重新打开都能重现对应的 SVG，后续修改 Worker 名称也能保存并重开。图比较拥挤时，可以先让 Agent 给这条路径腾出空间，再加入组件。

## 在 Studio 中调整

让 Agent 用本地 Studio 打开保存的项目，或者在下载文件所在目录的终端中运行：

```bash
isotopo serve before.isotopo.json
```

打开命令输出的本地地址，修改组件名称或位置并保存。下次让 Agent 继续修改时，交给它最新项目。具体操作见[修改时保留已有布局](/guides/preserve-diagram-layout)。

如果只需要渲染下载的项目，可以运行：

```bash
isotopo design before.isotopo.json out/aws
```

图片在 `out/aws/topology.svg`，保存的项目在 `out/aws/project.isotopo.json`。文档可以直接使用 SVG；发布平台需要 PNG 时，按照[导出说明](/getting-started/05-publishing)转换。在手机上阅读，可打开完整 SVG 放大查看服务名称。

## 换成你自己的应用

将示例中的组件和关系换成自己的系统。已有部署可以让 Agent 阅读 Terraform、Kubernetes 配置或应用代码，并指出每条连接的来源。[从代码生成架构图](/zh/guides/architecture-diagrams-from-code)介绍了怎样核对这些关系。

想看更详细的修改过程，可以继续阅读[给已有架构增加队列](/articles/edit-architecture-diagrams-with-ai)。还没决定该画哪些细节，可以先选择[架构视图](/guides/choose-architecture-view)，或看看 [Mermaid 与等距图的对比](/articles/mermaid-to-isometric-architecture-diagrams)。
