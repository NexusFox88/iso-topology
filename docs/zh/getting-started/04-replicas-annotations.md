---
title: "用副本和标注解释服务容量"
sidebarTitle: "副本与标注"
description: "用 YAML 堆叠三个副本，指定连接落在哪一层，并为其中一个添加说明。"
---

服务有三个副本时，可以只维护一份部件定义。`stack` 沿高度方向生成副本，`annotations` 在画面上添加带引导线的说明。这两个示例使用 YAML。

## 堆叠三个副本

保存为 `scene.yaml`。

```yaml
nodes:
  scene:
    shape: composite
    parts:
      - id: pod
        shape: rectangle
        geom: {w: 100, d: 100, h: 36}
        label: "API Pod"
        stack: {count: 3, gap: 10}
```

```bash
isotopo render scene.yaml ./out
open ./out/topology.html
```

底层保留原 ID `pod`。上两层依次为 `pod` 加上波浪号和序号 1、2。连接可以指向其中任一层。以下是包含 `edge` 节点时的连接片段。

```yaml
connectors:
  - {from: edge, to: pod}      # bottom layer (default)
  - {from: edge, to: pod~2}    # top layer
```

## 指向指定副本

把标注放在文档根级，用 `anchor` 引用目标副本。换行符可以把副本数量和资源说明分开。

```yaml
annotations:
  - anchor: pod~2
    side: top
    text: "3 replicas\nrolling update"
    fontSize: 11
```

## 用背景帮助判断方向

```yaml
canvas:
  background: "#FAFBFC"
  grid: iso
  gridColor: "#E2E6EE"
  gridStep: 36
```

## 合并为完整图源

下面的示例可以独立保存。重新渲染，检查每个箭头的终点，确认标签没有挡住最上层副本。

```yaml
canvas: {background: "#FAFBFC", grid: iso, gridColor: "#E2E6EE"}

theme:
  palette: {top: "#FFFFFF", left: "#7E94B5", right: "#A6B7D2"}
  stroke:  {color: "#1F2937", width: 1.2}
  text:    {family: Inter, size: 12, weight: "600", color: "#1F2937"}

nodes:
  scene:
    shape: composite
    parts:
      - id: pod
        shape: rectangle
        geom:   {w: 100, d: 100, h: 36}
        label:  "API Pod"
        style:
          palette: {top: "#3B82F6", left: "#1D4ED8", right: "#2563EB"}
          text:    {color: "#FFFFFF"}
        stack:   {count: 3, gap: 10}

annotations:
  - anchor: pod~2
    side: top
    text: "3 replicas\nrolling update"
    fontSize: 11
```

接下来可[导出到 README、幻灯片或 PDF](/zh/getting-started/05-publishing)。
