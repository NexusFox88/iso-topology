---
title: "Draw an AWS architecture with your agent"
sidebarTitle: "Draw an AWS architecture"
description: "Create an editable AWS diagram, then add SQS without moving the existing services. Includes official AWS icons, before-and-after projects, and local Studio steps."
---

Describe your application to your coding agent and get a diagram you can keep editing. This example starts with an API and a background worker running on ECS, then adds an SQS queue between them.

![AWS application: a client reaches an ECS API through an ALB; the API uses ElastiCache and RDS and calls an ECS worker](/assets/aws-agent/before.svg)

[Open the full-size SVG](/assets/aws-agent/before.svg) · [Download the editable project](/assets/aws-agent/before.isotopo.json) · [中文](/zh/guides/agent-isometric-cloud-architecture)

The services use [AWS's architecture icons](https://aws.amazon.com/architecture/icons/) and their original category colors. The white isometric bases keep the diagram readable on a document page. This view shows application relationships; use a separate deployment view when you need VPCs, subnets and availability zones.

## Ask your agent to draw it

Paste this into your coding agent's chat, in a folder where it can save files:

```text
Install iso-topology if needed, using its official installation guide:
https://iso-topology.mintlify.site/getting-started/01-install

Draw this proposed AWS application:
Client → Application Load Balancer → API on Amazon ECS.
The API uses Amazon RDS for PostgreSQL and Amazon ElastiCache.
The API calls a worker on ECS; the worker writes results to RDS.

Use this editable example as the starting point:
https://iso-topology.mintlify.site/assets/aws-agent/before.isotopo.json
Keep its official AWS icons, white background and gray connectors.
Save the project locally, render it, and inspect its labels and arrows.
Give me the SVG and editable project links, not just the source text.
```

Your agent downloads the project and renders it locally. You should receive a picture or a link to `topology.svg`, plus `project.isotopo.json`. The project carries the source, layout state and embedded icons, so the next edit can start from the same drawing.

Prefer to install manually? Follow the [Quickstart installation steps](/quickstart#first-time-install-iso-topology), then send the same request. Agents with shell access can use the CLI immediately; [MCP setup](/agent/clients) is available for clients that use structured tool calls.

## Make the next change

Continue in the same chat:

```text
Open the saved AWS diagram. Insert Amazon SQS between the API and worker:
API → SQS → Worker. Keep the other relationships and existing node positions.
Use the SQS icon and matching style from this example:
https://iso-topology.mintlify.site/assets/aws-agent/after.isotopo.json

Edit my saved project, render the result, and show what changed.
Save the updated project and reopen it to check that the edit survives.
```

![The same AWS application after inserting SQS between the API and ECS worker; existing services retain their positions](/assets/aws-agent/after.svg)

The API now submits jobs to SQS, and the worker consumes them. The database and cache paths stay in place. These arrows show job flow; the worker polls SQS to receive messages.

[Open the full-size result](/assets/aws-agent/after.svg) · [Download the revised project](/assets/aws-agent/after.isotopo.json) · [Inspect the source diff](https://raw.githubusercontent.com/NexusFox88/iso-topology/bbec870957a27d18668f72e692ed937d98d6370b/docs/assets/aws-agent/change.diff.txt)

The example reserves room for SQS. Both versions keep the six original nodes at the same coordinates. Reopening each saved project reproduces its SVG; a later Worker label edit also survives reopening. In a crowded diagram, ask your agent to make room around the changed path before adding another component.

## Adjust it in Studio

Ask your agent to open the saved project in local Studio, or run this in a terminal from the folder containing the downloaded file:

```bash
isotopo serve before.isotopo.json
```

Open the local address printed by the command. Rename a component or adjust its placement, save, and give your agent the latest project for the next revision. For details on preserving manual changes, see [keep your layout when editing](/guides/preserve-diagram-layout).

To render the downloaded project without opening Studio:

```bash
isotopo design before.isotopo.json out/aws
```

The SVG is at `out/aws/topology.svg`; the saved project is at `out/aws/project.isotopo.json`. Use the SVG in documentation, or follow [PNG export](/getting-started/05-publishing) when a publishing platform needs a raster image. On a phone, open the full-size SVG and zoom to read service names.

## Draw your own application

Replace the sample's services and relationships with your system. For an existing deployment, let your agent read the relevant Terraform, Kubernetes or application files and identify the source of each connection. [From code to an architecture diagram](/guides/architecture-diagrams-from-code) walks through that review.

For a more detailed edit walkthrough, see [add a queue to an existing diagram](/articles/edit-architecture-diagrams-with-ai). If you are choosing how to present the system first, compare [architecture views](/guides/choose-architecture-view) or the [Mermaid and isometric examples](/articles/mermaid-to-isometric-architecture-diagrams).
