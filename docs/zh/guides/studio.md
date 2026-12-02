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

## 自动保存

serve 模式会将可解析的非空编辑自动保存到绑定的文件。Auto render 控制自动渲染，不控制保存。源码能解析不代表没有校验问题；图可能显示最后一次成功渲染的结果。

修改前保留副本或 Git 版本。外部 Agent 修改文件后，Studio 会在本地内容已同步时读取更新。避免两个写入者同时修改；这不是实时协同合并系统。

## 拖拽与布局

拖动自动布局中的节点时，相关布局可能固化为显式坐标，以保持手工位置。撤销可恢复前一份源码；也可从 Git 恢复布局声明。后续新增节点不一定继续触发原来的自动排布。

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
