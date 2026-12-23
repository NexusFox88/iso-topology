---
title: "Azure Private Link works for Blob Storage. Why does Key Vault still time out?"
sidebarTitle: "Azure · Private Link and DNS"
description: "Trace DNS and HTTPS from an on-premises client to two Azure private endpoints. Compare resolver answers, selected addresses and TCP results for Blob and Key Vault."
mode: "wide"
---

The same machine can read a blob and fail to open a connection to a vault. Both private endpoints sit in the same subnet. Both requests use port 443. Before you change a route, find out which two addresses the machine actually tried.

*This is a simulated network exercise. The addresses and results are examples. An AI agent wrote this walkthrough and diagrammed both paths with iso-topology.*

## Start at the client

Imagine a reporting job in a company datacenter. It reads an object from Azure Blob Storage and makes a separate request to Azure Key Vault. The Azure side uses a hub virtual network with an ExpressRoute gateway and an Azure DNS Private Resolver inbound endpoint. A peered spoke hosts both private endpoints. The working example assumes gateway transit, routing and access permissions are in place.

![The client looks up a name through the hub, then connects to the corresponding private endpoint.](/assets/cloud-traces/azure.png)

*Figure 1. Follow the green numbers for Blob Storage. The upper tiles represent private DNS zones linked to the hub. PE means private endpoint. AI-assisted diagram using Microsoft Azure architecture icons.*

Cover the bottom half of the diagram. Steps 1 through 3 still make sense. The client asks its usual DNS server, that server forwards the query to the resolver's inbound endpoint, and Azure DNS uses the linked zone to resolve the name. The purple line shows the logical lookup. The DNS packets still need network connectivity to Azure.

Now cover the top half. Once the client has an address, it can establish a separate TCP connection. Steps 4 through 6 show that connection crossing the hub into the spoke. The resolver never handles the HTTPS payload.

That distinction gives us two independent observations to collect for each service.

## Write down the expected answers first

Get the expected IPs from the network interfaces of the approved private endpoints. Check the target resource and subresource, too. A private address can belong to the wrong endpoint.

| Application hostname | Linked private DNS zone | Expected IP |
|---|---|---|
| `files.blob.core.windows.net` | `privatelink.blob.core.windows.net` | `10.4.1.4` |
| `ops-vault.vault.azure.net` | `privatelink.vaultcore.azure.net` | `10.4.1.5` |

The vault row is easy to get wrong. The application uses **vault.azure.net**, while the private zone contains **vaultcore**. Copying the Blob naming pattern would give you the wrong zone.

Keep the normal service hostname in the application. Configure the corporate resolver to forward the applicable public service suffixes to the inbound endpoint. Microsoft's [DNS zone table](https://learn.microsoft.com/en-us/azure/private-link/private-endpoint-dns) lists the public forwarders separately from the private zones. For public Azure, check `blob.core.windows.net` for Blob and the listed `vault.azure.net` and `vaultcore.azure.net` suffixes for Key Vault. Forwarding only the private suffix can miss the initial lookup.

## Watch the destination change

<video controls playsInline preload="none" width="100%" poster="/assets/cloud-traces/azure.png" aria-label="DNS and HTTPS requests to Blob and Key Vault">
<source src="/assets/cloud-traces/azure.mp4" type="video/mp4" />
</video>

[Play the 18-second walkthrough](/assets/cloud-traces/azure.mp4) · [Full-size diagram](/assets/cloud-traces/azure.png) · [Edit in iso-topology](/assets/cloud-traces/azure.isotopo.json)

The animation shows both working paths. At 00:05.8 the client has the Blob address and begins its HTTPS request. At 00:09 the client starts a fresh lookup for the vault. Watch where the paths split. The purple branch changes at the resolver. The blue branch changes as the hub forwards traffic toward a different endpoint.

The six steps omit recursive DNS internals, the CNAME chain and intermediate routing hops.

## Run the same checks for both names

Use the host that runs the failing workload. A laptop on another VPN profile or a VM inside the spoke may query a different DNS server. These Windows PowerShell commands use the machine's normal resolver and test TCP reachability. Replace the example names with your own.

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

Record both the returned addresses and the address that the connection test selected. Keep multiple answers if you see them. A successful TCP test against a public address tells you very little about the private endpoint.

Suppose the reporting job produces the following observations.

| Test | Blob Storage | Key Vault |
|---|---|---|
| DNS answer | 10.4.1.4 | 10.4.1.5 |
| Selected address | 10.4.1.4 | 10.4.1.5 |
| TCP 443 | Succeeded | Timed out |

The next useful comparison is between the two **blue** branches. Look for a route or filtering decision that distinguishes those destinations. A host route for the vault address can send it through a different appliance even when both endpoints share a subnet. Check the actual next hop, firewall decisions and return path. Compare the private endpoint connection states as well. The table narrows the search but can't identify the faulty device.

## Change one observation

Now suppose the vault name resolves to a public IP. Keep the Blob result unchanged. Which component would you inspect first?

Start with the corporate DNS server's conditional forwarders. If permitted, compare its answer with a query sent directly to the Azure resolver's inbound IP from a host that can reach it.

```powershell
$inbound = Read-Host 'Azure DNS Private Resolver inbound IP'
Resolve-DnsName -Name 'ops-vault.vault.azure.net' -Type A -DnsOnly -Server $inbound |
    Select-Object Name, Type, NameHost, IPAddress
```

If the inbound endpoint returns the expected private IP while the corporate resolver gives a public one, investigate forwarding and caching on the corporate side. If the inbound endpoint also gives the wrong answer, inspect the hub VNet's zone link and the vault's A record. A timeout from this direct probe leaves another possibility open. The test host may lack permission or a route to query the inbound endpoint directly.

A third outcome deserves its own branch. When the client connects and Key Vault returns HTTP 403, inspect the error body and request ID. Check for `ForbiddenByFirewall` before assuming the caller needs a new role. Microsoft's [Key Vault diagnostic guide](https://learn.microsoft.com/en-us/azure/key-vault/general/private-link-diagnostics) covers that distinction. A TCP handshake alone doesn't validate TLS, service policy or the caller's permissions.

## Reproduce the Azure diagram in iso-topology

The upper branch ends at a DNS zone. The lower branch passes through an endpoint. Mark the vault endpoint under investigation and check that the DNS lookup still ends at the same zone.

Download the [editable project](/assets/cloud-traces/azure.isotopo.json) or inspect the [native SVG](/assets/cloud-traces/azure.svg). The project contains the diagram source and embedded icons. The figure adds a legend and numbered steps. The MP4 follows the exported connector paths.

With the [iso-topology CLI](/getting-started/01-install) installed, run this in a fresh folder in a POSIX shell. It creates a second project with a single label change.

```sh
curl -fLO https://iso-topology.beauty/assets/cloud-traces/azure.isotopo.json
sed 's/label: Vault PE/label: Vault test/' azure.isotopo.json > azure-test.isotopo.json
isotopo review azure.isotopo.json azure-test.isotopo.json --json
isotopo design --purpose explanation --width 1680 azure-test.isotopo.json rendered
```

The review should report one changed field, `label` on `spoke/pep2`, with **9 connections preserved and 9 routes unchanged**. Check `rendered/topology.svg` at reading size. The renderer flags clearance around complex shapes for visual inspection. These checks concern the diagram. Use the PowerShell results to assess connectivity.

For a visual edit, run `isotopo studio azure-test.isotopo.json`. In [Studio](/guides/studio), change **Vault test** back to **Vault PE**, save and repeat the review against the original.

For a handoff, leave the next engineer four facts per service. Record the hostname, expected endpoint IP, observed destination and first failed check. “Private Link is broken” rarely tells someone where to start. “The vault resolves to its expected private IP, and TCP 443 times out only for that address” does.

The example adapts Microsoft's [hybrid DNS resolver architecture](https://learn.microsoft.com/en-us/azure/architecture/networking/architecture/azure-dns-private-resolver) and [Private Link hub-and-spoke guidance](https://learn.microsoft.com/en-us/azure/architecture/guide/networking/private-link-hub-spoke-network). The [DNS integration guide](https://learn.microsoft.com/en-us/azure/private-link/private-endpoint-dns-integration) explains the forwarding requirements. Artwork comes from the [Azure architecture icon collection](https://learn.microsoft.com/en-us/azure/architecture/icons/).


For an asynchronous request, [trace the queue in an Azure web app](/examples/azure-jobs).
