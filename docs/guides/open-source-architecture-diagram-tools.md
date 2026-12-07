---
title: "Open-source architecture diagram tools: choose a workflow"
sidebarTitle: "Choose a diagram tool"
description: "Compare visual canvases, diagrams as code, C4 modeling, and editable isometric diagrams. Choose by the next change you need to make."
---

Open-source architecture diagram tools include draw.io and Excalidraw for visual authoring; Mermaid, D2 and PlantUML for text-driven diagrams; Diagrams for Python-defined infrastructure; Structurizr DSL for C4 models; and iso-topology for editable isometric or top-down architecture scenes. Choose by the document you want to maintain and the next change you need to make.

Written by the iso-topology maintainers from the official documentation linked below, checked December 3, 2026. [Read in Chinese](../zh/guides/open-source-architecture-diagram-tools.md).

## Start with the work, then choose the tool

| What you need to maintain | A candidate to evaluate | What to check before adopting it |
|---|---|---|
| A diagram arranged directly on a canvas | [draw.io / diagrams.net](https://www.drawio.com/) | Keep the editable diagram file, not only an exported image; check your preferred storage integration. |
| A sketch used in a design discussion | [Excalidraw](https://github.com/excalidraw/excalidraw) | Decide how the team will retain the scene and turn an informal sketch into maintained documentation. |
| Text diagrams inside documentation | [Mermaid](https://mermaid.js.org/) | Confirm which syntax/version the actual documentation host renders; integrations differ. |
| A declarative graph rendered by a local CLI | [D2](https://d2lang.com/) | Try the intended layout engine and retain the D2 source; an exported SVG is not the authoring document. |
| Infrastructure assembled with Python code | [Diagrams](https://diagrams.mingrammer.com/docs/getting-started/installation) | Its local workflow requires Python and Graphviz; include the rendering dependencies in CI. |
| A C4 architecture model | [Structurizr DSL](https://docs.structurizr.com/dsl) | Model the system boundaries first; choose the viewing/export workflow for the model. |
| UML, component, deployment or sequence diagrams in text | [PlantUML](https://plantuml.com/) | Choose the relevant diagram type and rendering setup rather than treating every architecture view as one format. |
| Isometric/top-down scenes with source edits and local agent tools | [iso-topology](../concepts/features-and-limits.md) | Keep YAML, inspect the rendered relationships, and test whether fixed projections suit the audience. |

Check the license for the components, extensions and hosted services you intend to use.

## When is iso-topology a useful candidate?

Try iso-topology for layered architecture illustrations in READMEs and design documents. Keep components, groups and styles in YAML, adjust the diagram in local Studio, and export SVG. Your agent can use the CLI or [MCP](../agent/MCP.md) to continue editing the same project.

For diagrams rendered directly by your documentation host, start with Mermaid. For a reusable C4 model, try Structurizr. For design discussions, try a free-form canvas. Test the edits your team makes most often before choosing.

## Evaluate the next edit, not only the first screenshot

Use the same small task for your shortlisted tools:

1. Represent User → API → Database and retain the editable source.
2. Add Cache and an API → Cache connection.
3. Rename API to Public API through the intended everyday editing workflow.
4. Reopen the saved source and add Worker without losing the rename or existing connections.
5. Export, inspect arrow directions and labels at the destination size, then reproduce the image from a clean checkout.

Record setup effort, editing friction, source changes and rendering dependencies. If an agent is involved, have it read the latest saved file before making the next change.

The [maintainer-run comparison](../agent/evaluation.md) records specific iso-topology, Mermaid and D2 tasks, versions and artifacts for reference during your trial.

## Try a concrete task

- [Make a README diagram](../getting-started/05-publishing.md): edit a three-component service and export it into your repository.
- [Compare Mermaid and isometric views](/articles/mermaid-to-isometric-architecture-diagrams): the same components, connections and colors in three worked examples.
- [Draw a cloud architecture with your agent](/guides/agent-isometric-cloud-architecture): start from an AWS application, save a project, then insert SQS.
