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

<div role="navigation" className="iso-next-post" aria-label="继续阅读"><a href="/zh/articles/kubernetes-diagram-vscode"><small>接着读</small>这个 Service 后面接了哪些 Pod？ →</a></div>
