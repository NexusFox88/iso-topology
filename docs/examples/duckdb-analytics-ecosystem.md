---
title: "DuckDB analytics ecosystem diagram"
description: "An editable isometric DuckDB architecture example with readable component labels, grouped services and orthogonal connections."
---

This illustrative diagram places DuckDB between data sources, ingestion,
transformation, business intelligence and AI/data-science tools. It is a conceptual
architecture, not a deployed service or a claim that every depicted integration
works without additional configuration. The image title “Cloud Data Warehouse”
describes the example's scenario; DuckDB itself is an embedded analytical database.

![DuckDB analytics architecture with enlarged labels and isometric orthogonal connections](../assets/duckdb-handdrawn.svg)

[Open full-size SVG](../assets/duckdb-handdrawn.svg) · [Download PNG](../assets/duckdb-handdrawn.png) · [Complete YAML source](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/duckdb-handdrawn/input.yaml)

## Read the architecture

- **Sources and ingestion** feed the central DuckDB component.
- **Business intelligence and AI/data science** query it.
- **Transformation** is shown as a separate responsibility.

The redraw retains every original component and logical connection. Larger node
faces accommodate 26-unit base text; connection labels use 24-unit text. The
paper texture, category colors and isometric orthogonal routing remain part of
the authored scene. Side anchors distinguish query and transformation paths.

The figure was reviewed at about 900px document width and at 320px, 576px and
1600px export widths. Use the full-size SVG for detailed reading on a narrow
screen; a 320px thumbnail is an overview, not a substitute for readable labels.

## Start with your agent

Paste this into your coding agent:

```text
Install iso-topology using https://iso-topology.beauty/getting-started/01-install.
Read the DuckDB sample at:
https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/duckdb-handdrawn/input.yaml
Adapt a local copy to my analytics system. Ask which sources and consumers I use.
Keep the paper style, readable labels and isometric orthogonal connections.
Inspect the result, report remaining warnings, and save an SVG and editable
.isotopo.json project. Give me the command to open that project in local Studio.
```

For manual installation, use the [installation guide](../getting-started/01-install.md).
With Node.js 20+ and system `tar`:

```bash
npm install -g @nexusfox88/iso-topology@latest
isotopo doctor
```

## Reproduce or edit the sample

Download the complete YAML linked above as `duckdb.yaml`, then run:

```bash
isotopo render --no-repair --report duckdb.yaml ./out-duckdb
isotopo studio duckdb.yaml
```

The SVG is `out-duckdb/topology.svg`; the report records remaining diagnostics.
The documentation generator renders the authored scene without automatic repair,
which is why the reproduction command uses `--no-repair`. Use the same repository
revision and its built CLI when exact output equality matters.

In Studio, rename or remove the components you do not use. Inspect the labels and
connections after changing the structure, wait for the save confirmation, then
have your agent read the saved file before continuing. Rendering diagnostics are
observations about the drawing, not a certification of the architecture.

## Continue

- [LangChain agent architecture](/examples/langchain-agent-architecture)
- [Styling and text](../guides/styling.md)
- [Local Studio](../guides/studio.md)
- [Export and publish](../getting-started/05-publishing.md)

The project-authored source is Apache-2.0 licensed. Third-party names and logos
retain their applicable rights; their inclusion does not imply endorsement.

## Try the project locally

Save the linked DuckDB source as `input.yaml`. For a fresh layout and an editable project, run these commands in the download directory.

```sh
isotopo design input.yaml draft
isotopo studio draft/project.isotopo.json
```
