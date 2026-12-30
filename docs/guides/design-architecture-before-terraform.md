---
title: "Review an Azure private app before writing Terraform"
sidebarTitle: "Design before Terraform"
description: "Draw the inbound, outbound and deployment paths of a private Azure App Service proposal. Review subnet placement, private DNS and CI access before implementation."
---

[Use this template with your agent](/guides/start-from-gallery#azure-private-app) · [Download editable source](/assets/gallery/azure-private-app.yaml) · [Gallery](/gallery)


A private database connection is only one part of a private web app. Your reviewer also needs to see how staff reach the app and how a build reaches its deployment endpoint. Draw those paths before choosing Terraform resources. [中文](../zh/guides/design-architecture-before-terraform.md).

In [this Azure design discussion](https://www.reddit.com/r/AZURE/comments/1wcvtz7/built_a_secure_azure_web_app_with_private/), reviewers spotted an easy mistake: VNet Integration was being read as private inbound access. They also asked how deployment would work once public access was disabled. The two drawings below are a new teaching proposal built around those questions.

## Start with the access paths

![Azure runtime proposal: staff reach an app private endpoint; App Service reaches a SQL private endpoint through VNet Integration](../assets/cases/azure-private-runtime.svg)

[Editable JSON](../assets/cases/azure-private-runtime.json) · [Full SVG](../assets/cases/azure-private-runtime.svg) · [PNG](../assets/cases/azure-private-runtime.png)

Read the blue path first: staff with connectivity to the network reach **App Service through its private endpoint**. Read the teal path next: the app uses **VNet Integration for outbound access**, then reaches SQL through the SQL private endpoint. The arrows describe access direction; responses are omitted.

The three subnet platforms belong to one proposed VNet. The App Service and Azure SQL service tiles sit outside them; the endpoint interfaces sit inside the endpoint subnets. This placement matters more than adding another cloud icon.

Microsoft documents [private endpoints as inbound access](https://learn.microsoft.com/en-us/azure/app-service/overview-private-endpoint) and [VNet Integration as outbound connectivity](https://learn.microsoft.com/en-us/azure/app-service/overview-vnet-integration). App Service's private endpoint and VNet Integration need different subnets. Review private DNS and public-network-access settings alongside the diagram.

## Give the agent the review brief

Follow [agent setup](/quickstart), then ask:

```text
Use iso-topology to draw a proposed internal Azure web app.
Staff connect through our corporate VPN. App Service reads Azure SQL.
Show staff → app private endpoint → App Service in blue.
Show App Service → VNet Integration → SQL private endpoint → SQL in teal.
Put endpoint interfaces inside labeled subnet groups. Keep managed-service
resources outside the subnet groups. Keep integration in a separate subnet.
Use a light background, horizontal labels and orthogonal connectors.
Save an editable project, export SVG, and inspect every arrow.
Record private DNS, public access settings and VPN connectivity as review items.
```

The supplied JSON already contains this layout. Open it locally to adapt the proposal, or let the agent create a version for your own environment.

## Add the missing deployment view

A reviewer now asks: **“Where does the build runner connect after we disable public access?”** Give that path its own figure.

![Deployment proposal: a network-connected build runner reaches the app private endpoint and SCM deployment endpoint, then deploys the app](../assets/cases/azure-private-deployment.svg)

[Editable JSON](../assets/cases/azure-private-deployment.json) · [Full SVG](../assets/cases/azure-private-deployment.svg) · [PNG](../assets/cases/azure-private-deployment.png)

This proposal uses a runner with network connectivity to the private endpoint. The SCM tile represents the app's deployment endpoint, not another application or a requirement for a second private endpoint. Its name must resolve correctly from the runner; Microsoft's [SCM DNS guidance](https://learn.microsoft.com/en-us/azure/app-service/overview-private-endpoint#kuduscm-endpoint) covers the additional hostname.

Ask the agent to create this second view while retaining the `app` identity. Keep build credentials and release permissions in the deployment checklist, where reviewers can inspect them separately from network reachability.

| Review question | Evidence to collect before implementation approval |
| --- | --- |
| Can staff reach only the intended entry point? | DNS result and connectivity test from the intended client network; public access settings |
| Can the app reach SQL privately? | Integration subnet, SQL endpoint and DNS configuration; a connection test from the app |
| Can the runner deploy? | Runner network route, SCM DNS resolution, endpoint access and deployment credentials |
| What is still undecided? | VPN design, DNS ownership, subnet sizing and release permissions |

## Open and revise the drawings

Download either JSON source and ask your agent to open it in local Studio. With the [CLI installed](../getting-started/01-install.md):

```bash
isotopo validate azure-private-runtime.json
isotopo render azure-private-runtime.json ./out-runtime
isotopo serve azure-private-runtime.json
```

Studio saves edits to the served source. For a project with saved layout state, use **Export → Project file** to continue editing later. Review the exported SVG as well as the source before sharing the proposal.

Once the design is agreed, create the infrastructure and attach actual test results to the review. Use [current and target states](./current-and-target-architecture.md) when implementation will happen in stages, and [multiple views](./keep-diagram-views-consistent.md) when runtime and deployment drawings share components.

## Try a change on a copy

<a id="edit-azure-private-deployment"></a>

**Azure · Deployment** · [`azure-private-deployment.isotopo.json`](/assets/plates/azure-private-deployment.isotopo.json)

Trace the build runner to the private deployment endpoint.

<a id="edit-azure-private-runtime"></a>

**Azure · Private access** · [`azure-private-runtime.isotopo.json`](/assets/plates/azure-private-runtime.isotopo.json)

Separate inbound requests from outbound integration.
