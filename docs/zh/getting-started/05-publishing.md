---
title: "在 README 里发布一张可持续更新的架构图"
sidebarTitle: "发布与导出"
description: "保留可编辑的来源，为 GitHub、文档站、幻灯片和打印选择适合的文件。"
---

[下载示例 YAML](/assets/readme-starter.yaml) · [查看原图](/assets/readme-starter.svg)

![客户端通过 API 读写数据库](/assets/readme-starter.png)

## 在 Studio 中修改

将示例保存为 `architecture.yaml`，在该目录运行以下命令。

```bash
isotopo studio architecture.yaml
```

打开终端打印的本地地址。把示例服务替换成自己的组件，按实际请求方向检查连线，确认保存成功。编辑器会写回打开的文件，想保留原图时请先复制。

## 把图源和图片放在一起

从 Studio 导出 SVG，将它和对应 YAML 放入仓库。

```text
README.md
docs/
  architecture.svg
  architecture.yaml
```

在 README 加入相对路径。把分支推到自己的仓库后，在实际阅读页面检查字体和缩放。

```markdown
![Service architecture](docs/architecture.svg)
```

下次打开图源继续修改，重新导出同名 SVG。

```bash
isotopo studio docs/architecture.yaml
```

需要保留后续布局时，用设计命令同时生成工程文件。

```bash
isotopo design docs/architecture.yaml ./out
```

保存 `project.isotopo.json`，让下一位编辑者从这份工程继续。只需要静态图片的读者可以直接看 SVG。

## 文档网站与知识库

```bash
isotopo render input.yaml ./out
```

```markdown
![Service architecture](./out/topology.svg)
```

用于 GitHub、Obsidian、MkDocs、Docusaurus 或 Mintlify 时，按实际目录调整链接。检查发布平台能否直接显示 SVG。平台过滤 SVG、字体或内嵌内容时，可以改用 PNG。`topology.html` 可供浏览器查看，不能替代本机文件编辑服务。

## 幻灯片与打印

安装 resvg 或 ImageMagick 后生成 PNG，按投影尺寸查看文字。

```bash
isotopo snapshot input.yaml ./out
```

安装 Inkscape 后可从同一份 SVG 转为 PDF。

```bash
inkscape out/topology.svg --export-type=pdf --export-filename=out/topology.pdf
```

## 单独引用某个部件

查看 `out/nodes/` 下的独立图片和来源。交给 Agent 时同时提供图源、需要调整的节点 ID 和应保留的连接。源文件改动后重新生成，不要只改导出的 SVG。

<span id="readme-ci" />

如果评审人需要沿着交叉的线路核对起点和终点，可以随图附上[支持两种视图的离线读图页](/zh/guides/share-a-diagram)。

## 持续检查 README

可参考[实际 CI 示例仓库](https://github.com/NexusFox88/iso-topology-diagrams-example)。固定渲染器版本，在提交里同时审查图源和新图。需要追查差异时，先看[输出文件](/zh/reference/output-layout)，再做[质量检查](/zh/guides/quality)。
