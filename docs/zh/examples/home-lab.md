---
title: "家庭实验室里的摄像头、MQTT 和 VLAN 怎么画"
sidebarTitle: "家庭实验室 · 摄像头和 MQTT"
description: "用两块等距底板区分 IoT 和家庭实验室，画清录像机拉流、传感器发布和手机访问方向，再给车库加一台摄像头。"
---

视频从摄像头传出来，箭头就一定从摄像头出发吗？这张图画的是谁发起操作。**Recorder** 主动拉流，所以箭头从录像机指向摄像头。MQTT 部分则按应用层的发布和投递方向画。

![手机通过录像机查看摄像头，传感器经 MQTT 把读数送到家庭中枢](/assets/field-notes/home-lab.png)

[可编辑工程](/assets/field-notes/home-lab.isotopo.json) · [放大 SVG](/assets/field-notes/home-lab.svg) · [YAML 源码](/assets/field-notes/home-lab.yaml)

## 先确定两块底板代表什么

黄色底板是 VLAN 30，放摄像头和传感器。紫色底板是 VLAN 10，放录像机和 MQTT 消息代理。手机和家庭中枢的网络归属在这张图里省略。

- **看视频**时从 Phone 追到 Recorder，再到 Camera。录像机拉流，手机只访问录像机。
- **看传感器读数**时从 Sensor 追到 MQTT，再到 Home hub。消息代理把读数投递给订阅者。仅凭这条投递箭头，无法推断谁建立了 TCP 连接。

[draw.io 的家庭实验室教程](https://www.drawio.com/docs/diagram-types/home-lab-diagrams/)用容器分区。这里用两块等距底板表示 VLAN。如果还要记录交换机端口和网线，建议单独画一张物理连接图。

## 给车库加一台摄像头

下载上方工程，让 Agent 在工程所在目录执行下面的任务。

```text
用 iso-topology 编辑 home-lab.isotopo.json 的副本。
在 IoT 组里加一台 Garage Cam，画一条 Recorder → Garage Cam 的连接。
保留原有的五条连接，手机仍然只通过录像机查看视频。
展示等距图和俯视图，保存 SVG 和可编辑工程。
```

从 Recorder 出发，现在应该能找到两台摄像头。想从另一个角度核对原图，可以运行下面的命令，再打开 `plan/topology.svg`。

```sh
isotopo render --projection top --report home-lab.isotopo.json plan
```

[换成自己的设备图标](/zh/examples/custom-logos) · [分开画 DNS 查询和应用流量](/zh/examples/hybrid-tunnel)

[English](/examples/home-lab) · [安装 iso-topology](/zh/getting-started/01-install) · [Gallery](/gallery)

[哪座机柜会失去最后一条路径？](/zh/solutions/data-center-network)
