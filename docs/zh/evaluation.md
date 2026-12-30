---
title: "两张一模一样的架构图，哪张改错了？"
sidebarTitle: "动手评测"
description: "下载可编辑工程，动手加队列、配置 AWS 死信队列、替换企业 Logo。用本地 CLI 检查错接的箭头、绕路和隐藏的坐标变化。"
---

两份工程导出的 SVG 逐字节相同，其中一份却把 Worker 的保存坐标改了。评审同事提交的架构图时，你会怎么发现这个问题？

## 检查自己的改图

[下载离线检查包 v2](https://nexusfox88.github.io/iso-topology/files/de14e73132f05393f807c2e0c72d7006b9aa11a17a3159d8534e6f47061aac26/reviewer-v2.zip)。约十分钟。准备好 Python 3.10+ 和 `npm install -g @nexusfox88/iso-topology@0.30.0` 后即可断网。解压后，在新目录里编辑起始工程的副本，先不打开 `answers/`。

- [报表查询](/zh/guides/claude-code-architecture-diagram#从保存的云架构图继续)用 `reads/start.isotopo.json`。让 Insights 读副本，订单仍写主库。
- [插入队列](/zh/articles/edit-architecture-diagrams-with-ai)用 `queue/start.isotopo.json`。保留五个节点的位置，让 Queue 指向 Worker。

在解压目录执行对应的一行。检查器按任务核对端口和位置，颜色可以不同。加队列前后都有走线净距警告，仍要放大检查。

```sh
python3 check.py reads ../mine/reads.isotopo.json
python3 check.py queue ../mine/queue.isotopo.json
```

运行 `python3 check.py` 验证两个参考答案和三个反例。自测不调用模型。要验证跨会话编辑，请让另一个会话只看已保存的工程和题目，单独记录结果。

## 重放原版练习

[**原版练习包 · v1** · ZIP，1.9 MiB](https://nexusfox88.github.io/iso-topology/files/3c2eab75afd1c1d2c8ea22502091d904a6f37f5c3f32a5e0ceb10dae8c653465/reviewer-v1.zip) · [查看检查脚本](https://nexusfox88.github.io/iso-topology/files/e64edb240ee6d313d6ff2a92d2a19144d43c0fb8fef342c783422232dc40495c/check.py) · [English](/evaluation)

![左图中 API 直接把任务交给 Worker，右图中任务经过 Queue。五个原有节点位置不变。](/assets/articles/queue-edit/comparison.svg)

## 先跑一遍原始工程

[安装本地 CLI](/zh/getting-started/01-install) 和 Python 3.10 或更高版本。我们用的是 iso-topology v0.26.0。解压后，在有 `scorecard.csv` 的目录打开终端，运行下面两条命令。

```sh
isotopo version
python3 check.py
```

Windows 可以用 `py -3 check.py`。脚本核对文件校验值，在临时目录重新渲染工程。全程无需模型或云账号。你会看到六行 PASS 和一条连线净空警告。请按实际发布尺寸检查那条线。

自己动手时，先复制一份工程。如果想测 Agent，只给它起始文件和任务描述。即使第一版有错，也把文件留着，方便事后核对改了几次。

## 1. 插入队列，保留原有布局

> 打开 queue/before.isotopo.json 的副本。在 API 和 Worker 之间插入 Queue。五个原有节点都留在原位，Client 到 API 的线也别动。

先比较包里的两个版本，再把第二个文件换成你自己保存的工程。

```sh
isotopo review queue/before.isotopo.json queue/after.isotopo.json
```

原来的一条直连变成两条，另外四条路径保持不变。用同一目录里的三份故障样本分别替换第二个文件，看看报告能指出什么。

| 文件 | 值得检查的地方 |
| --- | --- |
| `moved-worker.isotopo.json` | Worker 保存的 x 坐标偏移了一个单位。渲染时源码里指定的位置仍然生效，所以图看起来完全一样。 |
| `wrong-target.isotopo.json` | 箭头总数还是六条。沿着 Queue 的出口看，任务被送进了 Postgres。 |
| `detour.isotopo.json` | Client 依然连着 API，途中却多拐了四个弯。 |

比较命令成功退出，只表示两份文件已完成比较。结合 [CLI 报告](/zh/reference/cli) 和[源码差异](/zh/articles/edit-architecture-diagrams-with-ai)，判断每处变化是否符合需求。

## 2. AWS 死信队列接在哪儿？

> 从 aws/iso-before.isotopo.json 出发，给图片处理任务加一个死信队列。两个 S3 存储桶、原有队列和 Lambda 都留在原位。

看清新箭头的起点。消息多次处理失败后，由源队列的重驱策略决定何时进入死信队列，所以箭头从 SQS Jobs 出发。Lambda 单次执行失败还有重试机会。

`aws/` 里有同一条处理链路的三种工程格式。你可以[对照修改前后文件](/zh/guides/open-source-architecture-diagram-tools)，也可以分别在 Axoview、FossFLOW 和 iso-topology 中打开。脚本读取六个文件，其中两份 iso-topology 工程还会用本地 CLI 重新渲染。

## 3. 只交付工程，Logo 还能显示吗？

把 `kite/brief.md` 和 `kite/brand/` 交给 Agent，或在 [Studio](/zh/guides/studio) 打开 `kite/draft.isotopo.json` 的副本。把 Dispatch 改名为 **Kite Hub**，用 `brand/kite.svg` 替换原来的图标。

![亮绿色的 Kite Hub 接收订单和仓库扫码信息，分派车辆并记录运单。](/assets/kite/kite.svg)

只把改完的工程复制到空目录。断网后重新打开，逐个查看七个 Logo。需要帮助时可以看 [Studio 换标录屏](/zh/examples/custom-logos)。

## 留下自己的评测记录

样例由项目维护者制作。自动检查只重放 CLI 操作，无法评价可读性、替你操作 Studio，或说明某个模型的成功率。复制一份[空白记录表](https://nexusfox88.github.io/iso-topology/files/7f184fc914932b5022f934b2525f32fcf597e532d77ebdad540cf8df46b0bced/scorecard.csv)，记下版本、实际结果、重试次数、人工修改和遗留问题。跳过的任务留空。
