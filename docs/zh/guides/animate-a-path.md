---
title: "在架构图上演示一次请求"
sidebarTitle: "路径动效"
description: "让 SQL Agent 在执行前停一秒。用 Studio 调整时间，导出可离线播放的 SVG，再用同一方法对照 AWS 双入口和 Google Cloud 数据分流。"
---

Agent 什么时候才把 SQL 发给数据库？解压 [SQL 演示工程](https://nexusfox88.github.io/iso-topology/files/e81c5e9aa2640c7b229768971333201390cb3fba431e3482b53f52da8b384b5f/sql.zip)，用浏览器打开 `player.html`，暂停在 **4.40 秒**。草稿还在 **Check**，要到 **4.85 秒**才发往 **Run SQL**。

<video data-sql-walkthrough="true" controls playsInline preload="metadata" poster="/assets/field-notes/langchain-sql-agent.png" src="/assets/motion/sql.mp4" aria-label="先检查草稿，再执行 SQL" />

在下载的播放器里，可以直接看图下方的 **Draft SQL → Check**。点 **＋** 放大检查节点，也可以点图上任意位置查看细节。按 **→** 看下一步的 Run SQL，按 **Esc** 或 **−** 回到全图。

## 给评审多留半秒

[安装 iso-topology 0.29.0 或更高版本](/zh/getting-started/01-install)。在解压目录里运行 `isotopo serve project.isotopo.json`，打开 Studio。

1. 在 Studio 的导出菜单打开动效演示，选择 **打开编排**，载入 `story.motion.yaml`。
2. 找到 **Check the draft before execution**，把停顿时间从 `1000` 改成 `1500` 毫秒，按 Tab。下一步应从 **5.35 秒**开始。试一次撤销和重做。
3. 切到平面图检查两个端口，再回到等距图，点击 **下载 ZIP**。把新副本解压到另一目录。

按速度播放时，两种视图的线长不同，同一步耗时也可能不同。在 Studio 0.29.1 及以上版本中，暂停后切换视图，标记会停在同一条线的相同比例处。如果已经到达节点，已停顿的时长也会保留。多条轨道同时播放时，以最近开始的步骤为准。

工程保存结构和布局，编排文件保存顺序、时间和字幕。动效编辑暂存在当前标签页，离开前请下载。下次继续时要保留这两个文件。自己设计演示时，选中一条连线，打开动效面板，再添加下一条连线。选择 **移除动效** 即可回到静态图。

## 换个问题试试

| 阅读任务 | 可编辑工程 | 视频 |
| --- | --- | --- |
| 4.35 秒看 Dataflow 两侧的方块。原始读数和分析表分别去哪里？ | [Google Cloud](https://nexusfox88.github.io/iso-topology/files/ffea5e3212661af73b4b32d0f82112559c13fd56f353067937dd8b7167118cf6/gcp.zip) | [6 秒](/assets/motion/gcp.mp4) |
| 对照第 2 秒和第 6 秒。两个可用区各有公网地址和代理，共用哪个内部负载均衡器？这里展示两条正常路径。 | [AWS](https://nexusfox88.github.io/iso-topology/files/a382c3314aafc79a1d2b86e545bfb588a4ba631d2d58318f3bcd3f91113e3ee0/aws.zip) | [8 秒](/assets/motion/aws.mp4) |
| 暂停在 4.40 秒。哪个步骤还得等检查结束？ | [SQL Agent](https://nexusfox88.github.io/iso-topology/files/e81c5e9aa2640c7b229768971333201390cb3fba431e3482b53f52da8b384b5f/sql.zip) | [8 秒](/assets/motion/sql.mp4) |
| 第 2.80 秒，六批数据到了，先写走两批。缓冲区还剩几批？ | [ClickHouse](https://nexusfox88.github.io/iso-topology/files/0d845ef4262716d7b11e6caffc52d0d3c11b7d8a1b174e9b8ac3ab7f126a1eca/clickhouse.zip) | [11.2 秒](/assets/motion/clickhouse.mp4) |
| 第一个请求能交给哪个 Pod？在 1.75 秒暂停，再看 5.90 秒的第二个请求。 | [Kubernetes](https://nexusfox88.github.io/iso-topology/files/25eb3c031ec0e7b76de330958fae302456a58a96f3ed5610fefe2732891a5dc5/kubernetes.zip) | [9.6 秒](/assets/motion/kubernetes.mp4) |
| 哪台收银机换了交换机？对照[接错的版本](https://nexusfox88.github.io/iso-topology/files/916f0f1095bcefa5e2745a6a730a172c502317a975a74e3f1f1708220f63043d/store-wrong.zip)检查。 | [门店换线](https://nexusfox88.github.io/iso-topology/files/bd5a70b225a4e787ce3f82940103356a4fa3fda781d8a245a10b3218d0a0a057/store.zip) | [5.35 秒](/assets/motion/store.mp4) |

## 审批前先回放一次换线

解压门店换线案例。两份工程决定回放顺序，`expect.json` 应由评审者提供。在 Studio 打开 `project.isotopo.json`，从文件菜单进入工程对比，载入规则和 `before.isotopo.json`。核对两种视图，选择**下载变更回放**，离线也能复核。

```bash
isotopo verify before.isotopo.json project.isotopo.json --expect expect.json
isotopo motion changes before.isotopo.json project.isotopo.json review --expect expect.json
```

正确版本把 Till 2 从 SW-01 迁到 SW-02。错误版本增减的线数相同，改动的却是 Till 1。可以让 Agent 调用 `iso_motion` 的 `changes` 操作，传入 `baseline`、`project` 两份工程和可信的 `expect` 规则。审批时看 `review.json` 里的结论，违规版本也可以正常回放。

要看新增设备的过程，试试[在 API 和 Worker 之间加入队列](https://nexusfox88.github.io/iso-topology/files/a66c84e74b741e2c89e40c76ec02cbdcbc3a3e582388a0cfdb9926e57cc6f7d2/queue.zip)。这份案例不带规则，省略 `--expect`。如果无法确认被删除和新增的设备是否为同一对象，请并排核对两幅图。

## 改一处，看看哪一步受影响

每行都可以直接交给 Agent。自己操作时，在 Studio 载入编排，展开**编辑编排源文件**，修改对应字段并应用。下载新的 ZIP，核对清单中的工程摘要。只改时间时，原工程应该保持不变。

| 案例 | 只改一处 | 观察结果 |
| --- | --- | --- |
| SQL | 执行前的停顿改到 1500 毫秒。 | 播放 **Check**，仍会停在 **Execute** 前一刻。 |
| Google Cloud | 把 `archive` 轨道的 `start_ms` 改成 3500。 | BigQuery 分支比归档分支早出发 100 毫秒。 |
| AWS | 四条以 `b-` 开头的轨道都换成 `'#965000'`。 | 两个区仍然通往同一台 ELB。 |
| ClickHouse | 把 `throttle` 步骤的持续时间缩短至 3500 毫秒。 | 入口更早恢复，批次数保持不变。 |
| Kubernetes | 就绪步骤延长 300 毫秒，`next.timeout_ms` 同步调到 4600。 | 第二个请求会等到就绪后再出发。 |
| 门店 | 用同一条规则分别审查两个候选版本。 | 只有正确换线通过。回放直接读取工程修订。 |

试试[跟踪工具返回模型的路径](https://nexusfox88.github.io/iso-topology/files/929348a36996cb59031cc670b15ec1737b658d350f2959eadf823b0e73f0f0aa/tool-loop.zip)，或在 [Webhook 重试](https://nexusfox88.github.io/iso-topology/files/be8aeaaa2bca9dd09a0e7a06e7c69681bde25f7154e4b4e62cda4184c84874ec/webhook.zip)播放器中切换 **Third delivery succeeds** 和 **Retry budget exhausted**。两条路径都先等 500 毫秒，再等 1000 毫秒。CLI 分别使用 `--scene recovered` 和 `--scene exhausted`。独立 SVG 和视频只包含所选场景。

[区域故障演练](https://nexusfox88.github.io/iso-topology/files/027684fcdb019d4f1f6c842bbba2b4480affb4bc99bc9c913136cdc89a9148d1/regions.zip)把探测和切流放在不同时间。[两路汇合](https://nexusfox88.github.io/iso-topology/files/0160337d696a587771fbd2c56417993d43f88f58caf326c504fdd84878b70fbf/join.zip)要等两个输入都抵达才启动 Dataflow。[水位示例](https://nexusfox88.github.io/iso-topology/files/cb7174ea1ef4412ce07b0ab28af276821020b3dec86c973c232c8e44e56ca4c7/level.zip)在 0.50、2.45、5.00 和 7.95 秒依次展示空、半满、满和排空，最后标记读数缺失。这些时间和数值均来自演练设定。

## 分层时盯住端口

打开[分层案例](https://nexusfox88.github.io/iso-topology/files/11c7caabb01167e298729c969e8f6f3b30db16c9d10601bdbaf98b1a956cecc0/layers.zip)，对照 `frame-000000.svg`、`frame-003300.svg` 和 `frame-005300.svg`。随着层高变化，两根线的端点跟着设备移动。`lift` 使用独立的单场景等距编排，顶层对象必须有明确坐标。流量演示另存一份编排。打开[逐层搭建案例](https://nexusfox88.github.io/iso-topology/files/6de7c057223a0795fb2cb1cab1c018f7c6eb93f7b097f5ad4d787fb118fb0bd1/assembly.zip)，先在计算层出现前暂停，再看两根线接通后请求如何流动。播放 **Inspect** 会突出应用和相邻的计算层，随后恢复全图。

在门店案例中[导出两种视图](/zh/guides/keep-diagram-views-consistent)，打开 `views.html`，选中 Till 2 后按 →，再按 ←。对齐的简单长方体布局可以连续切换，其他支持定位的工程直接切换两幅原图。

## 用命令行复现

解压 SQL 工程后，在它的目录里执行以下命令。每次导出请选择新目录或空目录。

```bash
isotopo motion validate project.isotopo.json story.motion.yaml --json
isotopo motion export project.isotopo.json story.motion.yaml presentation --frames 1000,4400
isotopo motion export project.isotopo.json story.motion.yaml wiring --projection top
```

浏览器直接打开 `diagram.motion.svg` 就能播放，图内没有脚本。要暂停、逐步看或放大，打开离线播放器 `player.html`。开启系统的减少动态效果后，播放器等待手动开始。打印或发送到禁用动画的平台时，附上 `diagram.svg` 和 `steps.txt`。`manifest.json` 记录文件摘要和每步时间。

## 自己编排一段

下面这份完整编排只演示 SQL 工程里的一条边。保存为 `check.motion.yaml`，在前面的命令里替换文件名即可。也可以用 JSON 表达相同的字段和数组，时间使用整数。

```yaml
version: 1
scenes:
  - id: review
    title: 检查草稿
    summary: 执行前停一秒。
    duration_ms: 2600
    tracks:
      - id: draft
        effect: trace
        color: '#B84704'
        start_ms: 200
        steps:
          - from: draft.port-front
            to: check.port-back
            duration_ms: 1000
            hold_ms: 1000
            caption: 先读一遍草稿。
```

同一轨道内的步骤依次播放。两条路径并行时，让两个轨道同时开始。方向按工程中的连线定义。唯一匹配时可以只写节点 ID，多条边并行时请写明两端的端口。改显示名不会影响绑定。

| 字段 | 设置方式 |
| --- | --- |
| `projection`、`repeat` | 默认等距图 `iso`，播放一次。可选平面图 `top`。重复次数设为 1–100，持续循环用 `-1`。 |
| `start_ms`、`hold_ms` | 默认均为零。停顿从到达时算起。场景总时长要容纳全部停顿。 |
| 连线的 `duration_ms` 和 `speed` | 二选一。固定时长可让两种视图保持相同节奏。固定速度按每秒绘图单位计，切换视图可能改变到达时间。 |
| `effect`、`size`、`color` | 可选 `trace`、`dashes`、`dot`、`ring`、`diamond`、`cube`。尺寸默认 16 个绘图单位。颜色用带引号的六位十六进制值。等距方块在短边或平面图里会变成菱形。 |
| `pulse` | 节点反馈用 `effect: pulse`，步骤中写 `node`、`duration_ms`、`caption`。`face` 可选 `top`、`left`、`right`。缺少侧面时优先使用顶面。 |

还可以[请 Agent 只延长 Check 的停顿](/agent/MCP#adjust-a-pause-without-editing-the-diagram)。编辑器可加载[编排 Schema](https://github.com/NexusFox88/iso-topology/blob/main/docs/agent/schema/motion.schema.json)。命令行校验还会核对实际连线和播放总时长。

## 编排多条轨道

在一段的第一步加上 `chapter: Check`。Studio 和 HTML 播放器会播放到下一章前一毫秒。上一段的停顿改变后，章节会跟着这一步移动。同一时刻只能开始一个章节。用 CLI 校验或导出多场景编排时，请指定场景。要尝试另一个结局，可以先在 Studio 中复制场景。

| 想表达的动作 | 写法 | 检查条件 |
| --- | --- | --- |
| 等两路输入 | 在轨道上设置 `wait_for: [sensors, meters]` 和 `timeout_ms: 3300` | 等两个输入的停顿结束再出发，从轨道开始时刻计算最长等待。循环等待、前置任务失败或超时都会阻止校验通过。 |
| 批量发送 | `batch: 3`、`spacing_ms: 200`、`tail_ms: 160` | 使用圆点、立方体、圆环或菱形。每批 2–12 个，尾迹最长 500 毫秒。 |
| 投递重试 | 未成功的步骤写 `result: retry` 和 `hold_ms`，最后写 `result: ok` 或 `failed` | 保持方向和两个端口不变，逐次增加等待时间。失败分支单独声明。 |
| 标记状态 | 在 `effect: state` 轨道的步骤上写 `state: waiting` | 可选 `waiting`、`ready`、`degraded`、`failed`、`recovered`、`draining`、`unknown`。同一面上避免状态时间重叠。 |
| 展示容量 | 在 `progress`、`level` 或 `stack` 的步骤上写 `from_pct` 和 `to_pct` | 范围为 0 到 100 的整数百分比。平面图把侧面读数改成顶面进度。读数缺失用单独的 `unknown` 状态。只想提醒读者注意某个面时用 `sweep`。 |
| 分步搭建 | `effect: build`，另起一条轨道用 `effect: focus` | 每步指定 `node`。放好后为标签预留 250 毫秒。两端设备就位且连线出现后再发送请求。 |
| 分层展开 | 在 `effect: lift` 轨道加上 `{node: compute, lift: 112, duration_ms: 850, caption: 抬起计算层。}` | 相对于原位的高度为 0–800 个世界坐标单位。回到 0 即可复位。实际运动最多 6 秒，按每秒 30 帧采样。 |

用 [CLI 视频参数](/reference/cli#isotopo-motion)把所选场景导出成视频。交给同事审核时，一并保留两份工程和规则文件。
