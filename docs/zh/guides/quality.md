---
title: "如何判断一张架构图可以交付"
sidebarTitle: "质量检查"
description: "先排除引用错误，再检查路径、文字与实际导出文件。"
---

源文件能解析，只能回答第一个问题。最终还要确认读者看得清标签，并能沿箭头走完目标路径。

## 1. 校验图源

```bash
isotopo validate input.yaml
```

按路径查找问题。退出码 0 表示干净，2 表示只有警告，3 表示存在错误。先修复错误，再决定哪些警告会影响阅读。

## 2. 检查布局

```bash
isotopo evaluate input.yaml
```

查看交叉、重叠、穿过无关节点的连线和构图指标。打开对应区域，确认哪些是真正影响理解的问题。

## 3. 在副本上修复

先把 YAML 纳入版本控制或复制一份。下列操作会写回文件。

```bash
isotopo repair input.yaml --compose --write
```

检查差异和仍未解决的事项。手工指定的途经点会限制自动路径修复。需要先看预期改动时去掉 `--write`。

## 4. 看最终文件

```bash
isotopo render --report input.yaml ./out
isotopo snapshot input.yaml ./out
```

PNG 快照需要 resvg 或 ImageMagick。按最终阅读宽度检查 `topology.png` 中的文字、箭头和对比度，配合[诊断报告](/zh/reference/diagnostics)定位原因。

## 5. 放大局部

```bash
isotopo preview input.yaml ./api.svg api
```

将 `api` 换成实际 ID。局部预览会重新排版，适合核对单个组件。交付前还要回到完整图检查它与邻居的关系。
