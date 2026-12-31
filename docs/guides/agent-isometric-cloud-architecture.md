---
title: "AWS topology diagram: trace a write across two Availability Zones"
sidebarTitle: "AWS architecture diagrams"
description: "Trace a database write across two Availability Zones or add an SQS queue to an ECS diagram without moving the existing services."
---

[Compare the write and replication paths](https://nexusfox88.github.io/claude-code-architecture-diagrams/#aws). In plan view, find the two arrows that end at the writer. In the isometric view, check which one crosses a zone boundary.

<div className="iso-guide-jumps">

[Trace a write](#trace-a-write-across-two-zones) · [Add a queue](#add-sqs-to-an-ecs-application) · [Export SVG](#export-the-edited-project)

</div>

<span className="iso-bookmark" id="trace-a-request-across-two-zones" />

## Trace a write across two zones

A customer places an order through **Web B**. Does the write stay in Zone B? In the [dual-AZ project](/assets/plates/aws-dual-az.isotopo.json), follow the solid arrow from **API B**. Choose **Show plan** to check the endpoints, or **Compare** to see both views.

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

The write crosses into **Zone A**. Both APIs write to the same **RDS primary**. The dashed arrow goes from the primary to the standby in Zone B and represents synchronous replication.

[Walk through RDS failover](/solutions/aws-multi-az) to see what changes if the primary goes offline. For a separate checkout and pricing example, open the [two-zone template](/assets/gallery/aws-two-az.yaml) and its [plan view](/assets/cases/aws-failure-domains-top.svg).

<span className="iso-bookmark" id="add-sqs-in-a-separate-ecs-application-diagram" />

## Add SQS to an ECS application

Start here with a separate ECS project. The API calls an ECS worker directly. Insert a queue on that path and leave the database and cache connections alone.

![The load balancer sends requests to an ECS API that calls the worker directly](/assets/aws-agent/before.svg)

<span className="iso-bookmark" id="try-one-edit-in-studio" /><span className="iso-bookmark" id="adjust-it-in-studio" />

### Save the service as Orders

[Open the ECS diagram in your browser](https://nexusfox88.github.io/iso-topology/?example=aws). Select **API / ECS**, change the label to **Orders**, then choose **Apply label**. Download the editable project and name it `orders.isotopo.json`.

Prefer a local editor? Download [before.isotopo.json](/assets/aws-agent/before.isotopo.json) and run this command from the download folder with Node.js and npm installed.

```bash
npx --yes --package=@nexusfox88/iso-topology@latest isotopo studio before.isotopo.json
```

Rename the service in [Studio](./studio.md). Once the edit is saved, stop the server and rename the file to `orders.isotopo.json`. You can also [download the renamed project](/assets/aws-agent/orders.isotopo.json) and start here.

<Accordion title="Let your agent prepare the project instead">

```text
Use iso-topology to open https://iso-topology.beauty/assets/aws-agent/before.isotopo.json
Rename API / ECS to Orders. Keep the positions, AWS icons and connections.
Save orders.isotopo.json, reopen it and export the SVG for review.
```

</Accordion>

<span className="iso-bookmark" id="ask-your-agent-to-draw-it" /><span className="iso-bookmark" id="make-the-next-change" />

### Give Claude Code the edited file

Open Claude Code or another coding agent in the folder containing `orders.isotopo.json`. If needed, [install iso-topology](/quickstart#first-time-install-iso-topology) or [connect an MCP client](/agent/clients).

```text
Use iso-topology to open orders.isotopo.json. Keep the ECS service named Orders.
Replace only the API → Worker connection with Orders → Amazon SQS → Worker.
Preserve the layout. Save orders-queued.isotopo.json, reopen it and export SVG.
List any existing nodes that moved and the connections that changed.
```

### Verify the change

Follow the arrow from the load balancer. It should land on **Orders**, with **Orders → SQS → Worker** downstream. The arrows show job flow. The worker polls SQS to receive messages.

[Download the expected result](/assets/aws-agent/orders-queued.isotopo.json). The Studio rename and CLI queue edit leave all six existing nodes in place. The result has seven nodes and seven arrows.

If you still see **API / ECS**, the agent probably used [the unedited template](/assets/aws-agent/before.svg). The [template with SQS](/assets/aws-agent/after.svg) has the same node count but lacks your rename. Compare the [template project with SQS](/assets/aws-agent/after.isotopo.json) and its [source diff](https://nexusfox88.github.io/iso-topology/files/2a35f019f13267a46fde2b9643685029b2e3847f5cc91b0e12c11aa4290522e5/change.diff.txt) to isolate the queue change.

<span className="iso-bookmark" id="draw-your-own-application" />

## Export the edited project

From the folder containing `orders-queued.isotopo.json`, render the saved project again.

```bash
npx --yes --package=@nexusfox88/iso-topology@latest isotopo design orders-queued.isotopo.json out/aws
```

Publish `out/aws/topology.svg`. Keep `out/aws/project.isotopo.json` for the [next layout edit](/guides/preserve-diagram-layout).

To draw your own system, [trace a request through your code](/guides/architecture-diagrams-from-code). For a larger deployment, [add cloud boundaries and ports](/guides/cloud-services). The [queue editing walkthrough](/articles/edit-architecture-diagrams-with-ai) shows how to review changes line by line.
