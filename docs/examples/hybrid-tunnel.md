---
title: "Draw DNS and VPN paths to a private Azure API"
sidebarTitle: "Hybrid network · DNS and VPN"
description: "Map a build host, a site-to-site tunnel and conditional DNS forwarding. Show why the IP path can work while a private name fails."
---

The build host reaches the API's private IP, but the build still fails with “host not found.” Start at **Build host** and follow the dashed branch before changing the tunnel diagram.

![A build host uses a local DNS server that forwards private queries to an Azure inbound endpoint. The application path runs through the VPN gateways.](/assets/field-notes/hybrid-tunnel.png)

[Editable project](/assets/field-notes/hybrid-tunnel.isotopo.json) · [Full SVG](/assets/field-notes/hybrid-tunnel.svg) · [YAML source](/assets/field-notes/hybrid-tunnel.yaml)

## Draw the lookup and the connection separately

| Question | Trace in this diagram | What to compare |
| --- | --- | --- |
| Where does the host send a lookup? | Build host → Local DNS | The resolver configured on the host |
| Where does the private suffix go? | Local DNS → DNS inbound | The forwarding rule and inbound IP |
| How does the client reach the returned address? | Build host → VPN edge → VPN GW → Private API | The private address and routes on both sides |

The dashed line is a **logical DNS query**. It uses the site-to-site connection too. Drawing it above the tunnel makes the resolver handoff visible. In this example **DNS inbound** is the [Azure DNS Private Resolver inbound endpoint](https://learn.microsoft.com/en-us/azure/dns/dns-private-resolver-overview/) in the VNet. The diagram records the intended paths. Confirm actual reachability separately.

Trace the dashed DNS path in plan view. Switch to the isometric view to see which site owns each gateway. With the [CLI](/getting-started/01-install) installed, run both commands in the project folder.

```sh
isotopo render --projection top hybrid-tunnel.isotopo.json plan
isotopo render --projection iso hybrid-tunnel.isotopo.json sites
```

Open `plan/topology.svg` and `sites/topology.svg`. Both read from the same project.

## Make a failure diagram

Download the project and keep the original for comparison. Open a copy in [Studio](/guides/studio).

```sh
cp hybrid-tunnel.isotopo.json missing-forwarder.isotopo.json
isotopo studio missing-forwarder.isotopo.json
```

Delete only the dashed connection from **Local DNS** to **DNS inbound**. Stop Studio after it saves. Review the edit.

```sh
isotopo review hybrid-tunnel.isotopo.json missing-forwarder.isotopo.json --json
```

Look for one removed connection and four preserved ones. If a gateway disappeared, the edit also changed the transport path.

The [draw.io network diagram guide](https://www.drawio.com/docs/diagram-types/network-diagrams/) covers physical and logical views. Here the isometric sites show ownership while the two line styles separate traffic by purpose. [Have an agent make the failure diagram](/guides/start-from-gallery#hybrid-tunnel).

[中文](/zh/examples/hybrid-tunnel) · [Install iso-topology](/getting-started/01-install) · [Gallery](/gallery)

If one private service works and another times out, [check the DNS answer and TCP destination separately](/examples/azure-private-link-dns).

[Can the branch reach SQL through the hub?](/solutions/azure-hub-spoke)
