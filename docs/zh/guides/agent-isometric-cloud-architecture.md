---
title: "画一张可编辑的 AWS 架构图"
sidebarTitle: "AWS 架构图"
description: "用同一份工程对照 AWS 双可用区的等距图和平面图，找出跨区写入。再用独立的 ECS 示例练习插入 SQS。"
mode: "wide"
---

用户从 **Web B** 下单。打开 [aws-dual-az.isotopo.json](/assets/plates/aws-dual-az.isotopo.json)，沿 **API B** 的实线找出接收写入的实例。再切到平面图，看虚线从哪里出发。

<div className="iso-blueprint is-isometric not-prose" lang="zh">
<div className="iso-view-tools">
<a href="/assets/plates/aws-dual-az.isotopo.json" download="aws-dual-az.isotopo.json">下载工程 ↓</a>
<div className="iso-view-choice"><button type="button" data-swap="">切到平面图</button><button type="button" data-pair="" aria-pressed="false">对照</button></div>
</div>
<div className="iso-drawings" aria-live="polite">
<div className="iso-drawing"><a href="/assets/solutions/aws-dual-az-plan.svg" target="_blank" rel="noopener"><img src="/assets/solutions/aws-dual-az-plan.png" alt="两台 API 都写入 RDS 主库。紫色虚线表示主备复制。" /></a><div className="iso-legend"><a href="/assets/solutions/aws-dual-az-plan.svg" target="_blank" rel="noopener">平面图 SVG ↗</a> 两台 API 都写入 RDS 主库。紫色虚线表示主备复制。</div></div>
<div className="iso-drawing"><a href="/assets/plates/aws-dual-az.svg" target="_blank" rel="noopener"><img src="/assets/plates/aws-dual-az.png" alt="两组私有服务分处两个可用区。API B 的写入要跨区。" /></a><div className="iso-legend"><a href="/assets/plates/aws-dual-az.svg" target="_blank" rel="noopener">等距图 SVG ↗</a> 两组私有服务分处两个可用区。API B 的写入要跨区。</div></div>
</div>
</div>

API B 的写入从 B 区跨到 A 区的 **RDS 主库**。两条实线都指向这里。跨区虚线从主库指向备用实例，表示同步复制。[查看故障切换分析和两页演示稿](/zh/solutions/aws-multi-az)

## 在另一张 ECS 应用图里加上 SQS

这次只看服务间的调用。API 原本直接调用 Worker，改完后由队列接收任务。先练习一次改名。

[在线修改这张 AWS 图](https://nexusfox88.github.io/iso-topology/?example=aws)。把 **API / ECS** 改成 **Orders**，点击 **Apply label**，导出 SVG 并保存项目。用 [Studio](./studio.md) 打开下载的项目继续修改。

![AWS 应用：客户端经过 ALB 访问 ECS API，API 连接 ElastiCache、RDS 和 ECS Worker](/assets/aws-agent/before.svg)

[查看完整 SVG](/assets/aws-agent/before.svg) · [下载可编辑项目](/assets/aws-agent/before.isotopo.json) · [English](/guides/agent-isometric-cloud-architecture)

图中使用 [AWS 官方架构图标](https://aws.amazon.com/architecture/icons/)及其原始类别色，配合白色等距底座。这张图说明应用之间的关系；需要讨论 VPC、子网和可用区时，可以另外画一张部署视图。

## 先动手改一处

下载上面的项目，在文件所在目录运行下面的命令。需要 Node.js 和 npm。

```bash
npx --yes --package=@nexusfox88/iso-topology@latest isotopo studio before.isotopo.json
```

选中 **API / ECS**，把显示名称改成 **Orders**。等 Studio 保存后关闭服务，把文件改名为 `orders.isotopo.json`。也可以直接[下载已改名的项目](/assets/aws-agent/orders.isotopo.json)。

## 把改过的项目交给 Claude Code

在这个文件夹里，把下面的请求交给 Claude Code 或能读写本地文件的 Agent。

```text
用 iso-topology 打开 orders.isotopo.json。保留名为 Orders 的 ECS 节点和现有布局。
只把 API 到 Worker 的直连换成 Orders → Amazon SQS → Worker。
保存为 orders-queued.isotopo.json，重新打开，导出 SVG。
列出哪些旧节点移动了，哪些连接改变了。
```

[下载加队列后的项目](/assets/aws-agent/orders-queued.isotopo.json)。我们在 Studio 改名，用 CLI 重放加队列的修改。六个原有节点的位置都没变。若图上又出现 **API / ECS**，先检查 Agent 读的是哪个文件。

### 只看 SQS，能发现用错了文件吗？

[原始模板加队列](/assets/aws-agent/after.isotopo.json)和[改名后再加队列](/assets/aws-agent/orders-queued.isotopo.json)都能画出七个节点、七条箭头。六个旧节点的位置也都没变。把这两个文件下载到同一目录，运行下面的检查。

```sh
isotopo design after.isotopo.json template
isotopo design orders-queued.isotopo.json saved
```

分别打开两个目录下的 `topology.svg`，看 ALB 右边的服务。`template` 显示 **API / ECS**，`saved` 显示 **Orders**。两张图的 SQS 都接对了，只有第二张保留了同事的改名。交接时把最后一次保存的项目发给 Agent。

从代码开始可以看[运单应用的 Claude Code 录屏](/zh/guides/claude-code-architecture-diagram)。如果想从原始模板重新画，使用下面的请求。

## 让 Agent 画出第一张图

在允许 Agent 保存文件的项目目录中，把这段请求粘贴到它的聊天窗口：

```text
如果尚未安装 iso-topology，请按照官方说明安装：
https://iso-topology.beauty/getting-started/01-install

画出这个待讨论的 AWS 应用方案：
Client → Application Load Balancer → 运行在 Amazon ECS 上的 API。
API 使用 Amazon RDS for PostgreSQL 和 Amazon ElastiCache。
API 调用同样运行在 ECS 上的 Worker，Worker 将结果写入 RDS。

从这个可编辑示例开始：
https://iso-topology.beauty/assets/aws-agent/before.isotopo.json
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
https://iso-topology.beauty/assets/aws-agent/after.isotopo.json

修改我已经保存的项目，重新渲染，让我看到变化。
保存更新后的项目，再重新打开，确认修改还在。
```

![加入 SQS 后的 AWS 应用：API 将任务放入队列，Worker 消费任务，原有服务保持位置](/assets/aws-agent/after.svg)

API 现在把任务提交到 SQS，由 Worker 消费。数据库和缓存的连接保持原样。这里的箭头表示任务流向；实际接收消息时，由 Worker 轮询 SQS。

[查看修改后的完整 SVG](/assets/aws-agent/after.svg) · [下载修改后的项目](/assets/aws-agent/after.isotopo.json) · [查看图源差异](https://nexusfox88.github.io/iso-topology/files/2a35f019f13267a46fde2b9643685029b2e3847f5cc91b0e12c11aa4290522e5/change.diff.txt)

示例为 SQS 留出了空间，修改前后六个原有节点的坐标一致。两份项目重新打开都能重现对应的 SVG，后续修改 Worker 名称也能保存并重开。图比较拥挤时，可以先让 Agent 给这条路径腾出空间，再加入组件。

## 在 Studio 中调整

下载修改后的项目，用 `isotopo studio after.isotopo.json` 调整队列。等保存完成后，从同一份文件导出。

```bash
isotopo design after.isotopo.json out/aws
```

将 `out/aws/topology.svg` 放进文档，保留 `out/aws/project.isotopo.json` 继续编辑。[如何保留手动布局](/zh/guides/studio#保留自动构图的项目模式)

## 换成你自己的应用

将示例中的组件和关系换成自己的系统。已有部署可以让 Agent 阅读 Terraform、Kubernetes 配置或应用代码，并指出每条连接的来源。[从代码生成架构图](/zh/guides/architecture-diagrams-from-code)介绍了怎样核对这些关系。

想看更详细的修改过程，可以继续阅读[给已有架构增加队列](/articles/edit-architecture-diagrams-with-ai)。还没决定该画哪些细节，可以先选择[架构视图](/guides/choose-architecture-view)，或看看 [Mermaid 与等距图的对比](/articles/mermaid-to-isometric-architecture-diagrams)。

## 双可用区部署图

如果 A 区停了，哪条路径还能接单？沿着负载均衡器的另一条线看，B 区还有自己的 Checkout 和 Pricing。检查故障恢复能力时，还要核对实际的健康检查、容量和共享数据依赖。

![负载均衡器将请求分到两个可用区，各有一条结账和定价路径](/assets/cases/aws-failure-domains.svg)

[下载双可用区模板](/assets/gallery/aws-two-az.yaml) · [俯视图](/assets/cases/aws-failure-domains-top.svg)

```bash
npx --yes --package=@nexusfox88/iso-topology@latest isotopo studio aws-two-az.yaml
```

如果你想先在浏览器里拖拽云组件，再决定是否用 Agent 维护图源，可以[比较三种等距图编辑方式](./open-source-architecture-diagram-tools.md)。

[下载双可用区项目，试试跨区伸缩组和按比例定位的连接端口](/zh/guides/cloud-services)。
