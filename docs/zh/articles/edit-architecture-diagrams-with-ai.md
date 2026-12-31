---
title: "给架构图增加队列，保留已有布局"
sidebarTitle: "增加队列，继续修改"
description: "从保存的项目出发，在 API 与 Worker 之间加入队列，检查源码差异，并在 Studio 中继续修改和保存。附前后图与可编辑文件。"
---

<div className="iso-post-meta"><a href="/zh/blog">全部文章</a><a href="/articles/edit-architecture-diagrams-with-ai" hrefLang="en">English</a></div>

图已经在 Git 里了？[试着只换一根网线](https://nexusfox88.github.io/claude-code-architecture-diagrams/#office)。切换平面图与等距图，再用[换线工单](https://github.com/NexusFox88/claude-code-architecture-diagrams/blob/main/docs/office/ticket.json)核对前后两份工程。

[直接在浏览器里加队列](https://nexusfox88.github.io/iso-topology/?example=queue)。点 **Insert queue**，对照修改前后的连线，再撤销、重做。下载项目，重新打开，检查五个原有节点的位置和 **API → Queue → Worker** 的方向。

想检查自己的改动？把[原工程](/assets/articles/queue-edit/before.isotopo.json)另存一份，改完用[离线检查器](/zh/evaluation)核对节点位置和端口。

## 先看看手里的文件

| 你拿到的文件 | 怎么改，怎么检查 |
| --- | --- |
| `.isotopo.json` | 复制项目，用 [Studio](/zh/guides/studio) 打开副本。保留布局和锁定位置，保存后重开，对照端点。 |
| iso-topology YAML | 先渲染原稿，再改副本。保留节点 ID 和坐标，重新渲染，对照两版。 |
| D2 | 在 [源码面板](/zh/guides/cli-quickstart) 修改副本里的关系，保存后重开检查自动布局。完整画布编辑需用 YAML 重建。 |
| Mermaid | 在原编辑器把直连改成 `API --> Queue --> Worker`，另存并重新渲染。 |
| draw.io | 用 diagrams.net 打开副本，在连线中间插入队列，重开核对箭头。iso-topology 的简化 draw.io 导出是单向的，保留原文件。 |
| PNG 或普通 SVG | 先找源文件。只有图时，按图重建受影响的路径，逐一确认端点，再保存成新项目。 |

如果只想改一条线的终点，可以试试[把报表查询切到只读副本](/zh/guides/open-source-architecture-diagram-tools#只改报表查询这条线)。

## 哪些改动能从图上看出来？

下面是保存好的两版项目回放。我们还故意挪动了 Worker 的坐标、接错了目的地。第一处错误甚至能生成逐字节相同的 SVG。

![增加队列前后：原有组件位置、颜色和图片比例一致](/assets/articles/queue-edit/comparison.svg)

[完整对比图](/assets/articles/queue-edit/comparison.png) · [修改前项目](/assets/articles/queue-edit/before.isotopo.json) · [修改后项目](/assets/articles/queue-edit/after.isotopo.json) · [源码差异](https://nexusfox88.github.io/iso-topology/files/1cda2e810feb95717c77e3f4aa6cc78cbfacf7345d7c94246eaa6db20f449fa0/change.diff)

  <div className="iso-workbench not-prose" id="diagram-workflow" lang="zh">
    <div className="iso-workbench-heading"><h2>在 API 和 Worker 之间插入任务队列。</h2><p>原有的五个节点都留在原位。</p></div>
  <section className="iso-workflow-section iso-edit-demo" data-workflow-panel="edit" id="iso-edit-panel" aria-labelledby="iso-edit-title">
    <div className="iso-feature-heading">
      <h3 id="iso-edit-title">Agent 修改回放，基于保存的项目文件</h3>
    </div>
    <div className="iso-revision-pair">
      <div className="iso-revision-diff"><div className="iso-file-heading"><span>architecture.yaml</span><a href="https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/articles/queue-edit/change.diff">完整 diff ↗</a></div><pre><code><span className="iso-diff-remove">− API → Worker</span><span className="iso-diff-add">+ API → Queue</span><span className="iso-diff-add">+ Queue → Worker</span></code></pre><p>点击任意一行，查看对应的改动。</p></div>
      <div className="iso-revision-preview"><div className="iso-revision-toolbar"><div><button type="button" data-revision="before">看原图</button><button type="button" data-revision="after">看结果</button><span className="iso-editing-now">修改中…</span></div><a data-revision-project="true" href="https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/articles/queue-edit/after.isotopo.json">下载此版本 ↓</a></div><img src="/assets/articles/queue-edit/after.svg" alt="修改后：API → Queue → Worker。" width="1266" height="775" loading="lazy" /></div>
    </div>
    <div className="iso-verification" aria-label="实际修改检查结果"><div><strong>5 / 5</strong><span>原有节点位置保留</span></div><div><strong>0</strong><span>检测到的连线交叉</span></div><div><strong>SVG</strong><span>重新打开后，导出结果一致</span></div></div>
    <div className="iso-review-warning"><strong className="iso-warning-label">1 条路由警告需要人工复核</strong><div id="routing-note"><p><code>iso-route-clearance-unresolved</code> — 报告提示“non-convex opaque body coverage”。请在实际图中复核非凸形状附近的连线覆盖范围。</p><a href="https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/articles/queue-edit/report.json">查看渲染报告 ↗</a><a href="https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/articles/queue-edit/verification.json">查看修改检查记录 ↗</a></div></div>
  </section>
  <section className="iso-workflow-section iso-source-demo" data-workflow-panel="source" id="iso-source-panel" aria-labelledby="iso-source-title">
    <div className="iso-feature-heading">
      <h3 id="iso-source-title">查看节点的 YAML。</h3>
      <a href="/zh/guides/architecture-diagrams-from-code">源文件用法 ↗</a>
    </div>
    <div className="iso-source-pair">
      <div className="iso-source-editor">
        <div className="iso-file-heading"><span>architecture.yaml</span><span>YAML</span></div>
        <div className="iso-source-picker"><label>节点 <select><option value="api">API</option><option value="queue" selected>Queue</option><option value="worker">Worker</option></select></label></div>
        <pre className="iso-source-excerpt"><code>- id: queue<br />  label: Queue<br />  shape: rectangle<br />  icon: iso://glyph/queue/DCEBF2<br />  geom:<br />    w: 120<br />    d: 100<br />    h: 25</code></pre>
        <p className="iso-source-note">在图里选择 API、Queue 或 Worker。</p>
        <div className="iso-feature-links"><a href="https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/articles/queue-edit/after.yaml">完整源文件 ↓</a><a href="https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/articles/queue-edit/after.isotopo.json">可编辑项目 ↓</a></div>
      </div>
      <div className="iso-source-canvas" aria-label="与源文件对应的架构图预览"><img src="/assets/articles/queue-edit/after.svg" alt="API 通过 Queue 向 Worker 分发任务，并连接 Redis 和 Postgres。" width="1266" height="775" loading="lazy" /></div>
    </div>
  </section>
  <section className="iso-workflow-section iso-studio-demo" data-workflow-panel="studio" id="iso-studio-panel" aria-labelledby="iso-studio-title">
    <div className="iso-feature-heading">
      <h3 id="iso-studio-title">在 Studio 里移动队列，改个名字。</h3>
      <a href="/zh/guides/studio">Studio 用法 ↗</a>
    </div>
    <div className="iso-studio-recording" role="figure">
<video data-caption-en="https://nexusfox88.github.io/iso-topology/files/31bab94a00f7706d4784dbef396a5da429494b43ef54f5945c1b4d04b1c2d417/studio-en.vtt" data-caption-zh="https://nexusfox88.github.io/iso-topology/files/c3969f63ee0eccc2e96bd063f48e354e56bccdbcbf0ea5d16140eaa9a6d8e2e1/studio-zh.vtt" controls playsInline crossOrigin="anonymous" preload="none" poster="/assets/home-workflow/studio-poster.png" aria-label="Studio 操作：移动 Queue 节点并改名为 Job queue">
<source src="/assets/home-workflow/studio-edit.mp4" type="video/mp4" />
<track kind="captions" src="https://nexusfox88.github.io/iso-topology/files/31bab94a00f7706d4784dbef396a5da429494b43ef54f5945c1b4d04b1c2d417/studio-en.vtt" srcLang="en" label="English" />
<track kind="captions" src="https://nexusfox88.github.io/iso-topology/files/c3969f63ee0eccc2e96bd063f48e354e56bccdbcbf0ea5d16140eaa9a6d8e2e1/studio-zh.vtt" srcLang="zh" label="中文" />
</video>
<div className="iso-studio-caption"><span>Studio 实录</span><a href="https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/home-workflow/studio-project.isotopo.json">下载调整后的项目 ↓</a></div>
</div>
  </section>
  </div>

## 只把 Worker 挪一格，检查能发现吗？

[下载队列练习包 v3](https://nexusfox88.github.io/iso-topology/files/00c2d679f4a2d0e389437476425294032499a5529074c58b2811fab4e6f171e2/queue-v3.zip)。解压后在这个目录打开终端。需要 Python 3.10 或更高版本和[本地 CLI](/zh/getting-started/01-install)。不用克隆仓库。

```sh
python3 check.py
```

这两份 iso-topology 项目里，五个原有节点的位置相同。API 到 Worker 的直连换成两条经过 Queue 的连接，总数从五条变为六条。脚本先读项目里保存的坐标，再渲染并重开两张图，逐字节比较各自的 SVG。

现在只改副本中 Worker 的横坐标。图源里的定位信息可能让重新渲染的图片看起来完全一样。

```sh
python3 - <<'PYTHON'
import json
from pathlib import Path
project = json.loads(Path("after.isotopo.json").read_text())
project["layout_state"]["positions"]["worker"]["x"] += 1
Path("moved.isotopo.json").write_text(json.dumps(project))
PYTHON
python3 check.py before.isotopo.json moved.isotopo.json
```

这次脚本应在渲染前报出 `worker moved`，退出码为 1。把最后一个文件名换成自己修改的项目就能检查你的版本。检查通过后仍要放大看箭头，参考图还有一处连线净空警告。

## 节点没动，箭头绕路了吗？

刚才检查了保存的坐标。再看一眼 Client 到 API 的箭头。加队列时，这条线原本不用动。

在解压目录运行下面两条命令。请使用 [v0.26.0 或更高版本](/zh/getting-started/01-install)。想直接比较三种错误，可以下载[评测包](/zh/evaluation)。

```sh
isotopo review before.isotopo.json after.isotopo.json
isotopo review before.isotopo.json moved.isotopo.json --json
```

第一条应显示四条旧线保持原路径。新增的两条线没有旧路径可比，单独列在 Connections 下。第二条的 `nodes.moved` 会列出 Worker 保存的坐标变化。

试着只给 Client 到 API 加四个折点。下面的脚本会另存一份项目。

```sh
python3 - <<'PYTHON'
import json
from pathlib import Path
p = json.loads(Path("after.isotopo.json").read_text())
target = "to: api.port-left"
assert p["source"].count(target) == 1
p["source"] = p["source"].replace(target, target + '''
      waypoints:
      - {wx: -210, wy: -19}
      - {wx: -210, wy: -115}
      - {wx: -175, wy: -115}
      - {wx: -175, wy: -19}''')
Path("detour.isotopo.json").write_text(json.dumps(p))
PYTHON
isotopo review before.isotopo.json detour.isotopo.json
```

```text
Routes: 3 unchanged, 1 changed, 0 unverified
  ~ client.port-right → api.port-left: length 127 → 319, bends 0 → 4
```

节点和端口都没动，这条线却长到了原来的 2.5 倍。长度按裁剪前的平面路径计算，单位是图内坐标。`routes.changed` 还会区分平面路径变化和最终绘制路径变化。画布整体平移会被忽略。

比较时保持投影、用途和显示宽度一致。设置不一致、并行连线无法唯一配对或缺少路径数据时，对应的连线会出现在 `routes.unverified`。绕路也可能是为了避障，所以比较成功的退出码仍为 0。参数错误、文件无法读取或项目不受支持时返回 2。详见 [CLI 参考](/zh/reference/cli)。

## 六条箭头都在，任务还能到 Worker 吗？

在同一个练习目录里，把 Queue 的出口改接到 Postgres。保留所有节点和坐标。下面还会重新渲染上一步挪过坐标的副本。

```sh
python3 - <<'PYTHON'
import json
from pathlib import Path

p = json.loads(Path("after.isotopo.json").read_text())
assert p["source"].count("to: worker.port-left") == 1
p["source"] = p["source"].replace("to: worker.port-left", "to: db.port-left")
Path("wrong.isotopo.json").write_text(json.dumps(p))
PYTHON
isotopo design after.isotopo.json approved
isotopo design moved.isotopo.json moved
cmp approved/topology.svg moved/topology.svg
python3 check.py before.isotopo.json wrong.isotopo.json
```

| 提交的版本 | 导出的 SVG | 检查结果 |
| --- | --- | --- |
| 加入队列 | 6 条箭头，Queue → Worker | 通过，重开后结果一致 |
| Worker 保存坐标加 1 | 与上一行逐字节相同，`cmp` 退出码为 0 | 失败，`worker moved` |
| Queue 接错目标 | 仍有 6 条箭头，Queue → Postgres | 失败，`wrong edges` |

先看项目里保存的坐标，再看成图上每条箭头的起点和终点。只比较图片会漏掉第二行，只数箭头会漏掉第三行。

如果评审还要求连接端口和样式完全一致，可以[在 GitHub Actions 中比较批准版本和提交版本](/zh/articles/verify-architecture-diagram-changes)。

## 让 Agent 完成第一次修改

在本地项目文件夹打开能够使用终端、读写文件的 coding agent，发送：

```text
如果尚未安装 iso-topology，请按官方指南安装：
https://iso-topology.beauty/zh/getting-started/01-install

下载这个可编辑项目，保存为当前目录的 before.isotopo.json：
https://iso-topology.beauty/assets/articles/queue-edit/before.isotopo.json

在 API 和 Worker 之间的空白区域加入 Queue。
把 API → Worker 改为 API → Queue → Worker。
保留其他组件、连线、位置、颜色及现有节点 ID。

将修改保存为新项目，导出 SVG，再重新打开项目验证结果。
给我前后图片、可编辑文件路径，以及仍需检查的问题。
```

完成后，你会得到新版 SVG 和 `.isotopo.json` 项目。后续修改从这份项目继续；原文件保留作对照。

## 这次架构变化是什么？

原来由 API 直接向 Worker 分派任务，现在改为经过 Queue。Worker 原有的数据库连接保留。

| 内容 | 修改前 | 修改后 |
|---|---|---|
| 组件 | Client、API、Redis、Postgres、Worker | 原五个组件，加 Queue |
| 任务路径 | API → Worker | API → Queue → Worker |
| 连线数 | 5 | 6 |
| 原组件 ID 和位置 | 已在图源中指定 | 保留 |
| 配色、形状与字体 | 深色画布、薄荷色 API 和蓝色存储 | 保留 |
| 图源与布局状态 | 一同保存 | 在新工程中一同保留 |

起始布局为队列留有空白。自己的图如果已经很拥挤，可以先调整这一段的空间，再连接新组件。箭头表达任务流向；实际系统的消费、确认和重试方式仍由应用设计决定。

## 检查差异，再打开图片

[修改前 YAML](/assets/articles/queue-edit/before.yaml)、[修改后 YAML](/assets/articles/queue-edit/after.yaml)和完整差异都可以下载。关键关系变化只有：

```diff
- API → Worker
+ API → Queue
+ Queue → Worker
```

完整差异还包括 Queue 的图标、位置和连线路径。检查原来的直接连接是否已删除、两条新连接是否存在，以及无关节点是否保持原样。随后打开 SVG，沿箭头看一遍实际数据流，在文档展示尺寸下检查文字。

![加入 Queue 后的应用架构图](/assets/articles/queue-edit/after.svg)

## 在 Studio 中继续改名

[安装 CLI](/zh/getting-started/01-install)，把修改后项目下载为 `after.isotopo.json`，在所在文件夹的终端运行：

```bash
isotopo design after.isotopo.json out/queue-edit
isotopo serve out/queue-edit/project.isotopo.json
```

打开终端打印的本地地址，选择 Worker，将显示名称改成 Jobs，保留节点 ID `worker`。等待保存确认。通过 **Export → Project file** 可以下载完整项目供交接。

如果继续使用服务器保存的文件，先用 Ctrl+C 停止服务，再运行：

```bash
isotopo design out/queue-edit/project.isotopo.json out/renamed
isotopo serve out/renamed/project.isotopo.json
```

检查 Jobs 名称、队列连接和其他组件的位置。下一次交给 Agent 时，使用最新保存的项目；让本地服务器与外部 Agent 依次编辑，避免同时写入同一文件。

## 如何重现这组示例

仓库中的 `tools/queue-edit/build.py` 使用真实 CLI 生成前后项目。它检查原有节点源片段和坐标、五到六的连线数量变化、项目重开后的 SVG 一致性，以及 Worker 改名为 Jobs 后的再次保存和重开。文档图片检查覆盖 320、576、1600px。

这些是固定示例的渲染和保存检查；你运行的 Agent 会自己完成修改，因此仍需要检查它返回的文件和图片。

要试 AWS 组件，可以继续[绘制 AWS 应用并加入 SQS](/zh/guides/agent-isometric-cloud-architecture)。要比较不同工具的交接方式，可以阅读[按工作流选择架构图工具](/zh/guides/open-source-architecture-diagram-tools)。

在[机房维护案例](/zh/solutions/data-center-network)里，两次改动也有相同的连线数。让 Agent 拆一条上联，再用同一份工程导出平面图和等距图，核对哪台机柜还有备用路径。

## 在交接之前固定对照版本

[检查初始 SVG](/assets/articles/queue-edit/before.svg)，打开工程的工作副本。确认保存的是当前版本，避免把上一次的预览当成新的交付文件。

```bash
isotopo serve before.isotopo.json
```

如果希望在两个客户端复现同一轮变更，可以直接给它们相同的操作要求。分别使用独立副本，比较最终的连接和保存位置。

```text
Read before.isotopo.json from disk.

Add a Queue between API and Worker for asynchronous job dispatch.
Remove only the direct API-to-Worker connector.
Add API-to-Queue and Queue-to-Worker connectors.

Keep the IDs client, api, cache, db and worker unchanged.
Preserve their authored positions, styles, labels and unrelated fields.
Place the queue in the open space before the worker.
Use orthogonal routing along the isometric axes and the existing edge color.
Do not add retries, a dead-letter queue or other architecture I did not request.

Carry the current layout_state into the next design call.
Save to a new project file; preserve the original.
Inspect the graph diff, render report and SVG.
Reopen the exported project and check that it reproduces the revised SVG.
Report any residual warnings instead of claiming the result is warning-free.
```

<div role="navigation" className="iso-next-post" aria-label="继续阅读"><a href="/zh/articles/switch-migration-wiring-diagram"><small>接着读</small>收银机接对了交换机，为什么还不能验收？ →</a></div>
