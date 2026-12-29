---
title: "Draw an editable AWS architecture diagram"
sidebarTitle: "AWS architecture diagrams"
description: "Trace a write across two Availability Zones in plan and isometric views of one AWS project. Then try an ECS and SQS edit in a separate application diagram."
mode: "wide"
---

A customer saves an order through **Web B**. Follow the solid line out of **API B**. Which zone takes the write? Switch to the plan and trace the dashed line back to its source.

Both views use [this two-zone AWS project](/assets/plates/aws-dual-az.isotopo.json). For the queue exercise below, start with the separate ECS application.

<div className="iso-blueprint is-isometric not-prose" lang="en">
<div className="iso-view-tools">
<a href="/assets/plates/aws-dual-az.isotopo.json" download="aws-dual-az.isotopo.json">Download project ↓</a>
<div className="iso-view-choice"><button type="button" data-swap="">Show plan</button><button type="button" data-pair="" aria-pressed="false">Compare</button></div>
</div>
<div className="iso-drawings" aria-live="polite">
<div className="iso-drawing"><a href="/assets/solutions/aws-dual-az-plan.svg" target="_blank" rel="noopener"><img src="/assets/solutions/aws-dual-az-plan.png" alt="Both APIs write to RDS primary. The dashed purple line carries replication." /></a><div className="iso-legend"><a href="/assets/solutions/aws-dual-az-plan.svg" target="_blank" rel="noopener">Plan SVG ↗</a> Both APIs write to RDS primary. The dashed purple line carries replication.</div></div>
<div className="iso-drawing"><a href="/assets/plates/aws-dual-az.svg" target="_blank" rel="noopener"><img src="/assets/plates/aws-dual-az.png" alt="The two private tiers sit in different zones. The write from API B crosses the gap." /></a><div className="iso-legend"><a href="/assets/plates/aws-dual-az.svg" target="_blank" rel="noopener">Isometric SVG ↗</a> The two private tiers sit in different zones. The write from API B crosses the gap.</div></div>
</div>
</div>

Both solid arrows end at **RDS primary**. The dashed arrow runs from primary to standby for synchronous replication. [Walk through failover and download the two slides](/solutions/aws-multi-az)

## Add SQS in a separate ECS application diagram

Here the API calls a worker directly. You'll put a queue between them. Start by renaming the API.

[Edit this AWS diagram in your browser](https://nexusfox88.github.io/iso-topology/?example=aws). Rename **API / ECS** to **Orders**, apply the label and download the SVG. Save the project to continue in [Studio](./studio.md).

![AWS application: a client reaches an ECS API through an ALB; the API uses ElastiCache and RDS and calls an ECS worker](/assets/aws-agent/before.svg)

[Open the full-size SVG](/assets/aws-agent/before.svg) · [Download the editable project](/assets/aws-agent/before.isotopo.json) · [中文](/zh/guides/agent-isometric-cloud-architecture)

The services use [AWS's architecture icons](https://aws.amazon.com/architecture/icons/) and their original category colors. The white isometric bases keep the diagram readable on a document page. This view shows application relationships; use a separate deployment view when you need VPCs, subnets and availability zones.

## Try one edit in Studio

Download the project above. From the download folder, run this with Node.js and npm installed.

```bash
npx --yes --package=@nexusfox88/iso-topology@latest isotopo studio before.isotopo.json
```

Select **API / ECS** and change its display name to **Orders**. Wait for Studio to save, stop the server and rename the file to `orders.isotopo.json`. Or [download the saved edit](/assets/aws-agent/orders.isotopo.json).

## Give Claude Code the edited file

Open Claude Code or another file-capable agent in the same folder and paste this request.

```text
Use iso-topology to open orders.isotopo.json. Keep the ECS service named Orders.
Replace only the API → Worker connection with Orders → Amazon SQS → Worker.
Preserve the layout. Save orders-queued.isotopo.json, reopen it and export SVG.
List any existing nodes that moved and the connections that changed.
```

[Compare the queued project](/assets/aws-agent/orders-queued.isotopo.json). We saved the rename in Studio and replayed the queue insertion with the CLI. All six original nodes kept their positions. If **API / ECS** reappears, check which file your agent opened.

### Can you tell which file the agent opened?

[Add SQS to the template](/assets/aws-agent/after.isotopo.json) or [add it to the Studio save](/assets/aws-agent/orders-queued.isotopo.json) and you get seven nodes and seven arrows. All six original positions match in both versions. Download both projects into one folder and render them side by side.

```sh
isotopo design after.isotopo.json template
isotopo design orders-queued.isotopo.json saved
```

Open `topology.svg` in each folder. Follow the arrow from ALB. In `template` it lands on **API / ECS**. In `saved` it lands on **Orders**. Both drawings route jobs through SQS. Only the second preserves your teammate’s edit. Give the agent the last saved project when you hand off the work.

Starting from code? [Watch Claude Code trace a label printer](/guides/claude-code-architecture-diagram). To start fresh from the original AWS template, use the request below.

## Ask your agent to draw it

Paste this into your coding agent's chat, in a folder where it can save files:

```text
Install iso-topology if needed, using its official installation guide:
https://iso-topology.beauty/getting-started/01-install

Draw this proposed AWS application:
Client → Application Load Balancer → API on Amazon ECS.
The API uses Amazon RDS for PostgreSQL and Amazon ElastiCache.
The API calls a worker on ECS; the worker writes results to RDS.

Use this editable example as the starting point:
https://iso-topology.beauty/assets/aws-agent/before.isotopo.json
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
https://iso-topology.beauty/assets/aws-agent/after.isotopo.json

Edit my saved project, render the result, and show what changed.
Save the updated project and reopen it to check that the edit survives.
```

![The same AWS application after inserting SQS between the API and ECS worker; existing services retain their positions](/assets/aws-agent/after.svg)

The API now submits jobs to SQS, and the worker consumes them. The database and cache paths stay in place. These arrows show job flow; the worker polls SQS to receive messages.

[Open the full-size result](/assets/aws-agent/after.svg) · [Download the revised project](/assets/aws-agent/after.isotopo.json) · [Inspect the source diff](https://nexusfox88.github.io/iso-topology/files/2a35f019f13267a46fde2b9643685029b2e3847f5cc91b0e12c11aa4290522e5/change.diff.txt)

The example reserves room for SQS. Both versions keep the six original nodes at the same coordinates. Reopening each saved project reproduces its SVG; a later Worker label edit also survives reopening. In a crowded diagram, ask your agent to make room around the changed path before adding another component.

## Adjust it in Studio

Open the revised project with `isotopo studio after.isotopo.json` to adjust the queue. Once the file is saved, render that same revision.

```bash
isotopo design after.isotopo.json out/aws
```

Publish `out/aws/topology.svg` and keep `out/aws/project.isotopo.json` for the [next layout edit](/guides/preserve-diagram-layout).

## Draw your own application

Replace the sample's services and relationships with your system. For an existing deployment, let your agent read the relevant Terraform, Kubernetes or application files and identify the source of each connection. [From code to an architecture diagram](/guides/architecture-diagrams-from-code) walks through that review.

For a more detailed edit walkthrough, see [add a queue to an existing diagram](/articles/edit-architecture-diagrams-with-ai). If you are choosing how to present the system first, compare [architecture views](/guides/choose-architecture-view) or the [Mermaid and isometric examples](/articles/mermaid-to-isometric-architecture-diagrams).

## Trace a request across two zones

If Zone A goes offline, follow the load balancer’s other branch. Zone B has its own checkout and pricing services. Check health checks, spare capacity and shared data dependencies before assuming that branch can handle the full load.

![An application load balancer routes to separate checkout and pricing services in two Availability Zones](/assets/cases/aws-failure-domains.svg)

[Download the two-zone template](/assets/gallery/aws-two-az.yaml) · [Compare the top view](/assets/cases/aws-failure-domains-top.svg)

```bash
npx --yes --package=@nexusfox88/iso-topology@latest isotopo studio aws-two-az.yaml
```

Prefer to sketch the services in a browser first? [Compare three isometric editing workflows](./open-source-architecture-diagram-tools.md).

[Download the dual-AZ project](/guides/cloud-services) to mark an Auto Scaling group across zones and place separate arrow endpoints on one service.
