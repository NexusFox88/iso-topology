---
title: "命令行选项"
sidebarTitle: "CLI 参数表"
description: "按命令查找选项、参数格式和默认行为。"
---

先查阅[命令指南](/zh/reference/cli)中的位置参数和退出码。大写词代表要替换的值，没有值的选项是开关。运行 `isotopo --help` 查看用法。外观选项写在输入路径之前。

## 通用

| 选项 | 用途 |
|---|---|
| `--version` | 显示当前版本。 |

## setup

| 选项 | 用途 |
|---|---|
| `--config PATH` | 指定客户端配置文件。 |
| `--print` | 打印配置，不写文件。 |
| `--list` | 列出支持的客户端。 |

## studio

| 选项 | 用途 |
|---|---|
| `--blank` | 新建空白图。 |
| `--background` | 命令退出后保持服务运行。 |

## render · snapshot · preview · repair

| 选项 | 用途 |
|---|---|
| `--layout ENGINE` | D2 布局引擎，默认 dagre，可用 elk。 |
| `--projection VIEW` | 用 iso 或 top 覆盖画布投影。 |
| `--readable` | 补全文档视图需要的标签与内边距设置。 |
| `--theme NAME` | 应用内置主题，保留显式样式。 |
| `--repair` | 启用默认的投影修复。 |
| `--no-repair` | 跳过投影修复。 |
| `--report` | 在输出目录写入 report.json。 |
| `--compose` | 修复时额外对齐邻近部件。 |
| `--write` | 写回修复结果，省略时只预览。 |

## capabilities

| 选项 | 用途 |
|---|---|
| `--section KEY` | 选择 quickstart、full（默认），或用 icons、shapes、themes 查询资源。 |
| `--query NAMES` | 在所选目录里查询最多 48 个名称，用英文逗号分隔。 |

## design

| 选项 | 用途 |
|---|---|
| `--seal-requirements` | 画图前冻结原文和需求清单。修改已有工程时用 --state 指定原工程。 |
| `--requirements FILE` | 配合 --deliver 按冻结清单核对图源，将逐项结果写入 requirements.json。 |
| `--repair-missing` | 配合 --requirements 只在交付副本中补齐有唯一依据的连线，保留原 YAML。 |
| `--state FILE` | 沿用 layout-state.json 或 .isotopo.json 工程中的布局。 |
| `--extract-source` | 从工程提取可编辑源文件，不覆盖已有文件。 |
| `--purpose MODE` | 选择 overview、explanation 或 deployment。 |
| `--width PX` | 指定阅读宽度，单位为像素。 |
| `--readable` | 按阅读宽度排列自动布局的等距图。 |
| `--deliver` | 核验工程并在本地导出一个版本。 |
| `--review-title TEXT` | 配合 --deliver 另附带标题的 review.svg。 |
| `--review-summary TEXT` | 在 --review-title 下补充说明。 |
| `--expect-graph FILE` | 与 --deliver 一起使用，核对独立的 JSON 清单。 |
| `--reading-views` | 生成额外阅读视图。 |
| `--reflow` | 本次重新布局。 |
| `--clone IDS` | 复制指定节点，多个 ID 用逗号分隔。 |
| `--reconnect INDEXES` | 将指定序号的连接转移到副本。 |

## review

| 选项 | 用途 |
|---|---|
| `--insert FROM NEW TO` | 检查两个 draw.io 节点间插入的新节点。 |
| `--json` | 以 JSON 输出对比结果。 |

## verify

| 选项 | 用途 |
|---|---|
| `--expect FILE` | 从规则文件读取允许的变更。 |
| `--json` | 以 JSON 输出判定结果。 |

## bundle

| 选项 | 用途 |
|---|---|
| `--png` | 同时生成 PNG。 |
| `--check` | 检查导出包。 |
| `--views FILE` | 读取 YAML 中的命名视图。 |
| `--from ID` | 路径起点，配合 --to 使用。 |
| `--to ID` | 路径终点。 |
| `--edges INDEXES` | 按序号选择连接，多个值用逗号分隔。 |
| `--note TEXT` | 为所选内容附上说明。 |

## motion

| 选项 | 用途 |
|---|---|
| `--expect FILE` | 对照规则检查变更动画。 |
| `--scene ID` | 只处理指定场景。 |
| `--projection VIEW` | 选择 iso 或 top 投影。 |
| `--frames TIMES` | 指定帧时间，单位毫秒，逗号分隔。 |
| `--video FORMAT` | 导出 mp4 或 gif。 |
| `--size WxH` | 设置视频宽高，单位为像素。 |
| `--fps RATE` | 设置每秒帧数。 |
| `--cover MS` | 按毫秒选择封面帧。 |
| `--background COLOR` | 设置视频底色，命令行中用引号包住 #RRGGBB。 |
| `--captions` | 导出时包含字幕。 |
| `--loop` | 请求循环播放。 |
| `--json` | 以 JSON 返回结果。 |

## appearance build · apply

| 选项 | 用途 |
|---|---|
| `--node ID` | 指定要应用外观的节点。 |
| `--preset NAME` | 选择 appearance list 中的预设。 |
| `--assembly FILE` | 使用原生装配 JSON。 |
| `--recipe FILE` | 从自定义配方构建。 |
| `--brief TEXT` | 配合 --recipe 保存设计要求。 |
| `--asset FILE` | 复用保存的外观 JSON。 |
| `--name NAME` | 命名外观资源，最多 256 字节。 |
| `--reset` | 还原节点默认形状。 |
| `--output FILE` | 写入文件，默认输出到标准输出。 |

## cloud

| 选项 | 用途 |
|---|---|
| `--provider NAME` | 指定检索或建索引的云厂商。 |
| `--category NAME` | 按分类检索。 |
| `--official` | 检索官方服务。 |
| `--limit N` | 每次返回 1–100 项，默认 20。 |
| `--offset N` | 跳过 N 项，默认 0。 |
| `--version VERSION` | 记录资源包版本。 |
| `--source ORIGIN` | 记录资源包来源。 |
| `--license TERMS` | 记录使用条款。 |
| `--portable` | 建立索引时请求可移植资源包。 |
| `--template NAME` | 插入指定模板。 |
| `--label NAME` | 指定插入组件的标签。 |

## import jaeger

| 选项 | 用途 |
|---|---|
| `--list` | 仅列出请求编号、Span 数和错误数，单独使用。 |
| `--out DIR` | 将离线报告、SVG 和可编辑分图写入新目录。 |
| `--trace N` | 按文件顺序选择一条请求，编号从 1 开始。多条请求时必填。 |
| `--aliases FILE` | 使用私有 JSON 映射中的显示名。默认用代号替换服务名。 |
| `--mode NAME` | 默认用 jaeger 识别服务跳转。observed 仅显示跨服务的父子 Span。 |

## network render

| 选项 | 用途 |
|---|---|
| `--focus ID` | 聚焦指定清单项。 |
| `--failure KIND:ID` | 模拟故障，例如 device:sw1。 |
| `--move ID FROM TO` | 预览移动线缆端点。 |
| `--check` | 执行网络检查。 |

## drift

| 选项 | 用途 |
|---|---|
| `--kubernetes FILE` | 对照 Kubernetes 清单。 |
| `--terraform FILE` | 对照 Terraform show JSON。 |

## 核对每一跳

先把请求和清单写进 `requirements.yaml`。在画图前冻结它，防止检查时照抄了图里的遗漏。

```yaml
brief: Scanner → Inbox → Archive
nodes:
  - {id: scan, label: Scanner}
  - {id: inbox, label: Inbox}
  - {id: archive, label: Archive}
edges:
  - {from: scan, to: inbox}
  - {from: inbox, to: archive}
```

```sh
isotopo design --seal-requirements requirements.yaml contract.json
isotopo design --deliver --requirements contract.json --repair-missing scene.yaml drawing
```

`scene.yaml` 是使用相同节点的图源。`requirements.json` 逐项区分原文可独立识别的关系、清单声明和父工程要求。省略 `--repair-missing` 可只检查。已有工程编辑时，两条命令都加 `--state project.isotopo.json`，清单写本次请求和增量，删除的边放进 `remove`。工程保留摘要与必要的节点、关系和标签，本地清单含原始请求，请按需分享。
