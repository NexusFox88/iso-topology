---
title: "给连线选端口、转折和避障方式"
sidebarTitle: "连线与端口"
description: "从一条直线开始，判断何时绕开节点，如何锁定端口或拖动线段。"
---

从[三个节点的完整图源](/assets/first-diagram.yaml)开始，运行 `isotopo studio first-diagram.yaml`。沿着 API 到数据库的箭头看过去，先确认终点，再检查标签和转折。

![用户通过 HTTPS 访问网关，网关向数据库发出查询](/assets/first-diagram.svg)

## 选择走线

| routing | 适用情况 | 看哪里 |
| --- | --- | --- |
| `straight` | 同轴且中间空旷 | 是否穿过别的节点 |
| `orthogonal` | 沿等距地面轴折线连接 | 拐角和文字之间是否留有空间 |
| `orthogonal2` | 周围有多个障碍物 | 是否产生多余绕行 |
| `bezier` | 需要强调曲线关系 | 方向是否清楚 |

## 指定端口和拐角

悬停节点，从一个端口拖到另一个节点的端口。平面图和等距图均可指定端口。等距视图中也可以拖动清晰可见的线段，松手提交，按 Esc 放弃。手动设置的 `waypoints3d` 会保留，移动节点后要重新检查是否遮挡。

多条线争用同一通道时，可以在画布选择 **Route coordination → negotiated**。比较修改前后再决定是否保留。在[换线案例](/zh/solutions/office-network)中试一次端口核对，再用[诊断参考](/zh/reference/diagnostics)检查剩余问题。

[English](/guides/connections)
