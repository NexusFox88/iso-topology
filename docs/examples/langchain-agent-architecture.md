---
title: "LangChain agent architecture diagram"
description: "Render a LangChain-style agent architecture from YAML, including runtime, models, retrieval, MCP tools and observability."
---

This example separates an agent application into client/API, runtime and memory,
model providers, retrieval, tools/MCP, and observability. Solid arrows show
runtime relationships; the dashed LangSmith connection distinguishes observation
from the other connections. It is an illustrative architecture, not an executable
LangChain application or a prescription to use every provider shown.

![LangChain agent architecture diagram generated from the linked YAML source](../assets/langchain-app.svg)

[Open the full-size SVG](../assets/langchain-app.svg) · [Download PNG](../assets/langchain-app.png) to inspect the connections and labels. The image is generated from the complete source below.

## Which part do you need to explain?

- [A SQL agent returns the wrong total](/examples/langchain-sql-agent). Follow one query from table discovery to the result.
- [A supervisor delegates a return request](/examples/langchain-multi-agent). Check which tools each specialist receives.
- [A tool call pauses for review](/examples/langchain-agent-loop). Find the checkpoint that lets the conversation resume.

## Get the complete source

The [complete YAML](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/langchain-app/input.yaml)
is the maintained source for this example. It includes all presets, parts and
connectors. Build from the same checkout to reproduce it.

With Go 1.25 or later and Git installed:

```bash
git clone https://github.com/NexusFox88/iso-topology
cd iso-topology
git rev-parse HEAD   # record this revision if you need to reproduce it later
go build -o isotopo ./cmd/isotopo
./isotopo render samples/topology/langchain-app/input.yaml ./out-langchain-app
```

On Windows, build `isotopo.exe` and use that executable name. Open
`out-langchain-app/topology.html` to inspect the output; embed
`out-langchain-app/topology.svg` in your documentation.
For a pinned build, check out a tested tag or commit before building.

## How the scene is organized

The `runtime` group contains the agent and memory tiles. Other groups use
container layouts for models, retrieval and tools. The `heroBlue` and `trayHero`
presets distinguish the runtime from supporting components. The layout uses two
columns with larger node faces and 26-unit base text. Connections retain
isometric orthogonal routing; selected side anchors separate the tool, retrieval
and observability attachments. Review those attachments when moving groups.

## Adapt it to your system

Work on a copy of the source so you can compare changes:

```bash
cp samples/topology/langchain-app/input.yaml my-architecture.yaml
./isotopo serve my-architecture.yaml
```

Open the local Studio URL printed by the command. Parseable source edits automatically save to the bound file. See [Studio](../guides/studio.md) for supported operations.

1. Rename the `agent` label to match your runtime.
2. Remove model providers you do not use from the `models` group.
3. Rename retrieval and tool tiles to match your application boundaries.
4. Change the `heroBlue` preset to adjust runtime styling, then re-render.
5. Inspect labels and orthogonal routes after each structural edit.

## Validate and publish

```bash
./isotopo validate my-architecture.yaml
./isotopo render my-architecture.yaml ./out-custom
```

Validation returns 0 for clean input, 2 for warnings and 3 for errors. Review the findings and inspect labels and routes at the size you plan to publish.

If resvg is installed, create a PNG for a presentation or visual review:

```bash
resvg --width 1400 out-custom/topology.svg out-custom/topology.png
```

See the [export guide](../getting-started/05-publishing.md) for rasterizer setup and output formats.

The illustration is designed for a full-width documentation column. Labels were
reviewed at approximately 900px width, with 320px, 576px and 1600px exports also
inspected. A 320px thumbnail communicates the overall structure; open the SVG
to read every component. Larger authored text does not guarantee legibility at
arbitrarily small embedding sizes.

For the same approach in a light, textured style, see the
[DuckDB analytics ecosystem](/examples/duckdb-analytics-ecosystem).

## Continue

- [Generate and refine diagrams through MCP](../agent/MCP.md).
- [Browse other source examples](../agent/SAMPLES.md).
- [Style a scene](../guides/scene-design.md).

## A five-minute editing task

Open your copied YAML in local Studio, select the `agent` node and change its label to **Support Agent**. Keep its ID unchanged so existing connectors still reference the same component. Render the saved file again and check that the new label appears in both the isometric and top-down output, with the same incoming and outgoing relationships. Run `isotopo validate my-architecture.yaml` and inspect any warnings before publishing.

New to the editor? Follow the [local quickstart](/quickstart), then use the commands above to open this complete sample in Studio.

The project-authored diagram source is available under [Apache-2.0](https://github.com/NexusFox88/iso-topology/blob/main/LICENSE). When reusing it, retain applicable license and notice requirements. A helpful attribution is “Adapted from iso-topology — langchain-agent-architecture”; attribution does not imply endorsement by the depicted products. Third-party logos and names retain their respective rights.

For a closer view of this workflow, open the [LangChain agent loop with checkpoints](/examples/langchain-agent-loop) and its editable template.

## Try the project locally

For an editable project, save the original scene as `input.yaml` in a clean directory. Open the project and check the tool path before adding a new agent.

```sh
isotopo design input.yaml draft
isotopo studio draft/project.isotopo.json
```
