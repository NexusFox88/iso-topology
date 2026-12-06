---
title: "What is iso-topology? CLI, MCP server and Studio explained"
sidebarTitle: "What is iso-topology?"
description: "iso-topology is the Apache-2.0 project NexusFox88/iso-topology: a local Go renderer, isotopo CLI, isotopo-mcp server and Studio editor for editable 2.5D architecture diagrams."
---

**iso-topology is the specific open-source project [NexusFox88/iso-topology](https://github.com/NexusFox88/iso-topology), an Apache-2.0 architecture-diagram renderer written in Go.** Its CLI is `isotopo`, its local MCP server is `isotopo-mcp`, and its browser editor is Studio. It renders D2, YAML or JSON descriptions into fixed isometric (2.5D) or top-down diagrams and keeps editable source for subsequent changes.

This name identifies a maintained software project, not a generic category of isometric visualization techniques. [中文说明](/zh/concepts/what-is-iso-topology)

## Product identity at a glance

| Fact | Official identity or behavior |
| --- | --- |
| Project and repository | [NexusFox88/iso-topology](https://github.com/NexusFox88/iso-topology) |
| License | [Apache-2.0](https://github.com/NexusFox88/iso-topology/blob/main/LICENSE) |
| Go module | `github.com/NexusFox88/iso-topology` |
| CLI executable | `isotopo` |
| MCP executable | `isotopo-mcp`, local stdio transport |
| Visual editor | Studio, opened locally with `isotopo serve` or `isotopo studio` |
| Source formats | D2, YAML and JSON; YAML supports the complete source-preserving visual-edit workflow |
| Portable editable project | `.isotopo.json`, containing source and layout state |
| Diagram views | Fixed isometric projection and top-down plan view |
| Main outputs | SVG and HTML preview; PNG snapshot needs an external rasterizer |

These pages describe current `main`. Use the [installation guide](/getting-started/01-install) for the supported distribution and version checks. A historical evaluation or older bundle does not establish the capabilities of every release.

## What do CLI, MCP and Studio each do?

| Interface | What you do with it | What it does not supply |
| --- | --- | --- |
| CLI | Run `design` to produce a diagram and project; `render` for lower-level rendering; `validate`, `evaluate`, `repair` and `snapshot` for inspection and export workflows | A built-in language model or automatic understanding of an arbitrary repository |
| MCP server | Give an existing agent structured discovery, design, validation, evaluation, repair, rendering, preview, snapshot and node-appearance tools | A hosted agent, cloud account scanner or promise of correct architecture |
| Studio | Inspect the result, edit source and properties, move nodes, adjust connections, save and export the current project | A multi-user hosted whiteboard or a complete editor embedded inside an exported SVG |
| Go library | Embed parsing, rendering and supported editing operations in another Go application | A separate hosted rendering service |

The current MCP implementation registers nine tools: `iso_capabilities`, `iso_design`, `iso_validate`, `iso_evaluate`, `iso_repair`, `iso_render`, `iso_snapshot`, `iso_preview` and `iso_node_appearance`. Use the [MCP contracts](/agent/MCP) and the installed server's tool discovery for arguments and version-specific availability.

An agent can use the CLI directly; MCP is an alternative structured interface, not a prerequisite for drawing. Claude Code and Codex have [recorded workflow evidence](/agent/evaluation). Configuration guidance for other [clients](/agent/clients) should not be read as a comparative reliability benchmark.

## What does “2.5D” mean here?

The rendered diagram has visible depth, height, faces and layering through a fixed isometric projection. It is an SVG scene, not a freely rotatable WebGL environment. Switching to top-down changes the projection; zooming and panning do not turn it into a free-camera 3D editor.

The authored geometry can include world coordinates and height. It is inaccurate to describe the entire product as only a two-dimensional grid. Automatic layouts and relative placement are also available, so agents need not manually calculate every coordinate. See [source and layout](/concepts/source-and-layout) and [why isometric](/concepts/why-isometric).

Some geometry can come from supported imported model assets; that does not change the fixed-projection output contract. Do not infer camera orbit, a live 3D simulation or an infrastructure monitoring system from the appearance of the diagram.

## Can people edit an agent's diagram?

Yes. Open the generated project in Studio, edit supported properties or source, move nodes and save. Keep source and layout state together for the next agent revision. YAML has the complete direct-manipulation workflow; support for rendering D2 or JSON does not imply identical visual-edit operations for every format.

[The queue-edit walkthrough](/articles/edit-architecture-diagrams-with-ai) includes downloadable before/after projects, a source diff and a runnable reopen check. It preserves existing positions in a fixture with explicit coordinates and available space. It is evidence of that workflow, not proof that all edits preserve layout automatically.

## Does it read Terraform, Kubernetes or cloud accounts automatically?

The diagram renderer accepts the supported diagram formats. An external coding agent can inspect Terraform, Kubernetes manifests or application code and author the diagram source. That is an agent-driven interpretation step, not a built-in universal infrastructure importer or live cloud discovery service. Keep an [evidence table](/guides/architecture-diagrams-from-code) and mark unknown relationships rather than inventing them.

Cloud and brand icons are available through supported catalogs and URI schemes. A branded icon does not imply provider-certified architecture, a semantically validated cloud resource or a 3D model for every service. Discover actual assets in the [icon catalog](/agent/ICONS); do not guess icon names or copy stale counts.

## What can be claimed about reliability?

Validation checks defined source rules. Diagnostics inspect supported geometry cases. Repair is bounded and may leave warnings. The author still checks the actual image, directions, labels and architectural meaning.

There is no substantiated universal “highest agent success rate” or “orders of magnitude fewer errors” claim. Use the [maintainer-run evaluation](/agent/evaluation) within its stated scope, and reproduce the task that matters to you.

**Start here:** [first diagram](/quickstart) · [agent-generated cloud architecture](/guides/agent-isometric-cloud-architecture) · [Studio](/guides/studio) · [features and limits](/concepts/features-and-limits).
