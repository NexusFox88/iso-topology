---
title: "Frequently asked questions"
sidebarTitle: "FAQ"
description: "Quick answers to common questions about formats, agents, Studio, saving, layout, and exports."
---

Start with the question closest to your task. Each answer links to the maintained guide or contract.

## Can an AI agent draw the diagram for me?

Yes. Connect the local MCP server or let a shell-capable agent use the CLI. The engine exposes supported fields and structured feedback. [AI quickstart](../getting-started/00-onboarding.md).

## Can I generate an architecture diagram from a code repository?

An agent can inspect the repository and author a model, then use iso-topology to validate and render it. The renderer does not automatically reverse-engineer arbitrary application code. [Repository-to-diagram workflow](./architecture-diagrams-from-code.md).

## Does local rendering mean my AI client never uploads data?

No. The renderer and local MCP transport are separate from the AI client and its model provider. [Local rendering, offline use and data boundaries](./local-rendering-and-data.md).

## Can I keep editing a diagram after an agent generates it?

Retain the authoring source, make your edit, then have the next agent read the saved file. [Watch a recorded source handoff](./edit-ai-generated-diagrams.mdx) and try the four-stage example.

## D2, YAML, or JSON?

D2 is a compact graph input. YAML is recommended for repair and Studio visual edits. JSON serves programmatic composition. [Choose a format](./choose-format.md).

## How do I group services or add replicas?

Use nested parts in a group, or a stack for repeated instances. [Groups](../getting-started/03-grouping.md) · [Replicas](../getting-started/04-replicas-annotations.md).

## Do I need coordinates?

Usually you can start with automatic layouts or relative placement. Explicit offsets remain available for deliberate control. [Arrange nodes](./layout.md).

## Why did automatic layout stop after a drag?

In a plain YAML file, a drag can replace the affected layout with explicit offsets. Undo or restore the layout declarations to resume automatic placement. Use a saved project to keep drag locks separate from source. [Source and layout](../concepts/source-and-layout.md).

## Does Studio save automatically?

In serve mode, nonempty parseable edits sync to the bound file. Static HTML has different behavior. [Saving model](../concepts/source-and-layout.md#saving-is-separate-from-rendering).

## Why do lines or labels overlap?

Projection adds depth and occlusion. Inspect quality feedback, increase spacing or revise the route, then review the image. [Quality workflow](./quality.md).

## Why does SVG work but PNG fail?

Core SVG rendering runs in Go; PNG snapshots require an external rasterizer. [Export guide](../getting-started/05-publishing.md).

## Why is a documented feature missing after installing latest?

These docs follow main; `@latest` selects the newest tagged release. [Installation and versions](../getting-started/01-install.md).

## Is the exported SVG an interactive editor?

No. It is a static image. Use local Studio for source and canvas adjustments. [Features and limits](../concepts/features-and-limits.md).

## Can I embed the engine in my application?

Use the Go package for parsing, rendering and source edits. [Go library](../reference/api.md).
