---
title: "How to draw editable 2.5D cloud architecture diagrams with an agent"
sidebarTitle: "Agent-drawn 2.5D cloud diagrams"
description: "Use iso-topology with a coding agent to author cloud architecture source, render isometric SVG, inspect connections and continue editing in local Studio. Includes prompts and downloadable projects."
---

Draw a cloud architecture, inspect its request paths, then make the next change in Studio. This walkthrough uses a Kubernetes example and a queue insertion to show how your agent and the editor can work on the same saved project.

[What iso-topology is](/concepts/what-is-iso-topology) · [中文任务指南](/zh/guides/agent-isometric-cloud-architecture)

## Start from a concrete cloud diagram

![Kubernetes request-path example with editable source](/assets/kubernetes-request.svg)

The [Kubernetes example](/examples/kubernetes-architecture) distinguishes request paths from ownership and provides source. Adapt the infrastructure actually present in your system instead of treating every icon in an example as a required component.

Send your agent this request, replacing the system description with your own:

```text
Use the open-source project NexusFox88/iso-topology to draw an editable
2.5D architecture diagram. Official setup:
https://iso-topology.mintlify.site/getting-started/01-install

Illustrate this proposed system:
Internet client → ingress → application service → Postgres.
The application also sends background jobs to a queue; a worker consumes
those jobs. Group the application and worker as the application tier.
Show the database as the data tier. This is a proposal, not a discovered
production deployment; do not invent cloud resources or availability zones.

Discover the installed tool's supported schema and icons first.
Use YAML for the editable scene. Prefer automatic or relative placement,
then make focused adjustments if the routes or labels are unclear.
Use consistent node/edge styles and inspect arrows at document size.

Save the source, SVG, report and .isotopo.json project.
Return image and project links I can open, and disclose remaining warnings.
```

Your agent writes the YAML and renders it locally. If your source contains private infrastructure details, check your [agent client’s data settings](/guides/local-rendering-and-data) before sharing it.

## Choose CLI or MCP

After [installation](/getting-started/01-install), an agent with shell access can run:

```bash
isotopo design architecture.yaml out/cloud
isotopo serve out/cloud/project.isotopo.json
```

`design` writes the source/state project and render artifacts; `serve` opens the local editing workflow. Inspect `report.json` and `topology.svg` before publishing. SVG generation does not require a rasterizer. PNG snapshots do; follow [export instructions](/getting-started/05-publishing).

With MCP, connect the installed `isotopo-mcp` server using the [client setup](/agent/MCP). Start with capability discovery, then supply the authored `dsl` and `format` to `iso_design`. For the next revision, pass the current `layout_state` as `previous`. Tools and argument availability follow the installed version.

Use whichever interface fits your agent. Review the resulting architecture against your source files before publishing.

## Keep cloud facts separate from visual choices

For an existing deployment, ask the agent to read the relevant Terraform, Kubernetes or application files. Record the file behind each component and connection so a teammate can check the drawing.

Choose a [view](/guides/choose-architecture-view) before adding detail: logical services, deployment boundaries or a request path. Use groups for the VPCs, clusters and subnets relevant to that view.

Choose icons from the [icon catalog](/agent/ICONS), then reuse a consistent style across the diagram.

## Test the second edit

Download the [queue-edit before project](/assets/articles/queue-edit/before.isotopo.json), ask the agent to insert Queue between API and Worker, and compare its result with the [worked example](/articles/edit-architecture-diagrams-with-ai).

![Actual queue insertion with unchanged existing positions and matched visual style](/assets/articles/queue-edit/comparison.svg)

Check the graph diff, render the changed source, reopen the exported project, and confirm the new relationship remains. Then change a label in Studio and reopen again. Keep the latest project as the handoff; an exported screenshot cannot preserve source and layout state.

The example reserves space for the queue. For a denser diagram, make room locally or split the architecture into smaller views.

## Continue editing

Keep the latest project for the next revision. [Preserve manual placement](/guides/preserve-diagram-layout), [export for documentation](/getting-started/05-publishing), or review [supported formats and projections](/concepts/features-and-limits).
