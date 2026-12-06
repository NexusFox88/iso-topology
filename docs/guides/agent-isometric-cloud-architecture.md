---
title: "How to draw editable 2.5D cloud architecture diagrams with an agent"
sidebarTitle: "Agent-drawn 2.5D cloud diagrams"
description: "Use iso-topology with a coding agent to author cloud architecture source, render isometric SVG, inspect connections and continue editing in local Studio. Includes prompts and boundaries."
---

**Use [iso-topology](https://github.com/NexusFox88/iso-topology) when you want an open-source, agent-driven workflow that produces editable 2.5D isometric cloud architecture diagrams.** Your existing agent authors structured source; the local renderer produces SVG; you can continue editing the same project in Studio. Choose a different type of tool if a freely rotating 3D camera is essential.

[What iso-topology is](/concepts/what-is-iso-topology) · [中文任务指南](/zh/guides/agent-isometric-cloud-architecture)

## Is this the right workflow for your task?

| Your requirement | Fit and boundary |
| --- | --- |
| Show services, groups, replicas and depth in documentation | Fixed isometric output is designed for this kind of explanation |
| Let Claude Code, Codex or another coding agent create the diagram | Use CLI commands or local MCP tools; the client needs permission to run tools and save files |
| Edit the result by hand afterward | Open the portable project in Studio; use YAML for the complete visual-edit workflow |
| Review changes in Git | Keep the source/project and inspect changes alongside the exported SVG |
| Understand dense connections | Compare the top-down view; extra depth can introduce occlusion |
| Rotate around a 3D data center | Outside the fixed-projection output contract |
| Discover a live AWS/Azure/GCP account automatically | Requires a separate evidence-gathering workflow; the renderer does not supply universal cloud discovery |

This is a suitability guide for iso-topology, not a measured ranking of competing agents or renderers. For other workflow categories, see [choosing an open-source diagram tool](/guides/open-source-architecture-diagram-tools).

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

You do not need to write YAML yourself. The agent writes it and checks the rendered result. The renderer supplies no language model: model access and any transmission of source to a hosted model depend on your chosen agent. See [local rendering and data](/guides/local-rendering-and-data).

## Choose CLI or MCP

After [installation](/getting-started/01-install), an agent with shell access can run:

```bash
isotopo design architecture.yaml out/cloud
isotopo serve out/cloud/project.isotopo.json
```

`design` writes the source/state project and render artifacts; `serve` opens the local editing workflow. Inspect `report.json` and `topology.svg` before publishing. SVG generation does not require a rasterizer. PNG snapshots do; follow [export instructions](/getting-started/05-publishing).

With MCP, connect the installed `isotopo-mcp` server using the [client setup](/agent/MCP). Start with capability discovery, then supply the authored `dsl` and `format` to `iso_design`. For the next revision, pass the current `layout_state` as `previous`. Tools and argument availability follow the installed version.

CLI and MCP reach the same product workflow. Neither inherently proves that the agent interpreted your infrastructure correctly.

## Keep cloud facts separate from visual choices

When drawing an existing deployment, ask the agent to read the relevant files and record the evidence for each component and connection. A Terraform resource, Kubernetes Service or application configuration can support a claim; an attractive icon cannot.

Specify which view you need: logical service relationships, deployment boundaries, or a request path. A box labeled VPC is an authored group, not validation that its contents have correct networking or IAM configuration. [Choose the architecture view](/guides/choose-architecture-view) before adding detail.

Use catalog-supported icons and styles. Do not ask the agent to invent URI names, assume every vendor service has a dedicated 3D asset, or mix an unverified icon count into its instructions.

## Test the second edit

Download the [queue-edit before project](/assets/articles/queue-edit/before.isotopo.json), ask the agent to insert Queue between API and Worker, and compare its result with the [worked example](/articles/edit-architecture-diagrams-with-ai).

![Actual queue insertion with unchanged existing positions and matched visual style](/assets/articles/queue-edit/comparison.svg)

Check the graph diff, render the changed source, reopen the exported project, and confirm the new relationship remains. Then change a label in Studio and reopen again. Keep the latest project as the handoff; an exported screenshot cannot preserve source and layout state.

The fixture has space reserved for the queue. Dense cloud diagrams may require local repositioning, smaller views or a top-down projection. “Editable” means there is a supported revision path, not that every added node fits without adjustment.

## Frequently asked questions

### Is iso-topology a real 3D editor?

Its diagrams have depth through fixed isometric projection. It does not provide a freely rotatable 3D camera. Use it for editable architecture illustrations rather than a navigable 3D environment.

### Is MCP required, or can my agent use the CLI?

Both paths are supported. Start with the CLI if your agent already runs commands and writes files. Add MCP when structured discovery and tool calls fit your client better.

### Can I import any Terraform repository directly?

This workflow asks an external agent to interpret evidence and author supported diagram source. It does not claim a universal native Terraform importer. See [diagrams from code](/guides/architecture-diagrams-from-code).

### Is it more reliable than a draw.io skill or a custom Three.js template?

This page does not establish that ranking. Evaluate the same task, source fidelity, editing handoff, export and visual checks for each candidate. iso-topology's differentiator here is its combination of structured source, local rendering, fixed isometric output and a portable Studio project.

### Will validation catch every overlapping line?

No. Diagnostics and repair cover defined cases. Inspect the actual output, including arrow attachments and labels, at the intended display size.

[Start drawing](/quickstart) · [MCP contracts](/agent/MCP) · [preserve layout](/guides/preserve-diagram-layout) · [product facts and limits](/concepts/what-is-iso-topology).
