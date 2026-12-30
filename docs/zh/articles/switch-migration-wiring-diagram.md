---
title: "收银机接对了交换机，为什么还不能验收？"
sidebarTitle: "交换机迁移"
description: "用一份工程生成接线图和交接图，再拿跳线表核对物理端口。样例中有一根线接错了插口。"
---

<div className="iso-post-meta"><a href="/zh/blog">全部文章</a><a href="/articles/switch-migration-wiring-diagram" hrefLang="en">English</a></div>

店长问早班能开哪台收银机，现场工程师问该拔哪根线。工单只批准把 **Till 2** 从 **SW-01** 迁到 **SW-02**。两台交换机已有上联，Till 1 和访客 AP 不动。

## 先确认设备对

[下载变更前的项目](/assets/solutions/store-current.isotopo.json)和[候选项目](/assets/solutions/store-pilot.isotopo.json)。沿橙色连线核对收银机的上游设备。

![变更前，Till 2 连接 SW-01](/assets/solutions/store-current-plan.png)

![变更后，Till 2 连接 SW-02](/assets/solutions/store-pilot-plan.png)

用 [CLI](/zh/getting-started/01-install) 比较工程，检查移除和新增的连接。另四条连接应该保持原样。

```bash
isotopo review store-current.isotopo.json store-pilot.isotopo.json
```

## 再核对两端插口

图中的 `new.port-right` 指定连线从交换机图标的右侧引出。它无法告诉你现场用了哪个插口。下面两份记录画出的设备关系完全一致。

| 记录 | 交换机 | 端口 | 另一端 |
| --- | --- | --- | --- |
| 变更前 | SW-01 | Gi0/8 | Till 2 · eth0 |
| 工单批准 | SW-02 | Gi0/8 | Till 2 · eth0 |
| 现场记录 | SW-02 | Gi0/6 | Till 2 · eth0 |

[下载包含三份跳线表的实验包](https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/labs/field-notes-v1.zip)，解压后在目录内用 Python 3.11 和 POSIX shell 运行。

```bash
python3.11 -m venv .venv
. .venv/bin/activate
python -m pip install PyYAML==6.0.5
python network/check.py
```

脚本先核对设备对和重复连接，再检查两端插口。`network/observed.csv` 故意保留了 Gi0/6。看到端口不符的提示就应暂停验收，核实现场接线和变更单。

## 从同一个版本交付两张图

```bash
isotopo render --projection top store-pilot.isotopo.json wiring
isotopo render --projection iso store-pilot.isotopo.json briefing
```

![交接图中 SW-02 同时连接 Till 2 和访客 AP](/assets/solutions/store-pilot.png)

平面图交给现场人员，等距图用于交班。两张图都出自已核对的候选工程。需要进一步判断停机影响时，可以沿用[办公网络换线案例](/zh/solutions/office-network)。

## 把同一张工单变成两个独立的检查

设备图回答“接到哪台交换机”，配线表回答“插在哪个物理口”。在图上从 Till 2 沿橙色连接反向追踪，先核对交换机 ID。再从同一台设备的接口清单核对具体插口。

| 变更前 | 候选方案 |
|---|---|
| [![原线路接到 SW-01](/assets/solutions/store-current-plan.png)](/assets/solutions/store-current-plan.svg) | [![候选线路接到 SW-02](/assets/solutions/store-pilot-plan.png)](/assets/solutions/store-pilot-plan.svg) |
| [原工程](/assets/solutions/store-current.isotopo.json) · [等距图](/assets/solutions/store-current.svg) | [新工程](/assets/solutions/store-pilot.isotopo.json) · [等距图](/assets/solutions/store-pilot.svg) |

### 第一关，要求变更范围精确到一条边

在独立练习目录把原工程保存成 `shop.isotopo.json` 并提交到 Git。让 Agent 只移动 `lane2` 的上联，保留其他设备和连接。下面是复现实验的原始指令。

```text
In shop.isotopo.json, move only Till 2 (lane2) from SW-01 (old) to SW-02 (new).
Replace old.port-front → lane2.port-back with new.port-right → lane2.port-left.
Keep the other four connections, device IDs, positions and styles intact.
Render a wiring diagram and an isometric view from the edited file.
Compare it with HEAD and show me the removed and added endpoints before committing.
```

原实验使用 0.29.1。已有兼容版本时可以跳过安装行，避免更改本机全局版本。以下命令先比较两份下载的工程，再比较 Git 中的原版和工作区副本。

```sh
npm install -g @nexusfox88/iso-topology@0.29.1
isotopo review store-current.isotopo.json store-pilot.isotopo.json
isotopo render --projection top store-pilot.isotopo.json wiring
isotopo render --projection iso store-pilot.isotopo.json briefing
```

```sh
git show HEAD:shop.isotopo.json > baseline.isotopo.json
isotopo review baseline.isotopo.json shop.isotopo.json
```

```text
Connections: 1 added, 1 removed, 4 preserved
  - old.port-front → lane2.port-back
  + new.port-right → lane2.port-left
Routes: 4 unchanged, 0 changed, 0 unverified
```

用 jq 读取 JSON 差异，把允许新增和删除的连接写成明确的检查条件。

```sh
isotopo review --json store-current.isotopo.json store-pilot.isotopo.json > review.json
jq -e '
  .connections == {
    removed: [{from: "old.port-front", to: "lane2.port-back"}],
    added: [{from: "new.port-right", to: "lane2.port-left"}],
    preserved: 4
  } and .nodes == {}
' review.json
```

### 第二关，做一次应该失败的对照

下面故意修改另一条连接，输出到独立文件。确认自动检查能拒绝错误的端点，避免只比较连线总数。

```sh
jq '.source |= sub("old[.]port-right"; "new.port-right")' store-current.isotopo.json > wrong.isotopo.json
isotopo review --json store-current.isotopo.json wrong.isotopo.json > review.json
```

即使第一关通过，拿到现场记录仍须核对两端插口。前面的配线表程序应指出下面这处差异。

```text
Expected ('new', 'Gi0/8', 'lane2', 'eth0')
Observed ('new', 'Gi0/6', 'lane2', 'eth0')
Hold sign-off. Device pairs match but the physical jack differs.
```

只有现场记录、审批和工程都一致时，才可以据此签收。[数据中心俯视图](/assets/solutions/fabric-plan.svg)也可以用来练习逐条查线。

<div role="navigation" className="iso-next-post" aria-label="继续阅读"><a href="/zh/articles/kubernetes-diagram-vscode"><small>接着读</small>这个 Service 后面接了哪些 Pod？ →</a></div>
