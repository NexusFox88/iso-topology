---
title: "Azure Private Link · Blob 可以连接，为什么 Key Vault 仍然超时？"
sidebarTitle: "Azure Private Link"
description: "在同一台客户端分别解析两个名称。这个示例中，`files.blob.core.windows.net` 应指向 `10.4.1.4`，`ops-vault.vault.azure.net` 应指向 `10.4.1.5`。Blob 的解析结果只能验证第一条路径。"
---

在同一台客户端分别解析两个名称。这个示例中，`files.blob.core.windows.net` 应指向 `10.4.1.4`，`ops-vault.vault.azure.net` 应指向 `10.4.1.5`。Blob 的解析结果只能验证第一条路径。

[![Azure Private Link 的两条请求路径](/assets/cloud-traces/azure.png)](/assets/cloud-traces/azure.svg)

[播放路径演示](/assets/cloud-traces/azure.mp4) · [下载可编辑工程](/assets/cloud-traces/azure.isotopo.json)

## 从客户端开始读六步路径

假设机房中的报表任务先读一个 Blob，再单独访问 Key Vault。两个私有终结点在同一子网，两个请求都走 443。先遮住图的下半部，沿第 1 至 3 步跟踪企业 DNS 服务器、中心网络中解析器的入站终结点和私有区域。再遮住上半部，第 4 至 6 步才是客户端拿到地址后经中心网络访问辐射网络的 HTTPS 连接。

播放演示到 5.8 秒，Blob 的地址已经返回，连接才刚开始。9 秒处，访问密钥库要从一次新的名称解析开始。图里省略了递归解析细节、CNAME 链和中间路由跳点。

## 确认私有地址属于哪个资源

向获准使用的私有终结点网卡核对地址、目标资源和子资源。即使返回了一个私有 IP，仍可能连错目标。应用继续使用正常的服务主机名。检查企业解析器是否把相应公共服务后缀转发到入站终结点。特别留意密钥库，客户端使用 `vault.azure.net`，私有区域名称里却是 `vaultcore`。

## 在工程里重现问题

从失败的域名反查 `privatelink.vaultcore.azure.net` 区域和所在网络的关联。再检查 HTTPS 的目的地址。把错误目标标在副本上，保持 Blob 的解析不变。

[在 Studio 对照两个版本](/zh/guides/studio) · [导出平面图与等距图](/zh/guides/deliver)

## 将 DNS 与网络连通性分开

以下地址来自示例网络。实际排查时，把域名换成你有权检查的资源，先记录预期的私有终结点 IP。

| 应用访问的域名 | 关联的私有 DNS 区域 | 预期地址 |
|---|---|---|
| `files.blob.core.windows.net` | `privatelink.blob.core.windows.net` | `10.4.1.4` |
| `ops-vault.vault.azure.net` | `privatelink.vaultcore.azure.net` | `10.4.1.5` |

从应用所在网络运行 PowerShell，记录解析结果、实际选择的 IP 和连接测试。

```powershell
$names = @(
    'files.blob.core.windows.net'
    'ops-vault.vault.azure.net'
)

foreach ($name in $names) {
    Resolve-DnsName -Name $name -Type A -DnsOnly |
        Select-Object Name, Type, NameHost, IPAddress

    Test-NetConnection -ComputerName $name -Port 443 |
        Select-Object ComputerName, RemoteAddress, TcpTestSucceeded
}
```

接着向指定的入站解析器发起查询，比较两条路径。

```powershell
$inbound = Read-Host 'Azure DNS Private Resolver inbound IP'
Resolve-DnsName -Name 'ops-vault.vault.azure.net' -Type A -DnsOnly -Server $inbound |
    Select-Object Name, Type, NameHost, IPAddress
```

| 示例观测 | Blob 存储 | Key Vault |
|---|---|---|
| DNS 返回 | 10.4.1.4 | 10.4.1.5 |
| 实际连接地址 | 10.4.1.4 | 10.4.1.5 |
| TCP 443 | 成功 | 超时 |

此例中两次解析都符合预期。下一步应检查到 Key Vault 终结点的路由和网络访问规则。即使 TCP 成功，应用授权仍需另行确认。

## 在本机重画

```sh
curl -fLO https://iso-topology.beauty/assets/cloud-traces/azure.isotopo.json
sed 's/label: Vault PE/label: Vault test/' azure.isotopo.json > azure-test.isotopo.json
isotopo review azure.isotopo.json azure-test.isotopo.json --json
isotopo design --purpose explanation --width 1680 azure-test.isotopo.json rendered
```

[English](/examples/azure-private-link-dns)
