---
title: "What is iso-topology? Architecture diagrams for coding agents"
sidebarTitle: "What is iso-topology?"
description: "Create architecture diagrams with your agent, refine them in local Studio, and keep editable projects with your code. Explore the iso-topology workflow."
---

iso-topology is an Apache-2.0 open-source tool for creating, inspecting and continuously editing 2.5D isometric architecture diagrams with coding agents. It provides the official `draw-iso-diagram` Skill, a local CLI, an MCP server and a local Studio editor. Describe your system, inspect the SVG, then continue from the saved editable project.

Save the project and continue from it when the architecture changes. Your agent can add a service or replace a connection; you can move a node or rename a component. The project keeps the source and layout state together.

[Draw your first diagram](/quickstart) · [Try adding a queue](/articles/edit-architecture-diagrams-with-ai) · [中文](/zh/concepts/what-is-iso-topology)

![An existing service diagram before and after adding a queue](/assets/articles/queue-edit/comparison.svg)

## Start with your agent

Describe the system in your existing coding agent. Tell it who the drawing is for and which relationships matter. The agent writes the source, runs the local renderer and saves an image plus an editable project. You can start with a small system without writing YAML yourself.

For example: “Draw an API that sends jobs to a queue, a worker that processes them, and a database for the results. Give me the image and editable project.”

The [quickstart](/quickstart) includes an installation-and-drawing prompt. For service tiers, clusters and cloud resources, follow the [cloud architecture guide](/guides/agent-isometric-cloud-architecture).

## Refine it in Studio

Studio runs in your local browser. Use it to edit labels, move nodes, adjust supported connection properties or edit the source directly. YAML supports the complete visual-edit workflow.

```bash
npx --yes --package=@nexusfox88/iso-topology@latest isotopo studio project.isotopo.json
```

Wait for the save confirmation before handing the file back to your agent. When taking turns, let one participant save at a time so changes do not overwrite each other. [Explore Studio](/guides/studio).

## Keep the drawing with your project

Use the SVG in a README, technical document or design review. Keep the `.isotopo.json` project for its source and layout state. Commit both to Git to review changes and reproduce a drawing from a saved revision.

The [queue example](/articles/edit-architecture-diagrams-with-ai) replaces API → Worker with API → Queue → Worker. Download the before and after projects, inspect the diff, and make your own next edit.

## Choose an interface

| Interface | Use it for |
| --- | --- |
| Official Skill | [draw-iso-diagram](/agent/skill): install the complete workflow from GitHub; no need to author a custom Skill. |
| CLI: `isotopo` | Generate, inspect and export diagrams from a terminal, script or agent |
| MCP: `isotopo-mcp` | Let an MCP-compatible agent discover capabilities and call structured drawing tools |
| Studio | Inspect, adjust and save a project in your local browser |
| Go library | Embed parsing, rendering and supported editing operations in your application |

An agent can use the CLI directly or [connect through MCP](/agent/MCP). Your agent supplies the model; rendering happens locally. Source formats include D2, YAML and JSON. See [choosing a format](/guides/choose-format).

## When is it a good fit?

Isometric views help explain groups, layers and replicas. Top-down views help with dense connections. Both work as static documentation images. The depth comes from a fixed isometric projection; there is no freely rotating 3D camera.

Large systems often benefit from several smaller diagrams. Decide what each view should explain, then inspect the labels and arrows at the intended display size. [Choose an architecture view](/guides/choose-architecture-view).

## About the project

| Project fact | Current source |
| --- | --- |
| Repository and Go module | [NexusFox88/iso-topology](https://github.com/NexusFox88/iso-topology); `github.com/NexusFox88/iso-topology` |
| License | [Apache-2.0](https://github.com/NexusFox88/iso-topology/blob/main/LICENSE) |
| Stable downloads | [Latest release and checksums](https://github.com/NexusFox88/iso-topology/releases/latest) |
| Installation | Native installers and archives for macOS, Linux and Windows; Go is only needed to build from source. [All methods](/getting-started/01-install). |
| Agent connection | CLI for agents with local shell access; [client setup and portable stdio MCP configuration](/agent/clients) for MCP clients. |
| Editable output | Local Studio edits the saved project; SVG exports support fixed isometric and top-down views. PNG export needs an optional rasterizer. |

The rendering engine does not call a model API. Your coding agent supplies the model and follows its own permissions and billing. See [local rendering and data](/guides/local-rendering-and-data) for the boundary between the agent and renderer.

Choosing between diagram tools? [Compare editing workflows](/guides/open-source-architecture-diagram-tools), then try the same saved-project change with your shortlist.

[Install](/getting-started/01-install) · [MCP reference](/agent/MCP) · [Features and limits](/concepts/features-and-limits)
