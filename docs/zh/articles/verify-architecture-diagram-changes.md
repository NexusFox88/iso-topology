---
title: "用 GitHub Actions 拦下一次写错库的架构图修改"
sidebarTitle: "在 CI 中检查架构图"
description: "用一份可运行的读写分流练习，检查订单写入、报表查询、连接端口和节点位置，复现一次失败的架构图评审。"
---

<div className="iso-post-meta"><a href="/zh/blog">全部文章</a><a href="/articles/verify-architecture-diagram-changes" hrefLang="en">English</a></div>

评审一张读写分流图时，同事说只把报表查询切到了副本。图里还是四个节点、三条连线。放大看才发现，订单写入也跟着去了副本。

先看批准的走法。Orders 写入 Primary，Primary 复制到 Replica。只有能接受复制延迟的报表查询才走绿色这条线。

![订单写主库，报表读副本，两个库之间保留复制链路](/assets/read-routing/replica.svg)

[下载排错练习](https://nexusfox88.github.io/iso-topology/files/7dafd1f23e5abe40886fa43c7da582a6fc2a897be3ae276feb21caf2b0795e0a/read-routing-v2.zip)，解压后打开 wrong.svg。顺着 Orders 的出口看，哪一段连错了？

## 先查导出的图

在解压目录分别运行下面两条命令，需要 Python 3.10 或更高版本。

```sh
python3 check.py wrong.svg
python3 check.py correct.svg
```

第一条应该失败，第二条通过。修复时要同时改对起点和终点的端口。

```diff
- orders.port-back  → replica.port-back
+ orders.port-right → primary.port-left
```

这个检查只能证明图里画了什么。线上服务究竟连到哪个数据库，还要看应用配置和运行记录。

## 让 CLI 核对这次改动

在 [iso-topology 仓库](https://github.com/NexusFox88/iso-topology)根目录运行下面的命令。第一份工程让报表读主库，第二份让报表读副本。规则只允许修改报表的那条线。

```sh
go build -o ./isotopo ./cmd/isotopo
python3 tools/diagram_review/verify_replay.py --write-examples tmp/review-examples
p=tmp/review-examples/replica
./isotopo verify "$p/before.isotopo.json" "$p/approved.isotopo.json" --expect "$p/policy.json"
```

第一次应看到 `pass`。把第二个文件换成同目录下的 `"$p/wrong.isotopo.json"`，结果应列出多改的 Orders 端口。`review` 只列差异，`verify` 会按规则判定。返回码 0 表示符合预期，1 表示违反规则，2 表示证据不足或输入有误。加 `--json` 可以同时查看违规项、无法核验的路线和原始报告。历史告警仍需查看。

[规则文件](https://github.com/NexusFox88/iso-topology/blob/main/tools/diagram_review/rules/replica.json)按方向、端口和次数核对连线。没有列出的节点和连接要保持原样。位置与路线默认都要保留。若只想把检查步骤改名，可以单独使用 `{"version":1,"nodes":{"labels":{"check":"Compile"}}}`，再对照修改前后的 SQL 工程。

[工作流示例](https://github.com/NexusFox88/iso-topology/blob/main/tools/diagram_review/verify_pr.yml)从目标分支的固定提交读取基线、规则和工具，只从 PR 读取候选工程。摘要会列出改动的端点，附件有两张同尺度的图。示例演示门店换线。用于报表时，把候选路径改为 `docs/assets/read-routing/replica.isotopo.json`，把传给脚本的场景参数改为 `replica`。

## 已有完整目标图时，直接比较两份工程

在 [iso-topology 仓库](https://github.com/NexusFox88/iso-topology)根目录打开终端，进入 Python 虚拟环境后运行以下命令。

```sh
python3 -m pip install PyYAML==6.0.2
dir=$(mktemp -d)
unzip -q docs/assets/labs/read-routing-v2.zip -d "$dir"
python3 tools/diagram_review/diff.py \
  "$dir/correct.isotopo.json" \
  "$dir/wrong.isotopo.json" \
  --expect "$dir/correct.isotopo.json"
```

先把批准的结果当作基准，单独看错接的那条线。运行[仓库里的回归测试](https://github.com/NexusFox88/iso-topology/blob/main/tools/diagram_review/check_examples.py)时，正确项目重开后返回 0。订单改写副本时，检查器报告新增 `orders.port-back → replica.port-back`，返回 1。脚本比较的是你批准的连接，数据库角色由评审者确定。

先看 `connected` 和 `disconnected`，确认增加和删除了哪些连接。再看 `unexpected`，它列出提交结果和批准版本的差异。把命令里的 `wrong.isotopo.json` 改为 `correct.isotopo.json` 再跑一遍，`unexpected` 应该为空。

省略 `--expect` 时只输出报告。指定目标后，符合预期返回 0，有额外改动返回 1，文件无法读取或格式错误返回 2。报告会比较保存的位置、端口、节点属性、样式和连线顺序，嵌入图标等长内容显示摘要。注释和空格变化仍需看 Git diff。

## 在拉取请求中检查

将 [diff.py](https://github.com/NexusFox88/iso-topology/blob/main/tools/diagram_review/diff.py) 放进自己的仓库。提前在目标分支保存起始项目和经过评审的预期结果。下面的工作流从目标分支取脚本与预期结果，从拉取请求里取出待检查的图。

```yaml
name: Check the reporting route
on: pull_request
permissions:
  contents: read
jobs:
  check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          ref: ${{ github.event.pull_request.base.sha }}
          persist-credentials: false
      - uses: actions/checkout@v4
        with:
          path: proposed
          persist-credentials: false
      - uses: actions/setup-python@v5
        with:
          python-version: '3.12'
      - run: python -m pip install PyYAML==6.0.2
      - run: |
          python tools/diagram_review/diff.py \
            review/primary.isotopo.json \
            proposed/diagrams/reporting.isotopo.json \
            --expect review/approved.isotopo.json
```

这种严格检查适合改动范围明确的任务。设计师主动调整标签也会触发失败。重新设计整张图时，可以去掉 `--expect`，先看差异，再按最终展示尺寸检查箭头和文字。

[试着改一条查询路径](/zh/guides/open-source-architecture-diagram-tools) · [给已有系统增加队列](/zh/articles/edit-architecture-diagrams-with-ai) · [运行 12 个参考案例](https://github.com/NexusFox88/iso-topology/tree/main/tools/diagram_review)

[顾客已付款，订单为什么还在等待？](/zh/solutions/payment-processing)

[找出连线数量没变的绕行](/zh/articles/pipeline-diagram-diff)

<div role="navigation" className="iso-next-post" aria-label="继续阅读"><a href="/zh/articles/edit-architecture-diagrams-with-ai"><small>接着读</small>给架构图增加队列，保留已有布局 →</a></div>
