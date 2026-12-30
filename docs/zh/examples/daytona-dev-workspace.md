---
title: "Daytona 开发环境 · 代码检出以后，预览来自哪个工作区？"
sidebarTitle: "Daytona 开发环境"
description: "先定位仓库检出的位置，再沿构建和测试找到预览服务。一次新的提交不会自动改变已经打开的预览，必须确认运行它的工作区和代码版本。"
---

先定位仓库检出的位置，再沿构建和测试找到预览服务。一次新的提交不会自动改变已经打开的预览，必须确认运行它的工作区和代码版本。

[![Daytona 开发环境](/assets/cases/daytona-dev-workspace.png)](/assets/cases/daytona-dev-workspace.svg)

[下载可编辑模板](/assets/gallery/daytona-dev-workspace.yaml) · [复制给 Agent 的修改要求](/zh/guides/start-from-gallery#daytona-dev-workspace) · [打开原图](/assets/cases/daytona-dev-workspace.svg)

## 在副本里试一次

把示例仓库改成前端项目，标出测试失败时应停止的预览路径。

画两个并行工作区，在预览入口旁写明各自版本。沿请求反查，确认两个入口没有意外指向同一个进程。

## 复现这张图

[安装 CLI](/zh/getting-started/01-install)，在下载的模板所在目录执行。将命令中的文件名与下载文件保持一致。

```bash
isotopo validate daytona-dev-workspace.yaml
isotopo render daytona-dev-workspace.yaml ./out-daytona-dev-workspace
isotopo serve daytona-dev-workspace.yaml
```

[在 Studio 里操作](/zh/guides/studio) · [交付两种视图](/zh/guides/deliver) ·

## 用一次重建验证持久化边界

记录启动镜像、仓库版本和工作区标识。写入临时文件后分别执行重启和重建，比较哪些文件还在。把必须交付的代码和构建产物放进明确的持久化路径，避免下一次会话依赖上次进程中的状态。

[English](/examples/daytona-dev-workspace)
