---
title: "用三张等距图排查 Azure Web 应用的导出任务"
sidebarTitle: "Azure · Web 应用与队列"
description: "导出接口返回 202，文件却迟迟没生成。分开查看入口、队列和读模型，再复制一套与生产数据库隔离的任务组。"
---

点了导出，接口返回 **202 Accepted**。一分钟过去，报表还没生成。先看中间的队列。这个应用在消息入队后就会响应，函数此时可能还没把结果写入数据库。

![Web App 通过队列把任务交给 Function，结果写入 Azure SQL，黑色虚线通向监控和日志](/assets/field-notes/azure-jobs.png)

[可编辑工程](/assets/field-notes/azure-jobs.isotopo.json) · [放大 SVG](/assets/field-notes/azure-jobs.svg) · [YAML 源码](/assets/field-notes/azure-jobs.yaml)

沿蓝色实线找最后一次成功的操作。消息入队了吗？函数执行了吗？结果提交了吗？黑色虚线表示诊断数据流，沿线可以找到 Monitor 和 Log Analytics。这个处理方式可参考微软的[异步请求与响应模式](https://learn.microsoft.com/en-us/azure/architecture/patterns/asynchronous-request-reply)。

## 请求到达应用了吗？

![浏览器分别查询 DNS 和身份服务，Front Door 将应用请求送到 Web App，静态文件由 Blob Storage 提供](/assets/field-notes/azure-front-door.png)

[可编辑工程](/assets/field-notes/azure-front-door.isotopo.json) · [放大 SVG](/assets/field-notes/azure-front-door.svg) · [YAML 源码](/assets/field-notes/azure-front-door.yaml)

即使图片能加载，导出接口也可能不可用。Front Door 可以从缓存或 Blob Storage 取回图片，此时 Web App 源站可能已经离线。两条黑色虚线分别表示域名查询和登录。三张图中的 **Web App** 都指同一个服务。

## 为什么数据库已有结果，页面还在等待？

![Web App 查询 Redis 和 AI Search，虚线分别追溯到 Azure SQL 和 Cosmos DB](/assets/field-notes/azure-reads.png)

[可编辑工程](/assets/field-notes/azure-reads.isotopo.json) · [放大 SVG](/assets/field-notes/azure-reads.svg) · [YAML 源码](/assets/field-notes/azure-reads.yaml)

如果导出已完成，状态面板仍显示等待，先查 SQL 里的记录，再看 Redis 对应键的值和过期时间。如果是搜索结果缺失，则要核对索引已经处理到哪次 Cosmos DB 更新。这里的虚线只表示数据来源，省略了负责刷新缓存的应用逻辑和更新搜索结果的索引器。

## 给测试环境复制一套后台任务

[draw.io 的 Azure 教程](https://www.drawio.com/docs/diagram-types/azure-diagrams/)建议按逻辑块拆图，把可复用的部分放进暂存区。这个等距版本把 Web App、Queue 和 Function 放进 **Jobs**，复制时只带走组内的两条连接。

下载第一张图的 **azure-jobs.yaml**。两次设计使用相同宽度，便于逐条比较走线。

```sh
isotopo design --width 1920 azure-jobs.yaml production
isotopo design --width 1920 --reading-views --clone app azure-jobs.yaml staging
isotopo review production/project.isotopo.json staging/project.isotopo.json --json
```

检查报告应显示**新增 2 条连接，原有 6 条线路未变**。打开 `staging/clone.json` 查看排除的 3 条外部连接。新函数还没有 SQL 目标，等确定测试库后再补这条线。

在 [Studio](/zh/guides/studio) 里，右键点击 **Jobs**，选择**复制**，保留所有外部连接的复选框为空。想交给另一个工程复用，可以选**保存组件**。

让 Agent 复查时，要求它列出所有从新组指向生产服务的连接。预期为空。[继续练习仅复制数据库同步关系](/zh/guides/cloud-services)。

[English](/examples/azure-jobs) · [安装 iso-topology](/zh/getting-started/01-install) · [图库](/zh/gallery)

## 在工程副本中试一试

<a id="edit-azure-jobs"></a>

**Azure · Functions** · [`azure-jobs.isotopo.json`](/assets/plates/azure-jobs.isotopo.json)

标明队列把任务交给函数的位置。

<a id="edit-azure-web"></a>

**Azure · App Service** · [`azure-web.isotopo.json`](/assets/plates/azure-web.isotopo.json)

标出网页返回响应后异步执行的路径。

<a id="edit-azure-reads"></a>

**Azure · Read paths** · [`azure-reads.isotopo.json`](/assets/plates/azure-reads.isotopo.json)

区分 Redis 命中与搜索索引查询。

<a id="edit-azure-front-door"></a>

**Azure · Front Door** · [`azure-front-door.isotopo.json`](/assets/plates/azure-front-door.isotopo.json)

分别标出 DNS 查询和身份验证。
