---
title: "混合网络排障图怎么画？把 DNS 查询和 VPN 路径分开"
sidebarTitle: "混合网络 · DNS 和 VPN"
description: "构建机能到达私有 IP，却解析不了域名。用一张等距图检查本地 DNS 转发、Azure 入站终结点和站点间 VPN。"
---

构建机能到达 API 的私有 IP，构建日志却提示找不到主机。先从 **Build host** 沿黑色虚线走一遍，看看查询送到了哪里。

![构建机把查询交给本地 DNS，私有域名转发到 Azure 的入站终结点，应用连接经过两端 VPN 网关](/assets/field-notes/hybrid-tunnel.png)

[可编辑工程](/assets/field-notes/hybrid-tunnel.isotopo.json) · [放大 SVG](/assets/field-notes/hybrid-tunnel.svg) · [YAML 源码](/assets/field-notes/hybrid-tunnel.yaml)

## 分开画出查询和连接

| 排查问题 | 图中路径 | 需要核对的配置 |
| --- | --- | --- |
| 构建机向谁查询？ | Build host → Local DNS | 主机实际使用的 DNS 服务器 |
| 谁负责解析私有域名？ | Local DNS → DNS inbound | 后缀对应的转发规则和入站 IP |
| 拿到地址后，连接怎么走？ | Build host → VPN edge → VPN GW → Private API | 解析出的地址与两端的路由 |

虚线表示**逻辑上的 DNS 查询**，它同样经过站点间连接。把这条线单独画在上方，方便核对转发关系。这里的 **DNS inbound** 是 VNet 内的 [Azure DNS Private Resolver 入站终结点](https://learn.microsoft.com/en-us/azure/dns/dns-private-resolver-overview/)。图里记录的是预期路径，实际连通性要在环境中另行验证。

用平面图沿着虚线核对 DNS 转发，再用等距图确认 VPN 网关分属哪两个站点。安装 [CLI](/zh/getting-started/01-install) 后，在下载工程的目录运行

```sh
isotopo render --projection top hybrid-tunnel.isotopo.json plan
isotopo render --projection iso hybrid-tunnel.isotopo.json sites
```

打开 `plan/topology.svg` 和 `sites/topology.svg`。两张图共用一份工程。

## 给故障复盘留一张对照图

下载工程，保留原件，用 [Studio](/zh/guides/studio) 打开副本。

```sh
cp hybrid-tunnel.isotopo.json missing-forwarder.isotopo.json
isotopo studio missing-forwarder.isotopo.json
```

只删除从 **Local DNS** 到 **DNS inbound** 的虚线，保存后停止 Studio，再比较两份工程。

```sh
isotopo review hybrid-tunnel.isotopo.json missing-forwarder.isotopo.json --json
```

预期移除 1 条连接，保留 4 条。如果网关也消失了，就把传输路径一起改掉了。也可以把这条删除要求直接交给 Agent，让它报告保留的连接。

[draw.io 的网络基础设施教程](https://www.drawio.com/docs/diagram-types/network-diagrams/)讨论了物理和逻辑视图。这个版本用两块等距底板区分站点，用线型区分查询和应用访问。

[English](/examples/hybrid-tunnel) · [安装 iso-topology](/zh/getting-started/01-install) · [Gallery](/gallery)

[分支办公室通过哪个入口访问 SQL？](/zh/solutions/azure-hub-spoke)
