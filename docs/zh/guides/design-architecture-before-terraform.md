---
title: "写 Terraform 前，先评审 Azure 私网应用的三条路径"
sidebarTitle: "先设计，再写 Terraform"
description: "用 Azure App Service 案例分别画清用户入站、应用出站和 CI 部署路径，检查子网、私有 DNS 与部署入口，附可编辑图源。"
---

数据库能走私网，只回答了一个问题。评审者还需要知道：员工怎么进入应用，构建产物又怎么部署进去。先把这些路径画清楚，再选择 Terraform 资源。

## 可下载的对照文件

[可编辑模板](/assets/gallery/azure-private-app.yaml)

[English](../../guides/design-architecture-before-terraform.md)。

在[这次 Azure 设计讨论](https://www.reddit.com/r/AZURE/comments/1wcvtz7/built_a_secure_azure_web_app_with_private/)中，评审者指出了一个常见误读：把 VNet Integration 当成私网入站访问；另一个追问是，关闭公网后 CI 如何部署。下面围绕这两个问题重新设计一个教学方案。

## 先看用户访问与应用出站

![Azure 运行路径：员工通过应用私有终结点访问 App Service，应用通过 VNet Integration 和 SQL 私有终结点访问数据库](../../assets/cases/azure-private-runtime.svg)

[可编辑 JSON](../../assets/cases/azure-private-runtime.json) · [完整 SVG](../../assets/cases/azure-private-runtime.svg) · [PNG](../../assets/cases/azure-private-runtime.png)

先沿蓝线读：具备网络连通性的员工，通过**应用私有终结点进入 App Service**。再沿青色线读：应用通过 **VNet Integration 出站**，经 SQL 私有终结点访问数据库。箭头表示访问方向，响应路径省略。

三个子网底座属于同一个提议中的 VNet。App Service 和 Azure SQL 服务本身放在底座外，私有终结点接口放在子网内。这个位置关系比多放几个云图标更有用。

微软文档分别说明了[私有终结点的入站用途](https://learn.microsoft.com/en-us/azure/app-service/overview-private-endpoint)和 [VNet Integration 的出站用途](https://learn.microsoft.com/en-us/azure/app-service/overview-vnet-integration)。App Service 私有终结点和 VNet Integration 需要不同子网。评审时同时检查私有 DNS 与公网访问设置。

## 把评审问题交给 Agent

完成 [Agent 配置](/zh/quickstart)后，可以这样描述需求：

```text
用 iso-topology 画一个内部 Azure Web 应用方案。
员工通过公司 VPN 接入，App Service 读取 Azure SQL。
蓝线表示：员工 → 应用私有终结点 → App Service。
青色线表示：App Service → VNet Integration → SQL 私有终结点 → SQL。
把终结点接口放进标明名称的子网分组；托管服务放在子网分组外。
集成子网单独画。用浅色背景、水平标签和折线连线。
保存可编辑项目，导出 SVG，检查每一个箭头。
把私有 DNS、公网访问设置和 VPN 连通性列为待评审项。
```

下载的 JSON 已经包含这个布局。可以直接在本地修改，也可以让 Agent 根据你的环境另建一份。

## 补上容易漏掉的部署路径

评审者接着问：**“关掉公网之后，构建 Runner 连到哪里部署？”** 把这条路径单独画出来。

![部署方案：有私网连通性的 Runner 经应用私有终结点访问 SCM 部署入口，再部署应用](../../assets/cases/azure-private-deployment.svg)

[可编辑 JSON](../../assets/cases/azure-private-deployment.json) · [完整 SVG](../../assets/cases/azure-private-deployment.svg) · [PNG](../../assets/cases/azure-private-deployment.png)

本方案使用能连通私有终结点的 Runner。SCM 方块代表同一个应用的部署入口，并不要求创建第二个应用或另一个私有终结点。Runner 还必须正确解析 SCM 域名；微软的 [SCM DNS 说明](https://learn.microsoft.com/en-us/azure/app-service/overview-private-endpoint#kuduscm-endpoint)介绍了这个额外主机名。

让 Agent 创建第二个视图，并保留 `app` 的身份。部署凭据与发布权限放进检查表，分别确认网络能到达、身份有权限。

| 评审问题 | 实施批准前需要的证据 |
| --- | --- |
| 员工能否从指定入口访问？ | 目标客户端网络的 DNS 与连通性测试；公网访问设置 |
| 应用能否私网访问 SQL？ | 集成子网、SQL 终结点和 DNS 配置；应用内连接测试 |
| Runner 能否部署？ | Runner 路由、SCM DNS 解析、终结点访问和部署凭据 |
| 还有哪些设计没定？ | VPN 方案、DNS 负责人、子网容量、发布权限 |

## 本地打开并修改

下载任一 JSON，让 Agent 在本地 Studio 打开。安装 [CLI](../getting-started/01-install.md) 后，也可以运行：

```bash
isotopo validate azure-private-runtime.json
isotopo render azure-private-runtime.json ./out-runtime
isotopo serve azure-private-runtime.json
```

Studio 把修改保存到所服务的源文件。需要保留项目布局状态时，使用 **Export → Project file**，便于下次继续编辑。分享前同时检查源文件与导出的 SVG。

设计通过后再创建基础设施，把实际测试结果附到评审记录。分阶段实施可以使用[当前、过渡与目标视图](./current-and-target-architecture.md)；运行和部署图共享组件时，参考[保持多个视图一致](./keep-diagram-views-consistent.md)。

## 在工程副本中试一试

<a id="edit-azure-private-deployment"></a>

**Azure · Deployment** · [`azure-private-deployment.isotopo.json`](/assets/plates/azure-private-deployment.isotopo.json)

追踪构建机到私有部署端点的路径。

<a id="edit-azure-private-runtime"></a>

**Azure · Private access** · [`azure-private-runtime.isotopo.json`](/assets/plates/azure-private-runtime.isotopo.json)

用颜色区分入站请求和出站集成。
