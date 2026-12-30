---
title: "Architecture diagrams as code: 3 editable Mermaid and isometric examples"
sidebarTitle: "Mermaid to isometric diagrams"
description: "Rebuild a Mermaid architecture graph as an editable isometric diagram. Compare service, RAG and DuckDB examples with matched colors, YAML templates and SVG exports."
keywords: ["architecture diagrams as code", "Mermaid alternative for architecture diagrams", "isometric diagrams as code", "Mermaid isometric architecture diagram", "Mermaid architecture diagram layout", "editable architecture diagram template", "RAG architecture diagram", "DuckDB architecture diagram"]
canonical: "https://iso-topology.beauty/articles/mermaid-to-isometric-architecture-diagrams"
"og:title": "Mermaid to isometric architecture diagrams: 3 editable examples"
"og:description": "Three real Mermaid and iso-topology renders. Matching graphs and colors. Editable source included."
"og:image": "https://iso-topology.beauty/assets/articles/mermaid-isometric/01-service-comparison.png"
"og:image:width": "2200"
"og:image:height": "1240"
---

<div className="iso-post-meta"><a href="/blog">All posts</a><a href="/zh/articles/mermaid-to-isometric-architecture-diagrams" hrefLang="zh">简体中文</a></div>

You have a Mermaid diagram that explains the system. Now you need a version for a README, a design review or a presentation, with more deliberate composition and visual hierarchy.

**To make an isometric version, preserve the components and directed connections, re-author their placement in iso-topology YAML, then render an SVG.** iso-topology does not import Mermaid syntax directly. The examples below include both source formats, so you can inspect exactly what changed and start from an editable scene.

![The same six-component service in Mermaid and iso-topology: Client, API, Redis, Postgres, Queue and Worker, with matching colors and six directed connections.](/assets/articles/mermaid-isometric/01-service-comparison.png)

[Open the full-size comparison](/assets/articles/mermaid-isometric/01-service-comparison.svg) · [Download the service YAML](/assets/articles/mermaid-isometric/01-service.yaml)

Written from the iso-topology project perspective. Examples prepared December 5, 2026, using Mermaid 12.4.1 and iso-topology revision `3666b20`. These are illustrative architectures, not vendor deployment diagrams.

## What changed between the two pictures?

The graph stays the same. The presentation changes.

| Held constant | Changed deliberately |
| --- | --- |
| Component IDs and complete labels | Flat shapes versus isometric geometry |
| Directed connections | Node placement and connector paths |
| Node face colors and text colors | Depth, side shading and visual emphasis |
| Edge color and authored stroke width | Ports and routing channels |
| Font family and icon artwork | Spatial grouping within the composition |
| Group membership, where present | Group platform treatment |

Both diagrams use the same SVG-units-to-pixels scale within each comparison. Mermaid has a custom theme and automatic layout. The iso-topology scenes have authored placement and ports. This is a comparison of two authored presentations, **not an automatic-layout benchmark or evidence that one prompt produced the finished scene**. Both sides have editable source.

Mermaid also offers [layout configuration](https://mermaid.ai/open-source/config/layouts.html). If layout alone is the problem, try its available options before changing your diagram workflow.

## Example 1: show the background work around an API

A three-box Client → API → Database picture leaves out the part that often matters in a design review: what happens after a request queues some work?

This service has six components and six directed connections:

```mermaid
flowchart LR
  client[Client] --> api[API]
  api --> db[(Postgres)]
  api --> cache[(Redis)]
  api --> queue[Queue]
  queue --> worker[Worker]
  worker --> db
```

This small code block describes the graph. The downloadable Mermaid source includes the colors and icons used in the comparison; its icon pack and renderer configuration are in the [reproduction package](https://github.com/NexusFox88/iso-topology/tree/main/tools/gen-doc-images/editorial/mermaid-isometric).

![Isometric service diagram with a raised mint API, a Redis branch, and an API to Queue to Worker to Postgres write path.](/assets/articles/mermaid-isometric/01-service-hero.png)

The API is the focal point. Redis sits off the main flow. Queue and Worker form a short background path, and Worker reconnects to Postgres without a long return line around the whole scene. Arrows show dependency or data-flow direction; they do not show HTTP responses, retries or transaction guarantees.

**The useful design decision:** place nodes around the routes you need readers to follow. Raising a box adds emphasis; shortening the write path makes the architecture easier to explain.

[Editable YAML](/assets/articles/mermaid-isometric/01-service.yaml) · [Mermaid source](https://nexusfox88.github.io/iso-topology/files/dde7823288938c64307ece0cc6651dea41b6fa8831587c80abbcaeb2983e3717/01-service.mmd) · [Native SVG](/assets/articles/mermaid-isometric/01-service.svg)

## Example 2: separate RAG ingestion from query-time retrieval

A RAG diagram needs to distinguish work that happens when documents arrive from work that happens when someone asks a question.

![RAG architecture in Mermaid and iso-topology, preserving seven components and six edges across document ingestion and live retrieval.](/assets/articles/mermaid-isometric/02-rag-comparison.png)

The upper lane runs Documents → Chunker → Embeddings → Vector DB. The lower lane runs App → Retriever → LLM, with Retriever → Vector DB representing the retrieval dependency. The simplified graph omits response arrows and the query-embedding implementation; it is a logical overview rather than an execution trace.

![Isometric RAG diagram with parallel ingestion and retrieval lanes and separate connector channels to Vector DB.](/assets/articles/mermaid-isometric/02-rag-hero.png)

The two lanes share the same direction. A separate channel connects the retriever to the vector store. This keeps the storage dependency visible without making the ingestion path look like a step in every user request.

**The useful design decision:** give different lifecycles different lanes. A reader should be able to follow ingestion without accidentally entering the request path.

[Editable YAML](/assets/articles/mermaid-isometric/02-rag.yaml) · [Mermaid source](https://nexusfox88.github.io/iso-topology/files/43140ab5b9e90490bfbac87d2cb33a97aec04fc2bb6087e42f56d75eb2b1c07e/02-rag.mmd) · [Native SVG](/assets/articles/mermaid-isometric/02-rag.svg) · [Full-size comparison](/assets/articles/mermaid-isometric/02-rag-comparison.svg)

For a different RAG template and a longer explanation, see the [RAG pipeline example](/examples/rag-pipeline).

## Example 3: explain a DuckDB file-analysis workflow

This DuckDB example has a different shape: files feed an engine, and the engine supports several outputs. For an overview, fan-in and fan-out are the important relationships.

![DuckDB file-analysis workflow in Mermaid and iso-topology, with CSV and Parquet inputs and Notebook, Dashboard and Parquet export outputs.](/assets/articles/mermaid-isometric/03-duckdb-comparison.png)

CSV files and Parquet feed DuckDB. Notebook, Dashboard and Parquet export are the three downstream uses. The arrows summarize data movement and usage; they do not claim that DuckDB hosts a notebook or dashboard server.

![Isometric DuckDB workflow with an amber engine between grouped file sources and grouped exploration tools, plus a separate export route.](/assets/articles/mermaid-isometric/03-duckdb-hero.png)

Thin platforms mark the same two groups represented in the Mermaid source: file sources and exploration tools. The amber engine is taller than the surrounding tiles. The export route remains separate so that producing a file does not read as another interactive analysis tool.

**The useful design decision:** use depth and grouping to explain the role of a component. Give the engine more emphasis without enlarging every object.

[Editable YAML](/assets/articles/mermaid-isometric/03-duckdb.yaml) · [Mermaid source](https://nexusfox88.github.io/iso-topology/files/c892aaad4756af850f2ef770dbbf5a358ce0644357027d767dd47c44c51441ce/03-duckdb.mmd) · [Native SVG](/assets/articles/mermaid-isometric/03-duckdb.svg) · [Full-size comparison](/assets/articles/mermaid-isometric/03-duckdb-comparison.svg)

## Choose a template and keep its editable project

| Your task | Preview | Reopen in Studio | Review the source |
| --- | --- | --- | --- |
| Explain an API and its background jobs | [Service SVG](/assets/articles/mermaid-isometric/01-service.svg) | [Service project](/assets/editable-comparisons/01-service.isotopo.json) | [YAML](/assets/articles/mermaid-isometric/01-service.yaml) |
| Separate RAG ingestion and retrieval | [RAG SVG](/assets/articles/mermaid-isometric/02-rag.svg) | [RAG project](/assets/editable-comparisons/02-rag.isotopo.json) | [YAML](/assets/articles/mermaid-isometric/02-rag.yaml) |
| Explain a DuckDB file-analysis workflow | [DuckDB SVG](/assets/articles/mermaid-isometric/03-duckdb.svg) | [DuckDB project](/assets/editable-comparisons/03-duckdb.isotopo.json) | [YAML](/assets/articles/mermaid-isometric/03-duckdb.yaml) |

A project contains source and matching layout state. Download it to continue editing; use the SVG in your document.

## Open a template and make it yours

Paste this request into your coding agent. It installs iso-topology if needed, opens the service project and produces an SVG you can use in your document:

```text
Install iso-topology if needed using the official guide:
https://iso-topology.beauty/getting-started/01-install

Download this editable project into the current folder as service.isotopo.json:
https://iso-topology.beauty/assets/editable-comparisons/01-service.isotopo.json

Use isotopo design to write the SVG and saved project into ./out.
Inspect the labels and connections.
Keep the saved component positions, colors and routes.
Give me links to the SVG and editable project, and open the project in
local Studio on out/project.isotopo.json so I can rename the API component.
```

The [quickstart](/quickstart) walks through the first result and how to continue with your agent. For manual setup, use the [native installer or CLI package](/getting-started/01-install); neither requires Go.

With the CLI installed, run these commands in your terminal:

```bash
curl -fL https://iso-topology.beauty/assets/editable-comparisons/01-service.isotopo.json -o service.isotopo.json
isotopo design service.isotopo.json ./out
isotopo serve out/project.isotopo.json
```

The design command writes `out/topology.svg` and `out/project.isotopo.json`. Open the local address printed by `serve`. Keep the project for the next edit and use the SVG in your README or presentation. For the other templates, download the matching RAG or DuckDB project from the table above.

The comparison images record the historical revision noted at the beginning of this article. Use that revision and the [reproduction package](https://github.com/NexusFox88/iso-topology/tree/main/tools/gen-doc-images/editorial/mermaid-isometric) when you need to reproduce those exact comparison files.

The [README export walkthrough](/getting-started/05-publishing) explains how to keep the image and editable source together.

## Try a second edit, then reopen it

In the Studio session opened above, rename **API** to **App** and save the project. Keep the component ID `api`; the name a reader sees is different from the ID that keeps connections attached. Regenerate the exported picture from that saved project:

```bash
isotopo design out/project.isotopo.json ./revised
isotopo serve revised/project.isotopo.json
```

Stop the first local server before starting the second one on the same port. Check that App appears, all six connections remain, and the saved placement is present. Longer labels can change the space a node needs, so inspect your own revision at its intended display size.

An agent can perform the same bounded revision. Give it the latest saved project, not an earlier source snippet:

```text
Read out/project.isotopo.json from disk. Change the api component's label
from API to App. Keep every ID, connection, icon, color and authored
position. Keep the current layout_state as the input to the next design.
Save a new project, render it, and reopen the returned project.
Check that the SVG contains the new label and that the six connections
and existing positions remain. Return the files and remaining issues.
```

These templates use explicit placement. If you start from an automatic layout and drag nodes in Studio, follow [the layout-preservation workflow](/guides/preserve-diagram-layout) to carry those changes into the next agent edit.

To draw your application, [trace its components and calls](/guides/architecture-diagrams-from-code). To discuss a redesign, use separate [current and target views](/guides/current-and-target-architecture).

## How to keep isometric connectors readable

Start with the paths, then add the depth:

1. List every directed connection before arranging nodes. Preserve that list when changing the view.
2. Put a sequence on one isometric axis where possible. Coaxial nodes can connect directly.
3. Use bends along the isometric axes for cross-lane routes. Reserve a channel between lanes instead of sending an arrow across a node face.
4. Choose ports deliberately when several edges meet one component. Check that arrowheads remain attached and distinguishable.
5. Inspect the exported image at the width readers will actually see. Open a full-size SVG when a paired comparison becomes too small on a phone.

These examples use real renderer output. The comparison frames add headings and panel placement; exported node or connector geometry was not retouched. See [connection authoring](/guides/connections), [layout controls](/guides/layout), and [preserving an existing layout during edits](/guides/preserve-diagram-layout).

The recorded checks find zero crossings, occlusions, tunnels and overlaps in these three scenes. Each report still contains an `iso-route-clearance-unresolved` warning for non-convex opaque body coverage. Those metrics have limited coverage and do not replace visual review. Sources, reports, graph checks and reproduction instructions are in the [comparison evidence directory](https://github.com/NexusFox88/iso-topology/tree/main/tools/gen-doc-images/editorial/mermaid-isometric).

## When should you keep Mermaid?

Keep Mermaid when native rendering in your documentation host is central to the workflow, the diagram is easy to follow, or a text change should be enough to update an automatically arranged graph. Check the Mermaid version and supported diagram types in the actual host.

Consider an authored isometric scene when spatial grouping, visual emphasis and a reusable illustration are worth maintaining explicit layout. Isometric projection takes more space and can obscure relationships in dense graphs. A top-down view may communicate a complicated dependency map better. See [choosing an architecture view](/guides/choose-architecture-view) and the broader [open-source diagram tool guide](/guides/open-source-architecture-diagram-tools).

## Common questions

### Can iso-topology convert a Mermaid file directly?

No. There is no native Mermaid importer in this workflow. Recreate the components and edges in YAML, JSON or supported D2 input. These examples provide matching Mermaid and iso-topology sources to make that re-authoring inspectable. See [choosing an input format](/guides/choose-format).

### Do I need an AI agent to create the diagram?

No. Edit the templates directly and render them with the CLI, or ask your agent to [revise the saved project](/guides/ai-architecture-diagram-workflow).

### Can I edit the exported SVG in Studio?

Open the saved `.isotopo.json` project in Studio to continue with its source and layout state. YAML can also be opened directly. The exported SVG is the picture for your document; it does not contain the complete editable project. Keep the project alongside the export for later changes.

### Are these vendor reference architectures?

No. They are small illustrative graphs for explaining layout and presentation. Adapt their components and relationships to the system you actually run.

Article prepared with AI assistance. The comparison images are generated from the linked diagram sources, not generated bitmap artwork.

Try a structural revision next: [add a queue to an existing architecture diagram](/articles/edit-architecture-diagrams-with-ai), with before/after projects, the exact source diff and a checked reopen workflow.

For an AWS application with official service icons, [start from the editable AWS example and add SQS](/guides/agent-isometric-cloud-architecture). The walkthrough includes both saved projects and the source diff.

## Check a second revision

To start from the downloaded YAML instead of the saved project, use a fresh directory. Save the project before the next edit to retain the chosen positions.

```bash
isotopo design 01-service.yaml out
isotopo studio out/project.isotopo.json
```

<div role="navigation" className="iso-next-post" aria-label="More from the blog"><a href="/articles/architecture-diagram-from-text"><small>Read next</small>An AI app in nine lines of D2 →</a></div>
