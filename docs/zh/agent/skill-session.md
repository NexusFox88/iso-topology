---
title: "Codex 画完后，能接着改同一份图吗？"
sidebarTitle: "一次实际会话"
description: "在同一份问答工程中增加缓存、人工改名，再由 Codex 接着修改。"
---

2026 年 12 月 11 日的这次实验使用真实 Codex CLI 会话，先从架构描述出图，再给问答系统加缓存。原始记录保留了当时的渲染结果。

## 先看基线，再看增加的三条关系

项目里安装了包含七个文件的 Skill。Codex 读取入口和参考资料，通过终端调用渲染器。首次出图用的是机器上已有的 0.23.0。为便于复核，基线重放和后续修改都用 npm 公开发布的 0.23.6，客户端没有检出渲染器仓库。

把[基线图](/assets/agent-session-2026-12-11/current-topology.svg)放大。从文档存储沿摄取、分块、嵌入走到向量索引，再从网页客户端经过网关到检索、回答模型和工具。最后沿各组件汇入遥测的路径，找到评估结果怎样回到摄取环节。

第二次请求保留了 12 个组件 ID 和 21 条关系。新增的一个缓存带来三条关系，分别是网关查缓存、命中后返回网关，以及回答模型写入缓存。原有节点也发生了移动。

## 检查一次不完美的重排

第一次增加缓存后，两个标签挤到了一起。把阅读宽度设为 1600 像素后显式重排，无需改图源、删边或指定节点坐标。对照[重排后的 SVG](/assets/agent-session-2026-12-11/corrected-topology.svg)和[报告](/assets/agent-session-2026-12-11/corrected-report.json)，虽然交叉数为零，仍有一处线路间距警告，`hit` 标签距离所属线路偏远。

## 从 Studio 把工程交还给 Codex

选中 `telemetry`，将显示名改为 **Trace store**，把 **Offset X** 设为 24 个图纸单位，保存。让 Codex 重新读盘，只把 `evaluation` 改为 **Quality checks**。重开后应同时看到两个新名称，`telemetry` 的 `wx: 24` 也应保留。这次实验只验证了这组客户端、版本和任务。

![Studio 中的问答系统](/assets/agent-session-2026-12-11/studio.png)

## 在三个版本之间核对

下载[手动调整前](/assets/agent-session-2026-12-11/before-studio.isotopo.json)、[Studio 保存](/assets/agent-session-2026-12-11/studio-saved.isotopo.json)和[接续修改后](/assets/agent-session-2026-12-11/handoff-project.isotopo.json)的工程。

```bash
isotopo review before-studio.isotopo.json studio-saved.isotopo.json
isotopo review studio-saved.isotopo.json handoff-project.isotopo.json
```

第一次对比找出手工修改，第二次对比检查 Agent 有没有撤销原来的操作。想复现跨客户端交接，可以继续看[Codex、Studio 和 Claude Code 的接力记录](/zh/agent/skill-handoff)。

## 在自己的工作区复现

在测试目录安装 Skill，确认安装目标后再继续。这里的命令取当前公开版本，历史会话的版本和结果请以各自记录为准。

```bash
npx --yes skills@latest add NexusFox88/iso-topology-skills --skill draw-iso-diagram
```

把路径替换成下载的工程副本。先等 Studio 保存，再让 Agent 从磁盘读取它。

```bash
npx --yes --package=@nexusfox88/iso-topology@latest isotopo studio path/to/project.isotopo.json
```

## 比较修订前后的结果

先核对请求文字和图源，再打开项目。对比修订结果时，分别检查拓扑、布局和报告。先前保留的运行记录可用于复核当时的行为，后续版本重新渲染时可能出现不同排版。

### 下载工程与核对材料

[修订工程 JSON](/assets/agent-session-2026-12-11/corrected-project.isotopo.json) · [修订报告 JSON](/assets/agent-session-2026-12-11/corrected-report.json) · [修订图纸 SVG](/assets/agent-session-2026-12-11/corrected-topology.svg)

[当前工程 JSON](/assets/agent-session-2026-12-11/current-project.isotopo.json) · [当前报告 JSON](/assets/agent-session-2026-12-11/current-report.json) · [当前图源 YAML](/assets/agent-session-2026-12-11/current-source.yaml)

[当前图纸 SVG](/assets/agent-session-2026-12-11/current-topology.svg) · [校验 JSON](/assets/agent-session-2026-12-11/verification.json) · [纠正请求 TXT](https://nexusfox88.github.io/iso-topology/files/b694506e9a05ea8ad733e1587e7d6cdcef76e0cbf81ae22d8ea4b24e44331009/correction-request.txt)

[当前请求 TXT](https://nexusfox88.github.io/iso-topology/files/bd1d62fd2476d5cf01cbe973c9e2b59d30d4148b7f236771ddc33000d6387ab4/current-request.txt) · [交接请求 TXT](https://nexusfox88.github.io/iso-topology/files/e54d4ca5804701c9127c51059e4c73c98bfdedeb1897af886cbfe298cba368a9/handoff-request.txt) · [请求 TXT](https://nexusfox88.github.io/iso-topology/files/f9a2003611989ba07ee2062ad2eead60b896edb84fc205bad7c42b553f6c0171/request.txt)

[English](/agent/skill-session)
