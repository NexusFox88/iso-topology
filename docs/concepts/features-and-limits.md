---
title: "Features and limits"
description: "What iso-topology supports: local SVG rendering, automatic layout, Studio editing, MCP tools, export dependencies, and version compatibility."
---

iso-topology is an Apache-2.0 Go CLI and library for generating isometric and
top-down SVG architecture diagrams from text. The CLI executable is `isotopo`;
the MCP server executable is `isotopo-mcp`.

## Choose your workflow

| Workflow | Supported interface |
|---|---|
| Describe nodes and edges | D2 with Dagre or ELK layout |
| Compose groups, replicas and styles | YAML or JSON with automatic layout, relative placement or explicit coordinates |
| Edit visually | Local Studio, started by `isotopo serve input.yaml` |
| Generate with an agent | Seven stdio MCP tools for discovery, validation, evaluation, repair, rendering, snapshots and previews |
| Embed in an application | Go library: parse, validate, render and apply source edits |
| Publish | Static SVG and HTML preview; optional PNG snapshot and PDF export paths |

The generated [capability inventory](../agent/CAPABILITIES.md) lists the current
shapes, composition primitives and styles. The [icon catalog](../agent/ICONS.md)
contains the supported built-in icon URIs. Prefer these generated references to
copying counts into installation scripts or prompts.

## Installation and versions

Go 1.25 or later is required to build the project. These docs track `main`.
`@latest` installs the newest tagged release, which can differ from `main`;
pin a tested tag or commit when reproducibility matters.

The repository is [NexusFox88/iso-topology](https://github.com/NexusFox88/iso-topology).
The module path remains `github.com/MarkovWangRR/iso-topology` for Go imports and
installation commands. These identifiers deliberately differ.

## Local rendering and export dependencies

Core SVG generation runs in Go without a browser. Built-in icons are bundled;
custom HTTP images may require network access. Studio requires a browser to use
its visual editor. PNG snapshots require a supported external rasterizer such
as resvg. PDF export also requires external tooling. See
[publishing](../getting-started/05-publishing.md) for commands and formats.

For offline dependencies and the distinction between local drawing and hosted AI clients, see [local rendering and data boundaries](../guides/local-rendering-and-data.md).

## Limits to check before publishing

- The output is a fixed isometric or top-down projection, not a freely movable 3D camera.
- Studio's editing interactions are not embedded as a full editor in an exported SVG.
- Diagnostics and conservative repair cover defined geometric cases, not every
  possible overlap, curve, font fallback or routing arrangement.
- Authored connector waypoints can constrain repair. A successful render or a
  lower score does not prove that every label is readable or the architecture is correct.
- Text appearance can vary with fonts and downstream SVG consumers. Inspect a
  rasterized image and the actual destination when typography matters.
- There is no universal latency guarantee. Scene density and diagnostic options
  affect runtime; use representative scenes to assess your workload.

For detailed diagnostic scopes, see [the API reference](../reference/api.md).
Start with the [quickstart](../quickstart.mdx), or reproduce the
[ClickHouse](../examples/clickhouse-architecture.md) and
[LangChain agent](../examples/langchain-agent-architecture.md) examples.

## Version and interface facts

Checked on December 2, 2026. These docs follow `main`; the existing stable bundle is v0.16.0. Historical evaluation results retain their own pinned versions.

| Question | Answer and evidence |
|---|---|
| Can I try without installing? | The [browser playground](https://nexusfox88.github.io/iso-topology/) renders YAML in a local Web Worker. It supports up to 40 nodes / 64 KiB and bundled icons, with no model calls or source upload. |
| Is the playground the full Studio? | No. It offers basic node/connection/source edits and downloads. Local Studio provides the broader visual workflow and file autosave. |
| Which formats have source repair? | YAML supports the source-preserving repair workflow. D2/JSON rendering support does not imply every visual edit or repair operation is available in those formats. |
| Does the stable MCP bundle include compact discovery? | v0.16.0 uses ordinary `iso_capabilities`. The optional `section: quickstart` response was added later on main. |
| Which bundle platforms were actually invoked? | macOS arm64 and Linux amd64. Four other OS/architecture combinations were cross-compiled; a complete desktop-host installation was not tested. |
| Does an SVG export contain an editor? | No. Retain YAML and use the playground or Studio for subsequent edits. |
| Does a valid diagram guarantee the correct architecture? | No. Validation checks defined source/geometry rules. The author still checks meaning, directions and visual readability. |
| Is there an independent best-tool ranking? | No. The [27-task comparison](../agent/evaluation.md) is maintainer-run, with small samples and explicit environment/visual limitations. |
| Is there built-in usage telemetry in the CLI? | No default CLI telemetry was added. The playground does not send diagram source or prompts to a backend. A voluntarily submitted GitHub feedback issue is public. |

For setup details use [installation](../getting-started/01-install.md), for tool arguments use [MCP](../agent/MCP.md), and for checked artifacts use [workflow evidence](../agent/evaluation.md).
