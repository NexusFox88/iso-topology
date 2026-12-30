---
title: "区域故障恢复 · 切换写入前，如何确认旧主库已经停止接收写入？"
sidebarTitle: "区域故障恢复"
description: "正常运行时，写入集中到主区域，备用侧接收异步复制。切换时必须处理旧写入端和复制滞后。图中的第二条路径只能说明备用侧存在，不能证明所有新数据都已经同步。"
---

正常运行时，写入集中到主区域，备用侧接收异步复制。切换时必须处理旧写入端和复制滞后。图中的第二条路径只能说明备用侧存在，不能证明所有新数据都已经同步。

[![区域故障恢复](/assets/cases/regional-recovery-normal.png)](/assets/cases/regional-recovery-normal.svg)

[下载可编辑模板](/assets/gallery/regional-recovery.yaml) · [复制给 Agent 的修改要求](/zh/guides/start-from-gallery#regional-recovery) · [打开原图](/assets/cases/regional-recovery-normal.svg)

## 在副本里试一次

保留正常情况下的异步复制图，再画切换方案。标明旧主库停止写入和备用区域开始接收流量的顺序。

把正常版本与切换方案分开保存。核对切换后只有一个写入目标，列出还需要从运行指标确认的恢复点。

[在 Studio 里操作](/zh/guides/studio) · [交付两种视图](/zh/guides/deliver) · [English](/examples/regional-disaster-recovery)
