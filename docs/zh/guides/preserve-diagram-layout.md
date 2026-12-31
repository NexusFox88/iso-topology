---
title: "让 Agent 接续人工调整过的工程"
sidebarTitle: "保留布局"
description: "在 Studio 里移动一个节点，换一个会话修改图源，再验证位置、名称和连接。"
---

**Agent 改图后，还能找回原来的版本吗？** 先把 Studio 保存的工程提交到 Git。工程保存当前图和位置，Git 保存各次版本。[对比三个版本](https://nexusfox88.github.io/claude-code-architecture-diagrams/)，再用[读副本示例](https://github.com/NexusFox88/claude-code-architecture-diagrams)检查哪条线改了。

把[已有订单工程](/assets/read-routing/primary.isotopo.json)放入空目录。在 Studio 里把 Reports 移到右侧，改名为 Insights。等自动保存后重新打开，确认两个改动都在。

## 给下一次会话的要求

```text wrap
读取磁盘上最新的 primary.isotopo.json，复制为 proposed.isotopo.json。
保持原有 ID、名称和布局，只把 Insights 的查询改到 Replica。
对照修改前后两个文件，报告移动过的节点和变化的连接。
```

```bash
isotopo review primary.isotopo.json proposed.isotopo.json
```

对照之前的手动改名，确认 Insights 仍在右侧。若节点回到初始位置，检查传给 Agent 的是否为最新工程，程序化编辑时还要带上先前的 `layout_state`。

[在 24 个节点中加缓存](/zh/guides/add-cache-without-reflow) · [换个 Agent 继续](/zh/agent/skill-handoff)

## 找到包含人工修改的文件

| 文件 | 保留内容 | 下一步 |
|---|---|---|
| `architecture.yaml` | 节点、关系与注释 | 保留稳定 ID |
| `layout-state.json` | 位置与锁定状态 | 下一次设计时传入 |
| `project.isotopo.json` | 图源和布局状态 | 交接时优先使用 |
| `topology.svg` | 对外展示的图纸 | 与对应工程一起留存 |

将[三节点示例](/assets/readme-starter.yaml)保存为 `architecture.yaml`，生成基线。在 Studio 里把 API 改名为 Public API，移动它并保存。

```bash
isotopo design architecture.yaml out/first
isotopo serve out/first/project.isotopo.json
```

接着让 Agent 从最新工程增加缓存，重新检查原有路径。以下指令保留了复现用的英文节点名。

```text
Read the latest saved out/first/project.isotopo.json, not the original
architecture.yaml or a source snippet from conversation history.
Keep Public API, all existing IDs, comments and connections.
Add a cache component and an API-to-Cache connection to the project's source.
Keep its layout_state unchanged as the input to the next design call.
Save the edited project as out/next-input.isotopo.json; keep the original.
Run isotopo design out/next-input.isotopo.json out/next.
Inspect the report and SVG. Reopen out/next/project.isotopo.json.
Verify that the manually positioned API retains its parent-local position
and lock, and that Cache and its connection are visible.
Return the new project, source and SVG paths, with remaining issues.
```

若维护的是独立 YAML 和布局文件，先确认两者属于同一版，再显式复用布局。

```bash
isotopo design --state layout-state.json architecture.yaml out/next
```

| 复核动作 | 应看到的结果 |
|---|---|
| 重读图源 | Public API、原有 ID 和连线都在，并增加了 Cache |
| 比较 API 的状态 | 相对父级的 x、y、z 与锁定状态不变 |
| 检查 SVG | 缓存已连接，箭头和标签清楚 |
| 重开工程 | 最新图源和位置同时恢复 |
| 试一次无效输入 | 修正或撤销后再发布，不能误用上一次的预览 |

## 从 Git 找回旧版

先定位包含该工程的提交，再将旧文件导出到独立目录。命令中的路径需要替换成仓库里的实际位置。

```bash
git log --oneline -- diagrams/service.isotopo.json
```

```bash
rescue=$(mktemp -d) &&
git show HEAD:diagrams/service.isotopo.json > "$rescue/before.isotopo.json" &&
isotopo review "$rescue/before.isotopo.json" diagrams/service.isotopo.json
```

在新目录验证旧版本，保留当前未提交的改动。截图和任意 SVG 无法恢复完整的布局历史。

## 可下载的对照文件

[练习压缩包](https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/labs/field-notes-v1.zip) · [基线图纸](/assets/readme-starter.svg)

[English](/guides/preserve-diagram-layout)
