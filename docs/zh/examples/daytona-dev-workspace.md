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

[在 Studio 里操作](/zh/guides/studio) · [交付两种视图](/zh/guides/deliver) · [English](/examples/daytona-dev-workspace)
