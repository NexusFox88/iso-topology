---
title: "\u5728 Studio \u4e2d\u7f16\u8f91\u4e0e\u4fdd\u5b58"
sidebarTitle: "Studio \u4e0e\u4fdd\u5b58"
description: "\u7406\u89e3\u672c\u5730 Studio \u7684\u6e90\u7801\u540c\u6b65\u3001\u81ea\u52a8\u4fdd\u5b58\u3001\u8282\u70b9\u62d6\u62fd\u548c\u9759\u6001\u5bfc\u51fa\u3002"
---

Studio 将源码和画布放在一起。推荐使用 YAML 完成节点、属性、端口和连线编辑。

```bash
isotopo serve input.yaml
```

打开命令打印的 URL。D2 和 JSON 可用于源码编辑与预览，但不能假定全部 YAML 画布操作都支持这两种格式。

## 保留自动构图的项目模式

```bash
isotopo design architecture.yaml out
isotopo serve out/project.isotopo.json
```

也可以打开浏览器 Playground 下载的 `.isotopo.json`。项目文件同时保存原始架构描述和布局状态；源码编辑器只显示架构，拖动节点把位置和锁写入独立状态，不会把其他节点固化成手写坐标。撤销、重做和重新打开会恢复对应的源码与位置。新增和复制节点继续使用自动排布与统一的节点比例。

“重新构图”会重新安排未锁定节点；明确写在源码里的位置和已有锁仍然有效。俯视/等距切换只改变预览。“项目”下载源码与状态，“Source”只下载架构描述。无效源码或尚未渲染的新修改会暂停 SVG、PNG 和项目导出，避免误交付旧图。

项目自动保存会在渲染成功后将源码和状态一起原子写入；错误源码保留在编辑器中，不覆盖上一份可用项目。YAML 支持完整画布操作；JSON/D2 可编辑源码和预览，不保证每个 YAML 编辑操作都支持它们。

## 节点造型

在本地 Studio 中双击节点，打开「节点造型」。选择内置造型，或导入不超过 8 MiB 的静态 GLB 模型，再按「更新」。造型与其他属性修改一次提交；无效模型不会覆盖原图。

模型资源嵌入图表源码，随项目一起保存。已保存的模型可离线重开和渲染，撤销、重做会恢复对应造型。「恢复基础形状」保留可复用的资源，避免删除其他节点正在使用的模型。标签和连线仍是独立的图表元素。造型编辑支持 YAML、JSON 和 D2 的实体节点；容器继续使用原有分组外观。D2 的详情面板只提供造型操作，标签和关系仍在源码编辑器中修改。D2 资源保存在文件开头的注释中，原有架构语句保持不变；复制完整源码时应保留该注释。其他 D2 工具会忽略资源并显示基础形状。

需要定制造型时，展开「描述自定义造型」，把要求复制给已连接 iso-topology 的 Agent。Agent 通过 `iso_node_appearance` 处理建模过程；这个文本框本身不会调用 AI 服务。用户无需安装或学习另一个建模工具。

也可以通过命令行离线应用预设：

```bash
isotopo appearance list
isotopo appearance apply --node api --preset gateway --output styled.yaml architecture.yaml
isotopo design styled.yaml out
```

导入模型必须自带几何和不透明材质；外部资源、纹理、透明材质和动画会被拒绝。模型主体在 SVG 内使用栅格图像，标签和连线仍为矢量。

## 自动保存

直接 serve 普通源码文件时，可解析的非空编辑会自动保存到绑定文件。Auto render 控制自动渲染，不控制保存。源码能解析不代表没有校验问题；图可能显示最后一次成功渲染的结果。

修改前保留副本或 Git 版本。外部 Agent 修改文件后，Studio 会在本地内容已同步时读取更新。避免两个写入者同时修改；这不是实时协同合并系统。

## 拖拽与布局

直接编辑普通源码文件时，拖动自动布局中的节点可能将相关布局固化为显式坐标，以保持手工位置。撤销可恢复前一份源码；也可从 Git 恢复布局声明。后续新增节点不一定继续触发原来的自动排布。

悬停节点可查看端口，从一个端口拖到另一个端口即可创建连接。等距视图支持拖动可辨识的连线段；俯视图暂不支持线段拖动。

## 编辑和导出

双击或右键打开属性；修改标签、图标、颜色或尺寸。渲染失败时检查问题面板，不要把最后一次成功图像误当成当前源码结果。

SVG 是静态交付物，PNG 是浏览器光栅化结果，Source 下载当前格式的源码。直接打开导出的 HTML 是静态预览；需要服务器才能继续实时编辑。

[完整 Studio 指南（英文）](/guides/studio) · [常见问题](/zh/guides/troubleshooting)

[English](/guides/studio)

<link rel="alternate" hrefLang="en" href="https://iso-topology.mintlify.site/guides/studio" />
<link rel="alternate" hrefLang="zh" href="https://iso-topology.mintlify.site/zh/guides/studio" />

## 识别保存状态

页头把文件保存与渲染结果分开显示。“已保存到本地”表示绑定源码已同步；
“有未保存的修改”和“保存中…”表示写入尚未完成。“未保存”表示写入失败或源码被服务器拒绝，
悬停可查看原因。渲染成功不等于保存成功；静态预览和渲染器离线也有独立提示。

首次在桌面打开时显示源码面板，之后记住你的选择；窄屏下源码位于画布下方。
帮助与属性弹窗支持 Tab、Shift+Tab 和 Escape，关闭后焦点返回原来的操作入口。
