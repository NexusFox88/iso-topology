---
title: "让 Agent 画第一版，自己调整后再交回去"
sidebarTitle: "Agent 绘图与交接"
description: "从三节点架构开始，加上缓存，保留手工位置，并把同一版图源和 SVG 一起发布。"
---

[打开快速开始](/zh/quickstart) · [下载初始图源](/assets/readme-starter.yaml) · [下载缓存版本](/assets/service-with-cache.yaml)

## 先确定交付物

图源记录组件和关系，布局状态记录摆放，SVG 给读者看。保留同一版本的三者，下一次修改才有可靠起点。

![初始服务路径](/assets/readme-starter.svg)

## 1. 创建第一版

如果机器上有 Go，且安装目录已经加入 PATH，可以直接安装 CLI。其他方式见[安装说明](/zh/getting-started/01-install)。

```bash
go install github.com/NexusFox88/iso-topology/cmd/isotopo@latest
```

将以下内容保存为 `architecture.yaml`。只描述架构，让引擎处理测量、布局与布线。

```yaml
# Architecture only. The engine supplies presentation and layout.
nodes:
  scene:
    shape: composite
    parts:
      - {id: user, shape: rectangle, label: "Client"}
      - {id: api, shape: rectangle, label: "API"}
      - {id: db, shape: cylinder, label: "Database"}
    connectors:
      - {from: user, to: api, routing: orthogonal}
      - {from: api, to: db, routing: orthogonal}
```

```bash
isotopo design architecture.yaml out/first
```

打开 `out/first/topology.svg`，检查箭头，再看 `report.json`。`project.isotopo.json` 将图源和布局状态打包在一起，适合继续编辑。

## 2. 只要求一项变更

请 Agent 从磁盘重读图源和布局状态，增加一个 ID 为 `cache` 的圆柱节点，以及 API 到缓存的连线。保留原有 ID、名称、注释和连接。以下英文指令可以直接复制。

```text
Read architecture.yaml and out/first/layout-state.json from disk.
Add a cylinder component with ID cache and label Cache.
Add an API-to-Cache connection. Keep the existing IDs, labels,
connections and comments. Do not invent any other services.
Save the revised source to architecture.yaml.
Run isotopo design --state out/first/layout-state.json architecture.yaml out/cache.
Inspect the returned report and the actual SVG, including every arrow.
Return source, SVG and project paths and any remaining issues.
```

在终端复现同一次布局时，使用上次的状态。

```bash
isotopo design --state out/first/layout-state.json architecture.yaml out/cache
```

![保留原有连接并新增缓存](/assets/service-with-cache.svg)

对照两版，逐条核实 API 原有的数据库请求是否仍在，新增的箭头有没有反向。

## 3. 人工修改后再继续

```bash
isotopo serve out/cache/project.isotopo.json
```

移动缓存，等 Studio 保存完成。让 Agent 重新读取 `out/cache/project.isotopo.json`，从这个文件继续。原始 YAML 没有刚才的手工位置。

## 4. 发布同一版结果

用最终工程生成 SVG，检查校验结果和手工移动的位置。将最终图片放入仓库中对应的路径。

```markdown
![Service architecture](docs/architecture.svg)
```

## 如果结果和预期不同

Codex 和 Claude Code 均可按此流程操作，前提是能访问工程和调用工具。第二次修改丢失时先核对读取的文件与保存时间。从仓库推导架构时，要求 Agent 标出推断，逐条检查重要的跨服务调用。

[保持手工位置](/zh/guides/preserve-diagram-layout) · [命令行参考](/zh/reference/cli) · [Studio](/zh/guides/studio)
