---
title: "把架构图交给同事评审"
sidebarTitle: "分享与评审"
description: "沿着一条请求找到回传路径，切换平面图与等距图，再把离线读图页和可继续编辑的工程一起交给同事。"
---

Agent 让终端跑测试，结果回到哪里？看图的右上角。同一对节点之间有两条线，一条发起测试，另一条把结果交还给 Agent。

![Coding Agent 通过 run tests 发起测试，终端通过 results 返回结果。](/assets/reading/coding-agent.svg)

[可编辑工程](/assets/reading/coding-agent.isotopo.json) · [平面图](/assets/reading/coding-agent-plan.svg) · [等距大图](/assets/reading/coding-agent.svg)

## 分别追踪请求和回传

[安装 iso-topology](/zh/getting-started/01-install) 后，在空目录执行下面两条命令。下载的工程已包含源文和布局。

```sh
curl -fsSL https://iso-topology.beauty/assets/reading/coding-agent.isotopo.json -o agent.isotopo.json
isotopo design --deliver agent.isotopo.json handoff
```

终端会打印通过检查的工程路径。在同一目录用浏览器打开 **read.html**，无需启动服务。

1. 在 **Follow a connection** 中选择 **run tests**，沿箭头走到 Terminal。
2. 点击 **Plan** 切换到平面图，刚才选中的连线会保留。再选 **results**，沿反方向回到 Coding Agent。
3. 点 **Overview** 回到全图。在手机上也可以从图下方的列表选择一条连接，放大查看沿途节点。

点击 **1×**，可在 1 倍、1.5 倍和 2 倍之间切换。聚焦图面后，按 **←** 和 **→** 沿线移动，按 **Esc** 回到全图。刷新时，阅读页会从网址恢复视图、连线、阅读位置和缩放倍数。

把这一版的整个目录发给同事。读图页会加载旁边的两份 SVG。要继续改图，直接在 [Studio](/zh/guides/preserve-diagram-layout) 中打开 `project.isotopo.json`。

## 分享前查出一条漏线

图片上传后有审核记录，为什么 CDN 还是读不到图片？打开[这份草稿](/assets/reading/uploads-zh-draft.yaml)，从「内容审核」沿线走，只能走到审核日志。草稿漏掉了写入对象存储这一步，按原样渲染也会漏掉它。

![修复后，内容审核分别写入审核日志和对象存储，CDN 从对象存储读取图片。](/assets/reading/uploads-zh.svg)

[下载修复后的可编辑工程](/assets/reading/uploads-zh.isotopo.json) · [平面图](/assets/reading/uploads-zh-plan.svg) · [原始需求和核对清单](/assets/reading/uploads-zh-requirements.yaml)

在空目录里任选一种语言，下载对应的两份输入。先单独固定需求清单，再用它检查画好的图。

**中文标注**

```sh
curl -fsSL https://iso-topology.beauty/assets/reading/uploads-zh-requirements.yaml -o requirements.yaml
curl -fsSL https://iso-topology.beauty/assets/reading/uploads-zh-draft.yaml -o draft.yaml
```

**英文标注**

```sh
curl -fsSL https://iso-topology.beauty/assets/reading/uploads-requirements.yaml -o requirements.yaml
curl -fsSL https://iso-topology.beauty/assets/reading/uploads-draft.yaml -o draft.yaml
```

选一组下载完成后，在同一目录执行下面两条命令。

```sh
isotopo design --seal-requirements requirements.yaml contract.json
isotopo design --deliver --requirements contract.json draft.yaml handoff
```

最后一条命令应当停下来，报 `missing_edge`，指出缺少 `review → store`。查看 `requirements.yaml`，原文明确写了「内容审核 → 对象存储」，可以授权补上这条连接。

```sh
isotopo design --deliver --requirements contract.json --repair-missing draft.yaml handoff
```

终端应显示 **5/5 direct links** 和 **1 restored**。在终端打印的版本目录打开 `read.html`，选中「内容审核 → 对象存储」，切到平面图，确认审核日志仍有独立的连线。原来的 `draft.yaml` 保持不变。

同事要改图时，把 `project.isotopo.json` 复制到版本目录外，在副本旁运行 `isotopo serve project.isotopo.json`。在 Studio 点开 **5/5** 查看必需连接。只想发静态图时，把 `details.md` 和所有 `detail-*.svg` 一起发给同事。

5/5 表示清单里的五条直连都能在图上找到。假如需求只写「与存储同步」，先确认谁写入数据，再决定箭头方向。后续可以[用已保存的工程核对增量修改](/zh/reference/options)。

## 手机里怎样区分同一对节点的两条线？

打开 `read.html`，首屏会显示第一条连接的起点、方向和终点。点它进入详情，也可以从列表直接选另一条线。两条连接即使起终点相同，也各有编号。编号只对应源文件里的顺序，不代表执行顺序。

如果交付时使用了[冻结的需求清单](/zh/reference/options)，同一目录里还有 `details.md`。在禁用脚本的环境打开它，或把其中一张图嵌入 Markdown。保留相对路径。

```md
![Connection details](detail-001.svg)
```

`coverage.json` 记录每张图对应的节点 ID 和从 0 开始的连线索引。局部图便于读标签，核对实际走线时打开 `topology.svg` 或 `plan.svg`。请复制整个目录，在副本外修改工程。原目录缺少局部图或文件被改动时，下一次交付会停止，直到你恢复文件或选择新目录。

## 两条线交叉时，数据去了哪里？

沿着「商品服务 → 指标库」的绿色连线走，它会跨过「订单服务 → 日志库」的棕色连线。交点处，棕线留出了一小段空隙。这里没有分支，两条线各自通向原来的目的地。

![商品服务发往指标库的连线，从订单服务写入日志库的连线上方跨过。](/assets/reading/telemetry-zh.png)

[可编辑工程](/assets/reading/telemetry-zh.isotopo.json) · [等距大图](/assets/reading/telemetry-zh.svg) · [平面图](/assets/reading/telemetry-zh-plan.svg) · [平面 PNG](/assets/reading/telemetry-zh-plan.png)

把这份工程保存为 `telemetry.isotopo.json`，在同一目录运行下面的命令。

```sh
isotopo design --deliver telemetry.isotopo.json signals
```

打开新版本中的 `read.html`，在「沿连线阅读」里选择「商品服务 → 指标库」，再切到「平面」。线路的走法可能改变，起点和终点保持一致。`report.json` 用 `route-bridge` 标记已经桥接的交点。遇到 `route-crossing` 时，再逐条检查线路。

试着在工程副本里只删除「商品服务 → 指标库」。图里应该还剩 8 条连接，其中包括「订单服务 → 日志库」。

## 在 Studio 里改一次

```sh
isotopo serve agent.isotopo.json
```

把 Terminal 改名为 **Test runner** 并保存。确认两条箭头仍然各走各的方向。打开文件名菜单，选择 **检查并导出版本**。Studio 会在工程旁边生成一个以 `.exports` 结尾的目录。

用自己的 YAML 新建一张图时，先运行 `isotopo design architecture.yaml preview`。给 README 配图可以加 `--width 960`，宽屏演示可以加 `--width 1600`。按读者实际看到的宽度检查文字。已有坐标或手工布线时，参见[场景设计](/zh/guides/scene-design)。

## 订单发出后，谁来更新库存？

从负载均衡找到订单服务，再沿 **订单服务 → Kafka → 库存 Worker** 走一遍。支付服务到 Stripe 的调用走另一条线。

![订单服务向 Kafka 发布订单事件，库存 Worker 消费事件，支付服务调用集群外的 Stripe。](/assets/reading/orders-zh.png)

[可编辑工程](/assets/reading/orders-zh.isotopo.json) · [平面图](/assets/reading/orders-zh-plan.svg) · [等距大图](/assets/reading/orders-zh.svg) · [平面 PNG](/assets/reading/orders-zh-plan.png)

把工程另存为 `orders.isotopo.json`，执行下面的命令，就能把想请同事核对的问题一并放进图里。标题和问题都可以换成中文。

```sh
isotopo design --deliver --review-title "Order processing" --review-summary "Which service updates stock?" orders.isotopo.json handoff
```

新增的 `review.svg` 带有评审问题和监控虚线的图例。正文里已经有标题时，可以直接引用 `topology.svg`。

## 核对一次增量修改

在这个知识库里，文档摄取任务向向量库写入数据，检索服务从中读取。第二版在大模型和用户端之间加了一道内容审核。可以对比两版中向量库的位置，以及问答服务到分析看板的日志路径。

![大模型的输出先经过内容审核，回答再返回用户端。](/assets/reading/answer-review-zh.png)

| 版本 | 可编辑工程 | 视图 |
| --- | --- | --- |
| 修改前 | [知识库问答](/assets/reading/knowledge-base-zh.isotopo.json) | [平面图](/assets/reading/knowledge-base-zh-plan.svg) · [等距图](/assets/reading/knowledge-base-zh.svg) · [平面 PNG](/assets/reading/knowledge-base-zh-plan.png) · [等距 PNG](/assets/reading/knowledge-base-zh.png) |
| 修改后 | [增加内容审核](/assets/reading/answer-review-zh.isotopo.json) | [平面图](/assets/reading/answer-review-zh-plan.svg) · [等距图](/assets/reading/answer-review-zh.svg) · [平面 PNG](/assets/reading/answer-review-zh-plan.png) · [等距 PNG](/assets/reading/answer-review-zh.png) |

把两份工程分别存成 `before.isotopo.json` 和 `after.isotopo.json`，把下面这段话交给编程 Agent。

```text
运行 isotopo review before.isotopo.json after.isotopo.json。
找出新增的节点和两条连接。检查旧节点是否移动，
问答服务到分析看板的日志路径是否变化。先报告差异，暂时不要改图。
```

自动化脚本可以读取 `handoff/current.json`。其中的 `revision` 指向最近一次成功导出的目录。检查失败时，原来的指向保持不变。默认检查会核对提交的源文和成图。如果还要查出源文本身漏写的连接，请通过 `--expect-graph` 提供一份[单独核对过的关系清单](/zh/guides/scene-design)。

### 英文标注的工程

[图片上传](/assets/reading/uploads.isotopo.json) · [订单系统](/assets/reading/orders.isotopo.json) · [知识库问答](/assets/reading/knowledge-base.isotopo.json) · [增加内容审核](/assets/reading/answer-review.isotopo.json) · [服务监控](/assets/reading/telemetry.isotopo.json)
