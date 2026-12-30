---
title: "用三张架构图讲清一次迁移"
sidebarTitle: "当前与目标状态"
description: "用商品目录读取迁移展示当前、灰度与目标阶段，保留组件身份，明确流量切换、数据归属、验收门槛和回滚决策，附可编辑图源。"
---

“当前”和“目标”告诉评审者要去哪里，中间那张图解释怎么过去。本例逐步把**商品目录读取**移出电商应用，订单与写入继续由原系统负责。

## 可下载的对照文件

[可编辑模板](/assets/gallery/catalog-migration.yaml)

在[这次架构路线图讨论](https://www.reddit.com/r/EnterpriseArchitect/comments/1sq0p2x/templates_for_target_architectures_and_roadmapping/)中，提问者希望管理层无需学习建模符号，也能理解目标架构。下面为这类沟通设计一个三阶段教学案例：每一步保留什么、改变什么，以及什么证据允许继续推进。

## 1. 当前：所有请求走原路径

![教学基线：Storefront 经 Route policy 把所有请求交给 Commerce core，后者访问商品目录与订单数据库](../../assets/cases/migration-current.svg)

[可编辑 JSON](../../assets/cases/migration-current.json) · [完整 SVG](../../assets/cases/migration-current.svg) · [PNG](../../assets/cases/migration-current.png)

前台把所有请求交给 Commerce core。Route policy 表示应用入口的逻辑路由职责，在这个假设基线里全部转发给原系统。

换成自己的当前架构时，为这些关系附上仓库版本、部署记录或调用追踪。暖棕色在三张图中始终表示已有能力。

## 2. 过渡：先切一小部分只读请求

![灰度提案：5% 的商品目录读取进入新的读取 API 与快照，其余目录读取、订单和全部写入保留在原系统](../../assets/cases/migration-transition.svg)

[可编辑 JSON](../../assets/cases/migration-transition.json) · [完整 SVG](../../assets/cases/migration-transition.svg) · [PNG](../../assets/cases/migration-transition.png)

绿色分支新增目录读取 API 与目录快照。把 **5% 符合条件的目录读取**切到这条路径。订单、全部写入和剩余目录读取仍走旧路径。已有组件保持 ID、位置和颜色，评审者可以集中看新增能力。

本练习使用经过校验的目录快照，并在试验期间冻结目录更新；订单写入继续留在原系统。如果试验必须同时支持目录实时更新，需要先设计刷新或变更捕获路径，并增加新鲜度检查。图中展示请求路由，快照填充机制单独评审。

微软的 [Strangler Fig 模式](https://learn.microsoft.com/en-us/azure/architecture/patterns/strangler-fig)介绍了通过路由门面逐步替换功能。这里先解决一个小问题：目录读取能否安全地离开原应用？

## 3. 目标：迁移读取，保留写入归属

![目标提案：全部符合条件的商品目录读取进入新 API，订单和目录写入继续由 Commerce core 负责](../../assets/cases/migration-target.svg)

[可编辑 JSON](../../assets/cases/migration-target.json) · [完整 SVG](../../assets/cases/migration-target.svg) · [PNG](../../assets/cases/migration-target.png)

提议目标把符合条件的目录读取全部交给新能力。订单与目录写入仍属于 Commerce core，因此旧系统底座继续保留。

灰度图和目标图使用同样的组件与边，只改变流量策略标签。冻结的快照可以验证路由切换；恢复目录更新前，持续运行的生产目标还需要验证数据刷新机制。

## 两张图之间放一个验收门槛

| 推进步骤 | 需要的证据 | 回滚决策 |
| --- | --- | --- |
| 当前 → 5% 灰度 | 快照来源；约定的更新冻结；代表性响应对比；明确的路由负责人 | 正确性或可用性检查失败时，把读取切回原系统 |
| 5% → 全部符合条件的读取 | 目标负载下的错误与延迟结果；可接受的数据新鲜度；运维负责人 | 回滚窗口结束前保留原读取路径 |
| 恢复目录更新 | 验证过的刷新机制、延迟上限与对账检查 | 读取模型过期时暂停扩大范围 |

和团队一起设定具体阈值，并写在图旁。“5%”是教学策略，不是实测发布结果。只读试验期间，回退请求路由不需要从新 API 迁回写入；依赖这个性质前，仍需检查缓存、会话和副作用。

用[变更记录模板](https://nexusfox88.github.io/iso-topology/files/85fe0977fbc839247441b3620721cb7684b011165027fa3d0a2776385c7dc399/architecture-change-record.txt)保留基线证据、决策状态、发布负责人和测试结果。第二、三张图在获得实施证据前保持“提案”状态。

## 改成自己的三阶段方案

完成 [Agent 配置](/zh/quickstart) 后，描述你要迁移的能力：

```text
用 iso-topology 修改三份电商迁移图源。
各阶段保留共同组件的 ID、位置和样式。
把目录读取替换成我们的真实能力及其负责人。
分别画当前、小范围发布和目标，明确标出流量策略。
保持写入与数据归属可见。
导出三张 SVG，保存可编辑项目用于评审。
列出每次推进需要的证据与回滚决策。
```

用 [CLI](../getting-started/01-install.md) 打开过渡案例：

```bash
isotopo validate migration-transition.json
isotopo render migration-transition.json ./out-transition
isotopo serve migration-transition.json
```

文档可以用 SVG，幻灯片可以用 PNG。让每个阶段紧邻它的验收门槛，避免把三张图一起缩成难以阅读的小图。尚未实施的系统可以先[从需求设计方案](./design-architecture-before-terraform.md)；共享身份的维护方式见[保持多个视图一致](./keep-diagram-views-consistent.md)。
