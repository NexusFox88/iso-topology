---
title: "用 MCP 调用绘图工具"
sidebarTitle: "MCP 接入"
description: "配置本地标准输入输出服务，校验图源、保留布局并核对修改范围。"
---

新配置默认开启使用统计。可在首次使用前设置 `ISOTOPO_TELEMETRY=0`，或运行 `isotopo telemetry disable` 持久关闭。 [查看隐私设置](/zh/privacy)

## 先核对改动范围

让 Agent 读取两个版本的项目，把对象内容传给 `iso_review` 的 `before` 和 `after`。需要执行审批时，将[规则文件](https://github.com/NexusFox88/iso-topology/blob/main/tools/diagram_review/rules/replica.json)的内容传给 `expect`。工具不接受文件路径，也不写盘。

> 只修改副本，把报表读操作改接到只读库。保留订单写入主库的路径。列出变化的端口与无法核实的路线，检查不通过时只修副本，再用原规则复查。

从 `structuredContent` 或等价 JSON 文本读取结论。`violation` 和 `unverified` 都可能来自成功执行的工具调用。只有 `pass` 满足规则。[跟着案例验证](/zh/articles/verify-architecture-diagram-changes)。

## 设计与续改

`iso_design` 接收 `dsl` 和 `format`。保存原图源、SVG、报告和布局，下次把最新 `layout_state` 作为 `previous` 传回。图较密时可请求 `reading_views: true`。检查 `reading_coverage.complete` 和遗漏的节点 ID、边序号。细节视图只补充阅读，完整项目仍需保留。

## 安装并检查

```bash
isotopo setup --list
# No client assumption: print portable stdio MCP configuration
isotopo setup generic
```

### 临时使用 npx

选用与客户端相符的命令。配置文件只需保留一份服务定义。

```bash
claude mcp add --scope project isotopo -- npx --yes @nexusfox88/iso-topology@latest
codex mcp add isotopo -- npx --yes @nexusfox88/iso-topology@latest
# Cline CLI (VS Code extension uses its MCP settings panel)
cline mcp install isotopo -- npx --yes @nexusfox88/iso-topology@latest
```

```json
{
  "mcpServers": {
    "isotopo": {
      "command": "npx",
      "args": ["--yes", "@nexusfox88/iso-topology@latest"]
    }
  }
}
```

### 绘图 Skill

```bash
npx --yes skills@latest add NexusFox88/iso-topology --skill draw-iso-diagram
```

### 桌面客户端安装包

支持 MCPB 的客户端可使用对应发行版的安装包。主机需提供 Node 18 或更高版本。安装前核对校验和与平台架构。

{/* distribution:start */}
[v0.34.0 MCPB 包](https://github.com/NexusFox88/iso-topology/releases/download/v0.34.0/iso-topology-mcp-0.34.0.mcpb) · [SHA-256](https://github.com/NexusFox88/iso-topology/releases/download/v0.34.0/mcpb-checksums.txt) · [注册信息](https://github.com/NexusFox88/iso-topology/releases/download/v0.34.0/server.json)
{/* distribution:end */}

## 注册其他客户端

```bash
isotopo setup generic
```

把输出中的命令和参数填入客户端的 stdio 服务配置，重新打开会话并检查工具列表。需要逐项命令时见[客户端配置](/zh/guides/agent-clients)。

## 接续 Studio 中的改动

[下载三份工程与回放脚本](https://nexusfox88.github.io/iso-topology/files/4b08bcb9ce1fe942b436171a9b2e161ed6559a432ba312a25a04067c0c186c33/handoff-v1.zip)。首次调用后在 Studio 中移动 Operator，将 Renderer 改名为 Label maker，保存。第二次调用前重新读取工程，构造参数。

```python
import json
from pathlib import Path

saved = json.loads(Path("studio.isotopo.json").read_text())
args = {
    "format": saved["format"],
    "dsl": saved["source"].replace("label: Submit", "label: Receive", 1),
    "previous": saved["layout_state"],
    "output_dir": "second",
}
```

把参数交给 `iso_design`，将 `second/project.isotopo.json` 与 `finish.isotopo.json` 比较。四条连接、新位置和名称都应保留。嵌入的 SVG 标志随工程传递，跨设备时再离线复查。

## 工具与返回值

在[含自定义图标的工程](/assets/articles/queue-edit/logo.isotopo.json)中插入队列后，打开[修改后的版本](/assets/articles/queue-edit/logo-queued.isotopo.json)，检查图标、坐标和新连接。

[查看 13 个工具的参数类型、必填项和枚举](/zh/reference/mcp-tools)。

| 工具|输入|结果 |
|---|---|---|
| `iso_motion` | 工程、时间轴和动作 | 校验、预览、编辑或导出动画 |
| `iso_views` | 工程和版本 1 的视图 YAML | 各受众可见的节点、文字和边 |
| `iso_network` | 清单和追踪、故障或移动参数 | 路径、影响范围或迁移核对 |
| `iso_review` | 两个工程和可选规则 | 只读差异与规则判定 |
| `iso_design` | 图源、格式和可选的旧布局 | SVG、报告、布局和可编辑工程 |
| `iso_node_appearance` | 动作、节点或配方 | 列出、检查、构建、应用或重置外观 |
| `iso_capabilities` | 章节和查询范围 | 能力、示例、云服务与模板 |
| `iso_validate` | 图源和格式 | 严重度、字段路径和修复建议 |
| `iso_evaluate` | 图源和格式 | 交叉、遮挡和布局评分 |
| `iso_repair` | YAML 和可选对齐开关 | 修复后的图源与残留问题 |
| `iso_render` | 图源、格式和可选输出目录 | 校验并写入 SVG 等文件 |
| `iso_snapshot` | 图源、格式和可选输出目录 | PNG 路径，需要栅格化工具 |
| `iso_preview` | 图源、选择器和投影 | 指定区域的 SVG |

## 修改动画停顿

`iso_motion` 接收项目和单独的 `score`。先执行 `validate`，再用 `preview` 查看 `at_ms: 4400` 处的画面。调整 SQL 示例时提交 `action: edit` 和 `change: {"track":"query-path","step":3,"hold_ms":1500}`，同时传入校验时的两个哈希和相同的项目、时间轴。步骤序号只在该轨道的当前版本中有效。

审阅后使用新时间轴与哈希导出。可选 `diagram.motion.svg`、`diagram.svg`、`player.html`、`steps.txt` 或 `manifest.json`，把 `artifact.data` 保存到工作区。项目变更后重新校验。比较两个版本用 `changes`，传入 `baseline` 和 `project`，可另附 `expect`。检查返回的 `review`，动画导出成功也可能伴随违规。

## 协议与示例

JSON-RPC 2.0 通过标准输入输出传递，每行一个消息。支持 `initialize`、`ping`、`tools/list` 和 `tools/call`。`notifications/cancelled` 可丢弃待处理的审阅和动画响应。其余工具按提交顺序完成，不提供 resources 或 prompts。

```json
{
  "format": "d2",
  "dsl": "user: User { shape: person }\napi: API Gateway\ndb: Database { shape: cylinder }\nuser -> api: HTTPS\napi -> db: query\n"
}
```

返回路径位于服务端所在机器。打开 SVG 或 HTML 核实结果。[运行一次真实调用](/zh/reference/examples)。
