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

## 复现这张图

## 沿链路逐项核对

| 切换步骤 | 放行前核对 |
|---|---|
| 隔离原写入端 | 旧主库是否已经不能再接受写入？ |
| 检查恢复点 | 复制位置、时间差和预计损失是否可接受？ |
| 提升备用节点 | 新写入端、依赖与凭证是否就绪？ |
| 切换流量 | 合成读写、延迟和错误率是否正常？ |

[安装 CLI](/zh/getting-started/01-install)，在下载的模板所在目录执行。将命令中的文件名与下载文件保持一致。

```bash
isotopo validate regional-recovery.yaml
isotopo serve regional-recovery.yaml
```

[在 Studio 里操作](/zh/guides/studio) · [交付两种视图](/zh/guides/deliver) ·

## 切换后再读一遍

[![切换后的写入与恢复路径](/assets/cases/regional-recovery-failover.png)](/assets/cases/regional-recovery-failover.svg)

[下载切换后图源](/assets/cases/regional-recovery-failover.json)。圈出唯一能写入的数据库。从每个客户端开始走一遍，确认没有请求回到旧主库。实际切换还要核对复制位置、旧主库隔离记录和应用写入测试。

[English](/examples/regional-disaster-recovery)
