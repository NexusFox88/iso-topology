---
title: "把蓝牙传感器和 HTTPS 电表画进同一条 Google Cloud 数据管道"
sidebarTitle: "Google Cloud · 传感器数据流"
description: "从蓝牙网关和 HTTPS 上报两条路径追到 Pub/Sub，再看 Dataflow 如何把原始消息和查询数据分开保存。"
---

低功耗蓝牙传感器和 HTTPS 电表都在上报读数。只有传感器需要附近的网关，两路数据从哪里开始共用同一条管道？

![蓝牙传感器经网关进入 Pub/Sub，电表经 HTTPS 上报，Dataflow 分别输出到 Cloud Storage 和 BigQuery](/assets/field-notes/gcp-sensors.png)

[可编辑工程](/assets/field-notes/gcp-sensors.isotopo.json) · [放大 SVG](/assets/field-notes/gcp-sensors.svg) · [YAML 源码](/assets/field-notes/gcp-sensors.yaml)

先看进入 **Pub/Sub** 的两支箭头。网关把本地的蓝牙读数转换成消息，电表则可以直接通过 HTTPS 发布。这里假设两端都已获授权，省略了凭据和设备注册流程。

## 为什么画两条输出线？

在这个例子里，Dataflow 把原始消息存进 Cloud Storage，把整理过的记录写入 BigQuery。如果归档里能找到读数，查询表里却没有，先用消息 ID 核对处理日志和写表结果。一条分支写入成功，不能证明另一条也完成了。

## 核对哪些设备依赖网关

下载可编辑工程，用 [Studio](/zh/guides/studio) 打开。

```sh
isotopo studio gcp-sensors.isotopo.json
```

切换到**俯视图**，沿 Sensor → Gateway → Pub/Sub 走一遍，再从 Meter 直接追到 Pub/Sub。让 Agent 把 Meter 改名为 Pump 2。核对网关仍只有一条入线，Dataflow 仍有两条出线。

这张图取材于 [draw.io 传感器数据流模板](https://github.com/jgraph/drawio-diagrams/blob/844e04e13de45dec8e5c57b503b66ef859517bca/templates/gcp/internet_of_things_sensor_stream_ingest_and_processing.xml)，保留一条归档路径和一条查询路径。浅绿和浅紫底板区分设备协议，浅蓝表示云端处理阶段。蓝色箭头的线宽是节点边框的两倍，缩小后依然容易看清方向。

[继续追踪家庭网络里的 MQTT 消息](/zh/examples/home-lab)

[English](/examples/gcp-sensors) · [安装 iso-topology](/zh/getting-started/01-install) · [图库](/zh/gallery)

[归档里有电表读数，为什么报表里没有？](/zh/solutions/industrial-iot)

## 在工程副本中试一试

<a id="edit-gcp-sensors"></a>

**Google Cloud · Telemetry** · [`gcp-sensors.isotopo.json`](/assets/plates/gcp-sensors.isotopo.json)

用两种线型区分原始事件归档和分析路径。

<a id="edit-gcp-pipeline"></a>

**Google Cloud · Streaming** · [`gcp-pipeline.isotopo.json`](/assets/plates/gcp-pipeline.isotopo.json)

突出写入 BigQuery 的路径，弱化归档线。
