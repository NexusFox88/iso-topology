---
title: "让 Agent 接续人工调整过的工程"
sidebarTitle: "保留布局"
description: "在 Studio 里移动一个节点，换一个会话修改图源，再验证位置、名称和连接。"
---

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

[English](/guides/preserve-diagram-layout)
