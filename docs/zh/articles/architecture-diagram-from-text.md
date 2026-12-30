---
title: "用九行 D2 画出一个 AI 应用"
sidebarTitle: "从文本到架构图"
description: "从一条请求的去向开始，画出五个组件。再把同步写库改成后台任务，比较两次导出的 SVG。"
---

<div className="iso-post-meta"><a href="/zh/blog">全部文章</a><a href="/articles/architecture-diagram-from-text" hrefLang="en">English</a></div>

第一次接手一个项目，你可能只想知道一件事：用户发出请求后，谁会接触数据库？先画出回答这个问题需要的五个组件。

![从用户到网页再到 API，API 分别访问模型和数据库](/assets/articles/first-app/01-overview.png)

从数据库逆着箭头看，写入者是 API。模型和数据库共享一个调用方，图里没有模型直连数据库的关系。

## 从请求写起

[安装命令行工具](/zh/getting-started/01-install)，新建 `app.d2`。D2 用 `->` 表示有方向的连接。

```text
direction: right
user: User { shape: person }
app: Web app
api: API
model: AI model
db: Database { shape: cylinder }
user -> app -> api
api -> model
api -> db
```

在文件所在目录运行下面的命令。

```bash
isotopo render --theme clean-light --readable app.d2 ./out
```

打开 `out/topology.html` 预览，文档里可以直接使用 `out/topology.svg`。下面是这段 D2 的实际输出。开头的彩色示意图使用 YAML 手动安排位置，两张图的五个组件和四条连线相同。

![九行 D2 与实际渲染结果](/assets/articles/first-app/02-text-to-diagram.png)

## 把写入交给后台任务

现在有一项耗时任务，API 将它放入队列，Worker 完成后写库。把 `api -> db` 这一行替换为下面三行。

```text
queue: Job queue
worker: Worker
api -> queue -> worker -> db
```

```bash
isotopo render --theme clean-light --readable app.d2 ./revised
```

![API 通过队列将任务交给 Worker，后者写入数据库](/assets/articles/first-app/03-background-jobs.png)

打开两份 SVG，重新从数据库向上游追踪。现在紧邻数据库的应该是 Worker。若 API 也直接指向数据库，先检查旧连线有没有删掉。真实系统如果两种写入都存在，建议给每条线标上对应的操作。

D2 会重新计算布局。要让同事在当前图上继续微调，可以运行 `isotopo serve app.d2`，再按 [Studio 指南](/zh/guides/studio)保存项目。

## 从空目录重做一遍

如果还没有 CLI，安装 Go 后可以用下面的命令。已经通过[原生安装器](/zh/getting-started/01-install)安装的读者可以跳过。

```bash
go install github.com/NexusFox88/iso-topology/cmd/isotopo@latest
```

保存上文的 `app.d2`，启动本机预览。

```bash
isotopo serve app.d2
```

先遮住图上的标签，只数从 API 出发的路径。再打开图源，把每个箭头对应到一条调用。把任务移交给后台处理后，客户端收到成功响应和数据库实际完成写入可能发生在不同时间。图上要能找到谁负责重试，哪里还能看见失败。

尝试把 Worker 的显示名称改得更长，再打开 SVG。若新的连线在小图里不易辨认，先固定需要说明的那条路径，再决定是否分成请求视图和后台视图。用 Git 同时保留 D2 和导出图片，评审时先看关系变化，再看画面。

<div role="navigation" className="iso-next-post" aria-label="继续阅读"><a href="/zh/articles/editable-data-architecture"><small>接着读</small>数据平台会变，下一次改图从哪里开始？ →</a></div>
