<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/wordmark-dark.svg">
    <img src="docs/assets/wordmark-light.svg" alt="iso-topology" width="240" height="50">
  </picture>
</div>

<h1 align="center">让架构图跟代码一起演进。</h1>

用 VS Code 或 Cursor 画架构图，也可以让编程 Agent 修改同一份工程。用平面图核对连接，在 Git 里审查改动，再从同一版本导出 2.5D 演示图。

<p align="center">
  <a href="https://marketplace.visualstudio.com/items?itemName=NexusFox88.iso-topology"><strong>安装 VS Code 扩展</strong></a> ·
  <a href="https://nexusfox88.github.io/iso-topology/?example=replica">在线试改</a> ·
  <a href="https://iso-topology.beauty/zh/guides/embed">集成到我的应用</a> ·
  <a href="#让-agent-画第一张图">让 Agent 画图</a> ·
  <a href="#手动安装">安装 CLI</a> ·
  <a href="https://iso-topology.beauty/zh/evaluation">动手评测</a> ·
  <a href="https://iso-topology.beauty/gallery">作品示例</a> ·
  <a href="https://iso-topology.beauty/zh">中文文档</a> ·
  <a href="README.md">English</a>
</p>

## 从第一条连线到一次架构评审

第一次用，先[把订单服务连到缓存](https://iso-topology.beauty/zh/integrations/vscode)。桌面扩展自带渲染器，打开[两节点工程](docs/assets/editor/orders-cache.isotopo.json)就能改图。也可以点 **Start a Diagram** 从空白开始。

系统复杂起来后，值班同事关心数据从哪里进来，评审会上大家想看整套系统。拿 ClickHouse 举例，在 **Preview with Source** 里点 **ClickPipes** 就能定位到 YAML。切到 **Plan** 核对五条外部连接，再从同一份工程导出 **Isometric** 等距图。

[![VS Code 中选中 ClickPipes，左侧定位到相应的 YAML](docs/assets/editor/clickhouse-hero.png)](https://iso-topology.beauty/zh/articles/clickhouse-two-views)

[下载 ClickHouse 工程](docs/assets/plates/clickhouse.isotopo.json) · [29 秒看完第一次画图](https://iso-topology.beauty/assets/editor/orders-cache.mp4) · [在 Cursor 里审查告警分支](https://iso-topology.beauty/zh/integrations/cursor) · [在 Obsidian 中引用](https://iso-topology.beauty/zh/integrations/obsidian)

**已有依赖数据？** 画出 [PaymentService 的两跳上游](https://iso-topology.beauty/zh/guides/embed#eventcatalog)，或在两种视图中追踪 [Quarkus 请求如何到达 H2](https://iso-topology.beauty/zh/guides/embed#quarkus)。

## 审查一次换线

| [平面图里核对 C17](docs/assets/office-network/office-network-flat.svg) | [等距图里看影响范围](docs/assets/office-network/office-network.svg) |
|:---:|:---:|
| [![橙线从 Access B 接到 Build 02，Access A 仍连接 Rack A。](docs/assets/office-network/office-network-flat.png)](docs/assets/office-network/office-network-flat.svg) | [![Build 02 位于两台机柜中间，唯一的网线通向左侧绿色交换机。](docs/assets/office-network/office-network.png)](docs/assets/office-network/office-network.svg) |

**接对了交换机，端口呢？** 两份提案都把 Build 02 接到了 Access B，只有一份接在工单指定的 B08。[下载两份提案](https://github.com/NexusFox88/iso-topology-diagrams-example/releases/download/office-c17-preview.1/Trace-C17.zip)，解压后打开 `zh.html`，或[用 VS Code 和 Obsidian 试着改一次](https://github.com/NexusFox88/iso-topology-diagrams-example/blob/main/office-wiring/try.zh-CN.md)。

[审查这次换线](https://iso-topology.beauty/zh/solutions/office-network) · [可编辑工程](docs/assets/office-network/office-network.isotopo.json) · [换线回放](https://iso-topology.beauty/assets/office-network/c17.mp4) · [CLI 练习包](https://nexusfox88.github.io/iso-topology/files/1f2bbc9ea7dda5ba0e81aebb45a63b24794092c28365143e5fe2c0a5cec934ce/office-network.zip)

[检查叶脊网络故障](https://iso-topology.beauty/zh/solutions/data-center-network) · [可编辑工程](docs/assets/solutions/fabric.isotopo.json) · [在 GitHub Actions 里复现两次改动](https://github.com/NexusFox88/iso-topology-diagrams-example/tree/main/network-review)

## 在浏览器里改一处

在同一份工程中拖动服务、换线，对照平面图和等距图。

[AWS](https://nexusfox88.github.io/iso-topology/aws/) · [Azure](https://nexusfox88.github.io/iso-topology/azure/) · [Google Cloud](https://nexusfox88.github.io/iso-topology/gcp/) · [办公室网络](https://nexusfox88.github.io/iso-topology/network/)

[追踪一次跨区写入](https://iso-topology.beauty/zh/guides/agent-isometric-cloud-architecture)。打开 [AWS 双区工程](docs/assets/plates/aws-dual-az.isotopo.json)，沿平面图找到 API B 的写入端点，再切到[等距图](docs/assets/plates/aws-dual-az.svg)看它跨过了哪个可用区边界。

**[把报表查询切到只读副本](https://nexusfox88.github.io/iso-topology/?example=replica)** · [初始项目](docs/assets/read-routing/primary.isotopo.json)

点击 **Read from Replica**。[对照修改前后的读写路径](https://iso-topology.beauty/zh/guides/open-source-architecture-diagram-tools)，确认报表从副本读取，订单仍写入主库。

**[给 AWS 服务改名](https://nexusfox88.github.io/iso-topology/?example=aws)** · [初始项目](docs/assets/aws-agent/before.isotopo.json)

把 **API / ECS** 改成 **Orders**，点击 **Apply label** 并下载项目。接着[在 Orders 和 Worker 之间加入 Amazon SQS](https://iso-topology.beauty/zh/guides/agent-isometric-cloud-architecture)。打开[加完队列的项目](docs/assets/aws-agent/orders-queued.isotopo.json)，可以看到原有六个节点都留在原位。

[对照 AWS 平面图和等距图](https://iso-topology.beauty/zh/solutions/aws-multi-az)。沿着 API B 的写入路径找主库。

<a id="让-agent-安装并出图"></a>

## 让 Agent 画第一张图

Codex、Claude Code、Cursor、Pi 和 OpenCode 都可以用[同一份绘图 Skill](https://iso-topology.beauty/zh/agent/skill)。[查看各客户端如何加载它](https://iso-topology.beauty/zh/agent/compatibility)。

在项目目录中打开能运行命令、读写文件的编程 Agent，把这段话发给它。如果经常画图，也可以[安装绘图 Skill](#给-agent-安装绘图-skill)。

```text
请用 iso-topology 画图。如果还没安装，按这份指南安装。
https://iso-topology.beauty/zh/getting-started/01-install

画一张后台任务系统的 2.5D 架构图。客户端调用 API。
API 使用 Redis 和 Postgres，直接把任务交给 Worker。
Worker 把结果写入 Postgres。给后续要加的队列留出空间。

检查成图，说明还有哪些布局警告。
在当前目录保存 jobs.svg 和 jobs.isotopo.json。
把图给我看，并告诉我怎么用 Studio 打开项目。
```

用 Claude Code 改云架构图？[对比改道前后的图](https://nexusfox88.github.io/claude-code-architecture-diagrams/)，或[克隆示例](https://github.com/NexusFox88/claude-code-architecture-diagrams)运行 `/move-reads`。检查会拒绝把写请求送往只读副本，并核对另外四条路由。

手头已有代码？[看 Claude Code 跟踪一笔运单](https://iso-topology.beauty/zh/guides/claude-code-architecture-diagram)。Python 函数 `render_label()` 先写出 SVG，再往 SQLite 插入一行记录。打开[可编辑项目](docs/assets/claude-code/start.isotopo.json)，看看这两条箭头是否都从 Renderer 出发。

[在新会话里接着改图](https://iso-topology.beauty/zh/guides/claude-code-architecture-diagram#从保存的云架构图继续)。只把报表查询切到只读副本，保留你在 Studio 中改过的名字和位置。 从 [Studio 保存的工程](docs/assets/read-routing/studio.isotopo.json)开始。

### 手动安装

已有 Node.js 20+ 和系统 `tar` 时，在终端运行下面两条命令。也可以[直接安装 macOS、Linux 或 Windows 版本](https://iso-topology.beauty/zh/getting-started/01-install)。

```bash
npm install -g @nexusfox88/iso-topology@latest
isotopo doctor
```

安装后，Agent 可以直接调用 CLI。通过本地 stdio 接入 MCP 时，在[客户端配置](https://iso-topology.beauty/zh/guides/agent-clients)中使用 `npx --yes @nexusfox88/iso-topology@latest`。

### 给 Agent 安装绘图 Skill

可选的 `draw-iso-diagram` 会指导 Agent 排版、检查成图和修改已有项目。在项目目录运行下面的命令，选择 Agent 和安装范围，然后开启新会话。

```bash
npx skills add NexusFox88/iso-topology-skills --skill draw-iso-diagram
```

在绘图需求前加一句“使用 draw-iso-diagram”。Skill 会优先使用已连接的 MCP 或本地 CLI，缺少渲染器时，Agent 可以按随包指引安装。

[用 Skill 完成第一次修改](https://iso-topology.beauty/zh/agent/skill) · [Skill 源码](skills/draw-iso-diagram/SKILL.md) · [供 Agent 阅读的安装指引](llms-install.md)

<a id="第一张图之后继续推进设计"></a>

## 加一个队列，原来的服务留在原位

[在浏览器里插入队列](https://nexusfox88.github.io/iso-topology/?example=queue)，或在本地打开[五节点项目](docs/assets/articles/queue-edit/before.isotopo.json)。

> 打开保存的项目，把 API → Worker 改成 API → Queue → Worker。保留已有节点的 ID 和位置。另存一份项目和 SVG，给我看这次的改动。

[![加队列前后对照，原有五个节点位置不变，API 经 Queue 把任务交给 Worker](docs/assets/articles/queue-edit/comparison.png)](https://iso-topology.beauty/zh/articles/edit-architecture-diagrams-with-ai)

这个例子在 API 和 Worker 之间留出了放队列的空位。对比两份项目，原有五个节点的坐标都没变。重新打开[修改后的项目](docs/assets/articles/queue-edit/after.isotopo.json)，再次导出的 SVG 与上次逐字节一致。[检查报告](docs/assets/articles/queue-edit/verification.json)里还留有一条连线间距警告。

[复现这次队列修改](https://iso-topology.beauty/zh/articles/edit-architecture-diagrams-with-ai) · [查看图源差异](docs/assets/articles/queue-edit/change.diff)

已有 draw.io 文件？[用源码版 CLI 检查插入队列时是否移动了其他节点](integrations/drawio-review/)。

<a id="在-studio-完成最后的调整"></a>
<a id="需要精调时亲手接管画布"></a>

## 在 Studio 里接着改

用本地编辑器打开第一步保存的项目。如果下载了示例，把文件名换成你下载的那一份。

```bash
isotopo studio jobs.isotopo.json
```

![本地 Studio 的画布、图源、属性面板和问题列表](docs/assets/studio.png)

拖动节点，或调整一条连线。Studio 会把修改写回打开的文件。等界面显示已保存，让 Agent 重新读取这份文件，再改下一处。

- [看 Codex、Studio 和 Claude Code 怎么接力改图](https://iso-topology.beauty/zh/agent/skill-handoff)。在 Studio 里把节点改名为 **Trace store** 并拖到新位置，下一位 Agent 继续编辑时保留了名称和位置。
- [用自己的 Logo 画物流架构图](https://iso-topology.beauty/zh/examples/custom-logos)。在 Studio 里替换调度中心的标志。[Kite 项目](docs/assets/kite/kite.isotopo.json)内嵌了七个 SVG，同事离线打开时只需要项目文件。

[Studio 操作指南](https://iso-topology.beauty/zh/guides/studio) · [离线分享与评审](https://iso-topology.beauty/zh/guides/share-a-diagram) · [保留手动布局](https://iso-topology.beauty/zh/guides/preserve-diagram-layout) · [Codex 操作记录](https://iso-topology.beauty/zh/agent/skill-session)

<a id="让视觉结构解释系统结构"></a>

## 这次要把图交给谁？

| 任务 | 可直接打开的例子 |
|---|---|
| 向业务团队解释为什么两个可用区只有一个写入点 | [两页 AWS 汇报和工程](https://iso-topology.beauty/zh/solutions/aws-multi-az) |
| 停交换机前查受影响设备，交付端口表 | [两个 42U 机柜和完整回放](https://iso-topology.beauty/zh/guides/switch-shutdown) · [接错端口的 PR](https://github.com/NexusFox88/iso-topology-diagrams-example/pull/5) |
| 同时维护支付概览和订单写入路径 | [同一个工程的五张图](https://iso-topology.beauty/zh/guides/keep-diagram-views-consistent) |
| 让 Agent 添加缓存，检查漏画的服务和意外移位 | [保留 24 个位置和 27 条走线](https://iso-topology.beauty/zh/guides/add-cache-without-reflow) |

## 更多可编辑示例

[对照同一条 RAG 链路的 Mermaid 与等距图](https://iso-topology.beauty/articles/mermaid-to-isometric-architecture-diagrams) · [RAG 图源](docs/assets/articles/mermaid-isometric/02-rag.yaml)

<a id="逐个看清-agent-应用的组成"></a>

### LangChain 与 LangGraph

[![LangGraph 运行时与模型、工具、检索服务及 LangSmith 的连接](docs/assets/langchain-app.svg)](docs/assets/langchain-app.svg)

沿实线看运行时调用了哪些工具。LangSmith 和运行时之间的虚线表示观测关系。

[修改 LangChain 示例](https://iso-topology.beauty/examples/langchain-agent-architecture) · [YAML 图源](samples/topology/langchain-app/input.yaml) · [SVG](docs/assets/langchain-app.svg)

<a id="同样可编辑另一种视觉表达"></a>

### DuckDB 数据分析

[![手绘风格的 DuckDB 架构图，按数据源、摄取、转换、BI 和 AI 分组](docs/assets/duckdb-handdrawn.svg)](docs/assets/duckdb-handdrawn.svg)

哪些工具写入数据，哪些工具发起查询？从图中央的 DuckDB 出发，沿箭头看各组工具的分工。

[修改 DuckDB 示例](https://iso-topology.beauty/examples/duckdb-analytics-ecosystem) · [YAML 图源](samples/topology/duckdb-handdrawn/input.yaml) · [SVG](docs/assets/duckdb-handdrawn.svg) · [调整图的风格](https://iso-topology.beauty/guides/styling)

## 把架构图留在工作流里

把项目和 SVG 一起提交。评审时，除了看图，还可以[用 GitHub Actions 检查写入路径](https://iso-topology.beauty/zh/articles/verify-architecture-diagram-changes)。即使图能正常渲染，订单也可能写错库。

习惯用文本维护架构图，可以[选择 YAML、JSON 或 D2](https://iso-topology.beauty/guides/choose-format)。YAML 支持完整的 Studio 画布编辑。SVG 在本地渲染，[导出 PNG](https://iso-topology.beauty/getting-started/05-publishing) 需要栅格化工具。

<details>
<summary><strong>用五行 D2 画一张图</strong></summary>

把下面的内容保存为 `scene.d2`。

```d2
user: User { shape: person }
api: API Gateway
db: Database { shape: cylinder }
user -> api: HTTPS
api -> db: query
```

安装 CLI 后，在终端运行下面的命令。

```bash
isotopo render scene.d2 ./out
isotopo serve scene.d2
```

打开 `out/topology.svg`，或打开 `serve` 打印的本地 URL 编辑图源并预览。

</details>

## 接入你的工程流程

| 工作方式 | 入口 |
| --- | --- |
| 接入编程 Agent | [快速开始](https://iso-topology.beauty/zh/quickstart) · [客户端接入](https://iso-topology.beauty/zh/guides/agent-clients) · [MCP 参考](https://iso-topology.beauty/agent/MCP) · [Agent Skills](skills/README.md) |
| 在脚本中自动出图 | [第一次渲染](https://iso-topology.beauty/zh/guides/cli-quickstart) · [CLI 参考](https://iso-topology.beauty/reference/cli) |
| 在 Go 中集成渲染与编辑 | [Go API](https://iso-topology.beauty/reference/api) · [包参考](https://pkg.go.dev/github.com/NexusFox88/iso-topology) |
| 编写完整场景 | [YAML 参考](https://iso-topology.beauty/reference/dsl-yaml) · [Agent 配方](https://iso-topology.beauty/agent/RECIPES) |

## 可选的使用统计

使用统计**默认关闭**。先运行 `isotopo telemetry preview` 在本地查看示例，预览不会发送数据。运行 `isotopo telemetry enable` 后，当前系统用户的 CLI、本地 MCP 服务和本地 Studio 共用这项设置。用 `isotopo telemetry status` 查看当前状态。

每条事件只包含随机安装标识、使用入口、操作类型、结果、版本、操作系统类别和 CPU 架构。Studio 统计本地服务启动和成功保存的次数，包括自动保存。不会发送图纸、提示词、命令参数、文件路径、报错原文或账号信息。Go 库、SDK 桥接接口和导出文件不发送遥测。

Cloudflare 接收请求时能看到连接 IP。转发服务仅将[允许的操作](cmd/internal/telemetry/events.json)和上述字段发送到美国区 PostHog，使用固定占位地址替代 IP，并关闭地理位置解析和个人档案。同一安装标识的多次操作可以关联。

- `isotopo telemetry disable` 关闭统计并删除本地标识。`isotopo telemetry reset` 在已开启时更换标识。两者均不删除已上报的历史事件。
- 设置 `ISOTOPO_TELEMETRY=0`、`DO_NOT_TRACK=1`、`DNT=1` 或 `CI=true` 可禁止当前进程上报。单独设置环境变量无法开启统计。
- CLI 通过私有管道将单条事件交给一次性子进程。发送结束后子进程就退出，发送时限为 12 秒。遇到临时故障时最多重试一次，沿用本次事件的随机 UUID。没有常驻服务或磁盘队列。

## 一起打磨它

反馈渲染问题时，请附上能复现问题的最小图源、截图和预期效果。

[贡献指南](CONTRIBUTING.md) · [工程架构](CONTRIBUTING.md#navigate-the-repository) · [测试说明](CONTRIBUTING.md#before-submitting) · [报告问题](https://github.com/NexusFox88/iso-topology/issues)

Apache-2.0 · [许可证](LICENSE)。第三方素材与品牌标识保留各自适用条款。
