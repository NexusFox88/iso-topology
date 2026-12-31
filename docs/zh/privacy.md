---
title: "使用统计与隐私"
description: "关闭 CLI、MCP 服务和本地 Studio 的使用统计，查看上报字段并更换安装标识。"
---

运行 `isotopo telemetry disable`，或在本地 Studio 的「隐私」里关闭「分享使用统计」。当前系统用户的 CLI、MCP 服务和编辑器共用这项设置，每次发送前都会重新检查。离线时也能正常绘图。

## 首次使用前

从 v0.34.0 开始，新配置默认开启使用统计。首次使用支持统计的命令、MCP 工具或打开本地 Studio 时会提示，并跳过这次事件。终端提示写入标准错误流，不混入命令输出和 MCP 消息。有些 Agent 客户端会隐藏标准错误流。

若要在构建或 Agent 会话中禁用统计，请在启动前设置环境变量 `ISOTOPO_TELEMETRY=0`。使用 MCP 时，将下面的字段加到客户端的服务配置里。

```json
{ "env": { "ISOTOPO_TELEMETRY": "0" } }
```

`DO_NOT_TRACK=1`、`DNT=1` 和 `CI=true` 也能阻止上报，不会改写已保存的选择。Studio 收到浏览器的 DNT 或全球隐私控制信号（GPC）时会跳过该浏览器的事件。浏览器设置不会关闭 CLI 统计。

## 查看和更改设置

| 命令 | 本地操作 |
| --- | --- |
| `isotopo telemetry status` | 查看已保存的设置、环境限制和配置位置。 |
| `isotopo telemetry preview` | 查看示例数据，安装标识用全零代替。 |
| `isotopo telemetry disable` | 保存关闭选择，删除本地安装标识。 |
| `isotopo telemetry enable` | 开启统计，缺少标识时随机生成。 |
| `isotopo telemetry reset` | 仅在已开启时更换标识。 |

这些命令不会上报。关闭后停止后续发送和重试，无法撤回已发出的请求，也不会删除历史事件。

## 从 v0.33 升级

已有的有效标识会继续使用。若 iso-topology 配置目录还在，但没有有效标识，统计保持关闭。这包括在旧版关闭统计并删除标识的情况。配置损坏时也保持关闭。

旧版从未开启过统计时，执行关闭命令可能没有留下任何记录。这种情况和手动删除整个配置目录一样，程序无法与新安装区分。可以在首次绘图前执行 `isotopo telemetry disable`，新版会持久保存这个选择。

## 哪些数据会离开本机

每条事件包含随机安装标识、使用入口、[操作类别](https://github.com/NexusFox88/iso-topology/blob/main/cmd/internal/telemetry/events.json)、结果、版本、操作系统类别和 CPU 架构。Studio 统计打开编辑器和成功保存的次数，包括自动保存。同一标识的事件可以关联，标识数不能代表实际人数。

统计不包含图纸、提示词、命令参数、文件路径、错误原文或账号信息。Go 库、SDK 桥接接口和导出的图纸都不会上报。

Cloudflare 能看到连接 IP。转发服务将允许的字段发往美国区 PostHog，使用占位 IP，关闭地理位置解析和个人档案。每条事件有独立的随机 UUID，用于重试去重。CLI 通过短时进程发送，最长 12 秒，最多重试一次。没有常驻进程或磁盘队列。
