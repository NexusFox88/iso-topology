---
title: "多租户 SaaS · 共用一个入口，怎样避免读错租户的数据？"
sidebarTitle: "多租户 SaaS"
description: "从网关沿租户 A 的请求追到数据库，再以租户 B 的身份重复一遍。入口可以共用，数据连接要分开。图上分区表达了设计意图，实际隔离还需要用权限和访问测试确认。"
---

从网关沿租户 A 的请求追到数据库，再以租户 B 的身份重复一遍。入口可以共用，数据连接要分开。图上分区表达了设计意图，实际隔离还需要用权限和访问测试确认。

[![多租户 SaaS](/assets/cases/saas-tenant-isolation.png)](/assets/cases/saas-tenant-isolation.svg)

[下载可编辑模板](/assets/gallery/tenant-isolation.yaml) · [复制给 Agent 的修改要求](/zh/guides/start-from-gallery#tenant-isolation) · [打开原图](/assets/cases/saas-tenant-isolation.svg)

## 在副本里试一次

新增租户 C，使用独立服务与数据库。保留共享网关和身份服务，检查租户 A、B 没有连到 C 的库。

在新增租户后从每一个数据库逆向追踪。若任一独立数据库出现其他租户的服务连接，先核对边界再交付。

[在 Studio 里操作](/zh/guides/studio) · [交付两种视图](/zh/guides/deliver) · [English](/examples/multi-tenant-saas)
