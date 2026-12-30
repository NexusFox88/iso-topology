---
title: "用高度区分平台层次"
sidebarTitle: "用高度区分平台层次"
description: "把平台拆成上下几层，同一层的服务横向排列。图中的高度用于区分职责，不能用来推断设备尺寸。"
---

把平台拆成上下几层，同一层的服务横向排列。图中的高度用于区分职责，不能用来推断设备尺寸。

[![用高度区分平台层次](/assets/platform-board.png)](/assets/platform-board.svg)

[下载完整图源](https://raw.githubusercontent.com/NexusFox88/iso-topology/main/samples/topology/platform-board/input.yaml)。保存为 `input.yaml` 后，在同一目录运行下面的命令。

```sh
isotopo design input.yaml draft
isotopo studio draft/project.isotopo.json
```

## 做一次改动

移动一层的整体位置，检查层间连线是否被上层挡住。转到平面视图，检查每条跨层连接的两个端点。

[检查连线与端口](/zh/guides/connections) · [保留手动布局](/zh/guides/preserve-diagram-layout)

[English](/examples/layered-platform)
