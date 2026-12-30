---
title: "在 Go 应用中绘制和编辑架构图"
sidebarTitle: "Go API"
description: "从内存中的 YAML 生成 SVG，读取诊断并对图源应用可撤销的编辑。"
---

## 选择接口

| 接口 | 适用任务 | 入口 |
|---|---|---|
| DSL | 定义组件、连接和布局 | [YAML](/zh/reference/dsl-yaml)、[D2](/zh/reference/dsl-d2)、[主题](/zh/reference/dsl-theme) |
| Go | 在程序中解析、渲染和修改图源 | [全部函数签名](/zh/reference/functions) |
| HTTP | 连接本机编辑器 | [Studio 路由](/zh/reference/http) |
| CLI | 在终端和 CI 中批量处理 | [命令行](/zh/reference/cli) |
| MCP | 让编程 Agent 调用本地工具 | [接入与调用](/zh/agent/MCP) |

## Go 库

在已有 Go 模块中安装依赖。主分支文档可能领先于已发布模块，请在 [pkg.go.dev](https://pkg.go.dev/github.com/NexusFox88/iso-topology) 选择应用实际使用的版本。

```bash
go get github.com/NexusFox88/iso-topology@latest
```

### 从文本生成 SVG

将程序保存为 `main.go`。输入包含一个 API、一个数据库和一条有向连接。`RenderSource` 一次完成解析、校验与渲染。写入文件前应检查错误，并将诊断与 SVG 分开输出。

```go
package main

import (
    "fmt"
    "os"
    isotopo "github.com/NexusFox88/iso-topology"
)

func main() {
    yaml := []byte(`
canvas: {background: "#FAFBFC", grid: iso}
nodes:
  scene:
    shape: composite
    parts:
      - id: api
        shape: rectangle
        geom: {w: 120, d: 80, h: 30}
        label: API
      - id: db
        shape: cylinder
        offset: {wx: 200, wy: 0}
        geom: {w: 100, d: 100, h: 36}
        label: DB
    connectors:
      - {from: api, to: db, arrow: triangle}
`)
    // One-shot: validate + render any DSL text (yaml | json | d2) to one SVG.
    svg, issues, err := isotopo.RenderSource("yaml", yaml)
    for _, i := range issues {
        fmt.Fprintln(os.Stderr, i.Severity, i.Path, i.Message)
    }
    if err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
    fmt.Print(svg)
}
```

### 分步执行

需要选择布局引擎、检查中间结果或单独导出部件时，按阶段处理。下文为调用片段，完整程序见[运行示例](/zh/reference/examples)。

```go
// 1. Parse input
isotopo.Parse(data []byte) (*Document, error)        // YAML or JSON auto-sniffed
isotopo.ParseYAML(data []byte) (*Document, error)
isotopo.ParseJSON(data []byte) (*Document, error)
isotopo.LoadInput(ctx, format string, data []byte, engine LayoutEngine) (*Document, error) // yaml|json|d2

// 2. For .d2 input: compile then translate
isotopo.CompileD2(ctx, src string, engine LayoutEngine) (*d2target.Diagram, error)
isotopo.Translate(diag *d2target.Diagram, opts *RenderOpts) *Document

// 3. Validate (optional)
isotopo.Validate(doc *Document) []Issue
isotopo.UnknownKeyIssues(data []byte) []Issue        // misspelled/unknown DSL keys

// 4. Render
isotopo.Render(n *Node, theme *Theme) string                          // single node, no canvas
isotopo.RenderWithCanvas(n, theme, canvas, anns) string                // scene with backdrop + callouts
                                                                       //   (canvas.Projection == "top" → flat plan view)
isotopo.RenderDocument(doc *Document) map[string]string                // every node → SVG
isotopo.RenderScene(doc *Document) SceneResult                        // SVG + routes + final screen labels
isotopo.RenderSceneWithInteraction(doc *Document) SceneResult         // same submitted scene + world interaction model
isotopo.RenderSceneWithReport(doc *Document) (SceneResult, RenderReport)
isotopo.RenderParts(doc *Document) map[string]string                   // atomic per-part SVGs
isotopo.NodeHTML(id, svg, yamlFragment string) string                  // self-contained viewer page for ONE node (svg + source)
isotopo.NodesIndexHTML(ids []string) string                            // gallery index page linking every per-node view
isotopo.RenderPlan(n, theme, canvas, anns) string                      // flat top-down plan view directly
```

### 编辑并比较布局

`ApplyOp` 同时返回修改后的图源、SVG 和问题列表。只做文本操作时使用 `ApplyOpText`。提交变更前保存旧源文件，详见[编辑操作](/zh/reference/editing)。

```go
isotopo.RenderSource(format string, src []byte) (svg string, issues []Issue, err error)
isotopo.ApplyOp(format string, src []byte, op EditOp) (newSrc []byte, svg string, issues []Issue, err error)
isotopo.ApplyOpText(format string, src []byte, op EditOp) (newSrc []byte, err error)
```

用 `EvaluatePlan` 检查平面布线，用 `EvaluateIso` 检查等距图的实际路径。两个分数不可直接比较。

```go
isotopo.EvaluatePlan(n, theme, canvas) *PlanReport          // plan-router routes
isotopo.EvaluateIso(n, theme, canvas) *PlanReport           // the engine's REAL routes
isotopo.EvaluatePlanText(format string, src []byte) (*PlanReport, error)
isotopo.EvaluateIsoText(format string, src []byte) (*PlanReport, error)
isotopo.RenderPlanAnnotated(n, theme, canvas) (svg string, report *PlanReport)  // plan view + red problem marks
```

### 类型与辅助函数

```go
// Document model
doc.Scene() *Node                       // resolves the topology-level composite
isotopo.PartIDs(doc) []string           // every renderable part id
isotopo.PartFragments(doc) map[string]*Document  // each part as a standalone doc
isotopo.MarshalFragmentYAML(d) ([]byte, error)

// Resolve what the renderer actually uses (cascade + layout) for a part —
// the basis of Studio's "effective value" hints.
isotopo.ResolvePartStyle(doc *Document, id string) *Style
isotopo.ResolvePartGeom(doc *Document, id string) (w, d, h float64, ok bool)
isotopo.ResolvePartOffset(doc *Document, id string) (wx, wy, wz float64, ok bool)

// Theme cascade
isotopo.ResolveStyle(theme, shape, preset string, override *Style) *Style
isotopo.MergeStyle(base, over *Style) *Style

// Iso lowering
isotopo.Flatten(n *Node, theme *Theme) (shape string, opts iso25d.ConvertOpts)

// Introspection
isotopo.CapabilityReport() Capabilities
```

| 类型|用途 |
|---|---|
| `Document` | 文档根对象，含画布、主题、节点与标注。 |
| `Node` | 图中元素，`composite` 可嵌套子部件。 |
| `CompositePart` | 复合场景中的子元素。 |
| `EditOp` | 直接编辑请求。 |
| `Stack` | 垂直复制同一部件。 |
| `Connector` | 有向连线。 |
| `Annotation` | 带引导线的屏幕标注。 |
| `Canvas` | 背景、网格、颜色、间距和投影。 |
| `Theme` | 全局样式与按形状覆盖的样式。 |
| `Style` | 配色、描边、文字和效果。 |
| `Issue` | 问题严重度、路径、消息和建议。 |
| `PlanReport` | 交叉、穿过节点、逆向边、转折、长度和流向。 |
| `LayoutEngine` | 默认 `LayoutDagre`，也可选 `LayoutELK`。 |

### 保留 YAML 注释

`yamledit` 可按行号和路径修改字段，也可定位节点和连接。结构变化后要重新定位，避免沿用旧行号。

```go
import "github.com/NexusFox88/iso-topology/yamledit"

out, ok := yamledit.SetField(src, line, []string{"style","palette","top"}, "#FFF")
```

### 直接操作几何图元

在已有坐标和绘制顺序的程序中，可以直接调用 `iso25d`。

```go
import "github.com/NexusFox88/iso-topology/iso25d"

svg := iso25d.Convert2DTo25D("cylinder", iso25d.ConvertOpts{
    Width: 100, Depth: 100, Height: 40,
    TopFill: "#FFF", LeftFill: "#888", RightFill: "#BBB",
})
```

## 交互与诊断

编辑器需要选择框和端口时使用 `RenderSceneWithInteraction`。普通渲染可用 `RenderScene` 获取实际发出的 SVG、路径和标签。在浏览器或 WASM 中把源文件、已接受的布局与界面选择分开存储。[诊断契约](/zh/reference/diagnostics)解释内容适配、标题、间距、遮挡和路径修复的判断范围。
