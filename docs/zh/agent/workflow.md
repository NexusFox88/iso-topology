---
title: "让 Agent 接着改 Studio 里调好的图"
sidebarTitle: "Agent 工作流"
description: "用 MCP 或 CLI 创建架构图，在 Studio 移动数据库，再用新会话修改网关名称，检查位置和连线是否保留。"
---

同事刚在 Studio 里挪好了数据库，你想让 Agent 把网关改个名字。把**最后一次保存的工程文件**交给它，图源和手调的位置都在里面。

[下载微调后的工程](/assets/agent-workflow/studio.isotopo.json) · [直接续改](#resume) · [给 Agent 的纯文本步骤](https://nexusfox88.github.io/iso-topology/files/fe319b92511f3e70c1fababe64ef4576a492c9773d0d43eeb3dc491904941cac/quick.txt)

> 打开 studio.isotopo.json，把 API Gateway 改成 Public API。数据库留在我放的位置。另存工程和 SVG，告诉我还有哪些变化。

<video data-caption-en="https://nexusfox88.github.io/iso-topology/files/9f0a0847bee3d638b638fb432d4773904d8da63648e2caa345a023bc22cb1dba/en.vtt" data-caption-zh="https://nexusfox88.github.io/iso-topology/files/10aef7ea96c3f9ad2052ff08ccc389133290db4e0fbacf0c125211bc50315f9f/zh.vtt" controls crossOrigin="anonymous" playsInline preload="metadata" width="100%" poster="/assets/first-diagram.svg">
  <source src="/assets/agent-workflow/workflow.mp4" type="video/mp4" />
  <track kind="captions" src="https://nexusfox88.github.io/iso-topology/files/9f0a0847bee3d638b638fb432d4773904d8da63648e2caa345a023bc22cb1dba/en.vtt" srcLang="en" label="English" />
  <track kind="captions" src="https://nexusfox88.github.io/iso-topology/files/10aef7ea96c3f9ad2052ff08ccc389133290db4e0fbacf0c125211bc50315f9f/zh.vtt" srcLang="zh" label="简体中文" />
</video>

[观看 21 秒演示](/assets/agent-workflow/workflow.mp4) · [初始工程](/assets/agent-workflow/start.isotopo.json) · [完成后的工程](/assets/agent-workflow/final.isotopo.json)

## 创建第一张图

图放在 576 像素宽的正文里。用户通过 HTTPS 访问网关，网关查询数据库。画自己的系统时，先[从代码确认调用关系](/zh/guides/architecture-diagrams-from-code)，再连线。

第一次用 MCP 可以先[连接 Agent](/zh/getting-started/00-onboarding)，或查阅[工具参数](/zh/reference/mcp-tools)。如果工程里的图源和单独的 YAML 有出入，先跟上次确认的版本比对，再决定从哪份续改。导出的副本可能早于 Studio 存档。

**MCP** — 调用 `iso_capabilities`（`section=quickstart`）确认可用字段。读取 [YAML 原文](/assets/first-diagram.yaml)，将全文作为 `dsl` 交给 `iso_validate`。通过后用 `iso_design`，传入同一份图源、`format=yaml`、`purpose=overview`、`width=576` 和一个新的绝对路径 `output_dir`。

**CLI** — [安装 CLI](/zh/getting-started/01-install) 后在空目录运行以下命令。后面的续改步骤需要 Python 3。

```bash
curl -fsSL https://iso-topology.beauty/assets/first-diagram.yaml -o input.yaml
isotopo validate input.yaml
isotopo design --purpose overview --width 576 input.yaml v1
```

![用户通过 HTTPS 访问网关，网关向数据库发起查询](/assets/first-diagram.svg)

按交付宽度打开 `v1/topology.svg`，检查两个箭头能否看清、HTTPS 和 query 是否易读。再看 `v1/report.json` 的 `display.targets`。字号达标也要检查标签有没有挡住线。

## 在 Studio 里移动数据库

```bash
cp v1/project.isotopo.json studio.isotopo.json
isotopo serve studio.isotopo.json
```

把 **Database** 向右上方拖动，切换到平面图检查查询连线。等保存完成，按 Ctrl+C 停止服务。重新读取磁盘上的文件，确认 `layout_state.positions.db.locked` 为 true。如果手头只剩 YAML，先[找回布局](/zh/guides/preserve-diagram-layout)。

<a id="resume"></a>
## 在新会话里给网关改名

跳过前两步可以直接下载 [studio.isotopo.json](/assets/agent-workflow/studio.isotopo.json)。保留节点 ID `api`，只改 `source` 里的显示名称。调用 `iso_design` 时，把新图源作为 `dsl`，把**同一份工程**的 `layout_state` 对象作为 `previous`，输出到新目录。

```bash
python3 - <<'PY'
import json
from pathlib import Path
saved = json.loads(Path("studio.isotopo.json").read_text())
source = saved["source"]
assert source.count("label: API Gateway") == 1
Path("updated.yaml").write_text(source.replace("label: API Gateway", "label: Public API"))
Path("state.json").write_text(json.dumps(saved["layout_state"]))
PY
isotopo validate updated.yaml
isotopo design --state state.json --purpose overview --width 576 updated.yaml v2
isotopo review studio.isotopo.json v2/project.isotopo.json --json
```

## 交付前核对变化

调用 `iso_review` 时，`before` 传 Studio 保存的完整工程对象，`after` 传 v2 的完整工程对象。如果用 v1 作基线，同事移动数据库的操作也会算进这次改名。

[这次的审查结果](/assets/agent-workflow/review.json)只列出 `api.label`。两条连接都保留，走线也都没变。如果出现节点移动，先比对保存位置和锁定状态，再决定是否接受。

```bash
isotopo render --projection top --report v2/project.isotopo.json plan
isotopo render --projection iso --report v2/project.isotopo.json perspective
```

![平面图中检查连线端点](/assets/agent-workflow/plan.svg)

![等距图中网关已更名，数据库保留手调位置](/assets/agent-workflow/final.svg)

校验失败就按报错路径修正字段，再次校验。遇到布线拥挤，先找出涉及的端点，在副本里调整一次间距，再核对两种视图。如果仍有问题，保留上次通过的工程，指出具体连线。无法查看 SVG 时，明确告知还有待目检。

如果要尝试自动修复，在副本上调用 `iso_repair`，检查返回的 YAML 后再验证。不要为消除告警删掉用户要求的节点或连接。

交付 `v2/project.isotopo.json`、SVG 和简短的变更说明。[CLI 参考](/zh/reference/cli) · [哪些数据留在本地](/zh/guides/local-rendering-and-data)
