---
title: "Azure Private Link · Blob 可以连接，为什么 Key Vault 仍然超时？"
sidebarTitle: "Azure Private Link"
description: "在同一台客户端分别解析两个名称。这个示例中，`files.blob.core.windows.net` 应指向 `10.4.1.4`，`ops-vault.vault.azure.net` 应指向 `10.4.1.5`。Blob 的解析结果只能验证第一条路径。"
---

在同一台客户端分别解析两个名称。这个示例中，`files.blob.core.windows.net` 应指向 `10.4.1.4`，`ops-vault.vault.azure.net` 应指向 `10.4.1.5`。Blob 的解析结果只能验证第一条路径。

[![Azure Private Link 的两条请求路径](/assets/cloud-traces/azure.png)](/assets/cloud-traces/azure.svg)

[播放路径演示](/assets/cloud-traces/azure.mp4) · [下载可编辑工程](/assets/cloud-traces/azure.isotopo.json)

## 在工程里重现问题

从失败的域名反查 `privatelink.vaultcore.azure.net` 区域和所在网络的关联。再检查 HTTPS 的目的地址。把错误目标标在副本上，保持 Blob 的解析不变。

[在 Studio 对照两个版本](/zh/guides/studio) · [导出平面图与等距图](/zh/guides/deliver)

[English](/examples/azure-private-link-dns)
