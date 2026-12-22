<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/wordmark-dark.svg">
    <img src="docs/assets/wordmark-light.svg" alt="iso-topology" width="240" height="50">
  </picture>
</div>

<h1 align="center">Draw and edit architecture diagrams with your agent.</h1>

Use the CLI or MCP to generate an isometric diagram. Drag nodes and reroute connections in local Studio. Publish the SVG and keep the editable project in Git.

**Try an edit in your browser**　[Move reads to a replica](https://nexusfox88.github.io/iso-topology/?example=replica) · [Rename an AWS service](https://nexusfox88.github.io/iso-topology/?example=aws)

No install required. Export the SVG and reopen the project to check your edit. For local use, download the [replica](docs/assets/read-routing/primary.isotopo.json) or [AWS](docs/assets/aws-agent/before.isotopo.json) project.

<p align="center">
  <a href="#give-your-agent-a-diagramming-skill"><strong>Install the skill</strong></a> ·
  <a href="#let-your-agent-draw">Draw your first diagram</a> ·
  <a href="#install-it-yourself">Manual install</a> ·
  <a href="https://iso-topology.beauty/gallery">Gallery</a> ·
  <a href="https://iso-topology.beauty/">Documentation</a> ·
  <a href="README.zh-CN.md">简体中文</a>
</p>

[![A 2.5D knowledge-system architecture with horizontal labels for document ingestion and live retrieval](docs/assets/articles/mermaid-isometric/02-rag-hero.svg)](docs/assets/articles/mermaid-isometric/02-rag.svg)

<p align="center"><sub>Document ingestion + live retrieval · An authored example with an editorial frame<br><a href="docs/assets/articles/mermaid-isometric/02-rag.svg">View rendered SVG</a> · <a href="docs/assets/articles/mermaid-isometric/02-rag.yaml">Explore the source</a></sub></p>

[Compare tools](https://iso-topology.beauty/guides/open-source-architecture-diagram-tools) · [Draw ECS and SQS with AWS icons](https://iso-topology.beauty/guides/agent-isometric-cloud-architecture) · [Watch Claude Code trace a Python app](https://iso-topology.beauty/guides/claude-code-architecture-diagram)

<a id="let-your-agent-install-and-draw"></a>

## Give your agent a diagramming skill

`draw-iso-diagram` teaches your agent to create, inspect and continuously edit 2.5D isometric architecture diagrams. Paste this into your existing coding agent:

```text
Install the draw-iso-diagram skill and its complete references from:
https://github.com/NexusFox88/iso-topology-skills/tree/main/skills/draw-iso-diagram
Use it to draw a 2.5D document Q&A system: import documents, chunk and
index them; retrieve passages and generate answers with citations.
Inspect the drawing. Save an SVG and an editable project in this folder,
and give me links to both plus the command to open the project in Studio.
```

**Manual skill installation:** with Node.js and npm available, run this in your project folder:

```bash
npx --yes skills@latest add NexusFox88/iso-topology-skills --skill draw-iso-diagram
```

Choose your agent and installation scope, then start a new session. Send the drawing request below with “Use draw-iso-diagram.” The skill reuses connected MCP tools or a local CLI and guides the agent through renderer installation when needed. You do not need to write YAML or configure MCP first.

[Skill installation and your first edit](https://iso-topology.beauty/agent/skill) · [Read the open skill](skills/draw-iso-diagram/SKILL.md)

Without npm, or if you prefer not to install a skill, use the prompt below; your agent can use the native installer directly.

## Let your agent draw

Open your coding agent in a local project folder and paste this. It needs terminal and file access; you do not need to write diagram source.

```text
Install iso-topology using the official guide:
https://iso-topology.beauty/getting-started/01-install

Draw a 2.5D architecture diagram of a background-job system:
a client calls an API; the API uses Redis and Postgres and sends jobs
to a worker; the worker writes results to Postgres.
Inspect the result and tell me about any remaining layout warnings.
Save an SVG and an editable .isotopo.json project in this folder.
Give me links to both, plus the command to open the project in Studio.
```

**Open the SVG. Keep the project.** Replace the system description with your own. Your agent can use the CLI directly or connect through local MCP; the renderer needs no separate model API key.

[Quickstart](https://iso-topology.beauty/quickstart) · [Connect your agent](https://iso-topology.beauty/agent/clients) · [Agent-readable installation guide](llms-install.md)

### Install it yourself

With Node.js 20+ and system `tar`, run this in your terminal:

```bash
npm install -g @nexusfox88/iso-topology@latest
isotopo doctor
```

Then send the drawing request above to your agent. Without Node, use the [native installer for macOS, Linux or Windows](https://iso-topology.beauty/getting-started/01-install). For local stdio MCP settings, the portable command is `npx --yes @nexusfox88/iso-topology@latest`; see [client configuration](https://iso-topology.beauty/agent/clients).

## The second edit is part of the workflow

The first diagram starts the conversation. Continue from the saved project:

> Add a queue between the API and worker. Keep the existing node IDs and positions, save the revised SVG and project, and explain what changed.

[![Before and after adding a queue, retaining the original five node positions](docs/assets/articles/queue-edit/comparison.png)](docs/assets/articles/queue-edit/comparison.png)

This checked example starts with space reserved for the queue. The edit adds one node and replaces one connection with two. All five original positions stay unchanged; reopening the saved project reproduces the SVG. The report retains one route-clearance warning. It is a reproducible edit, not a promise that every insertion fits without rearranging.

[Check the edit in CI](https://iso-topology.beauty/articles/verify-architecture-diagram-changes) · [Before project](docs/assets/articles/queue-edit/before.isotopo.json) · [After project](docs/assets/articles/queue-edit/after.isotopo.json) · [Source diff](docs/assets/articles/queue-edit/change.diff) · [Verification](docs/assets/articles/queue-edit/verification.json) · [Reproduce it](https://iso-topology.beauty/articles/edit-architecture-diagrams-with-ai)

<a id="the-last-mile-in-studio"></a>

## Take the controls when the details matter

Open your saved project in the local Studio editor:

```bash
isotopo studio path/to/project.isotopo.json
```

With npx instead of a native or global installation:

```bash
npx --yes --package=@nexusfox88/iso-topology@latest isotopo studio path/to/project.isotopo.json
```

![Local Studio showing the canvas, view switch, inspector, source and issue controls](docs/assets/studio.png)

Move and resize nodes. Edit labels and connections. Pan the canvas and switch between isometric and top-down views. Wait for the save confirmation, then have your agent read the saved project before the next edit. Export a fresh SVG when it is ready to share.

You can also run `isotopo studio` to start with the built-in diagram; if `architecture.yaml` exists in the current folder, Studio opens that file instead.

[Bring your own logo](https://iso-topology.beauty/guides/studio#add-your-own-logo). Double-click a service and pick an SVG or PNG. Studio saves the artwork inside the project so a teammate can reopen it offline.

[Studio guide](https://iso-topology.beauty/guides/studio) · [Preserve manual placement](https://iso-topology.beauty/guides/preserve-diagram-layout)

## Give the system a visual structure

Use layers and groups to make the boundaries visible. Use icons and a shared theme to make the components recognizable. These are maintained examples with editable sources, not mockups of future features.

### An agent application, component by component

[![LangChain architecture with enlarged component labels across the client, models, runtime, tools, retrieval and observability groups](docs/assets/langchain-app.svg)](docs/assets/langchain-app.svg)

Follow the client into the LangGraph runtime, then out to models, tools and retrieval. LangSmith's observability group is connected by a separate dashed line. The larger node faces give every service name room to be read.

[View SVG](docs/assets/langchain-app.svg) · [Editable source](samples/topology/langchain-app/input.yaml) · [Explore a lakehouse architecture](docs/assets/lakehouse-agent.svg)

### A data warehouse with a different visual voice

[![DuckDB data warehouse with enlarged source, ingestion, transformation, BI and AI component labels](docs/assets/duckdb-handdrawn.svg)](docs/assets/duckdb-handdrawn.svg)

The DuckDB example retains paper textures and hand-drawn styling, with larger labels and distinct groups for sources, ingestion, transformation, business intelligence and AI. Themes change the presentation; the architecture remains editable.

[View SVG](docs/assets/duckdb-handdrawn.svg) · [Editable source](samples/topology/duckdb-handdrawn/input.yaml) · [ClickHouse ecosystem](docs/assets/clickhouse-hub.svg) · [Style a diagram](https://iso-topology.beauty/guides/styling)

## Keep the diagram with the work

| What you keep | What it is for |
| --- | --- |
| **SVG** | A diagram for READMEs, documentation and design reviews. |
| **Editable `.isotopo.json` project** | Source and layout state for the next Agent or Studio session. |
| **D2, YAML or JSON source** | Text you can inspect, version and review alongside code. YAML supports the full canvas-editing workflow. |
| **Diagnostics** | Observations about the rendered diagram to guide review and further edits. They do not certify the architecture itself. |

Rendering and Studio run locally. Your coding agent has its own model provider and data policy. PNG export uses an optional rasterizer; see [export options](https://iso-topology.beauty/getting-started/05-publishing).

<details>
<summary><strong>Prefer diagrams as code? Start with five lines of D2.</strong></summary>

Save this as `scene.d2`:

```d2
user: User { shape: person }
api: API Gateway
db: Database { shape: cylinder }
user -> api: HTTPS
api -> db: query
```

With the CLI installed:

```bash
isotopo render scene.d2 ./out
isotopo serve scene.d2
```

Open `out/topology.svg`, or the local URL printed by `serve` to edit the source and preview changes. These services describe the drawing; they are not installation dependencies.

[Choose a format](https://iso-topology.beauty/guides/choose-format)

</details>

## Build it into your workflow

| Workflow | Entry point |
| --- | --- |
| Give a coding agent diagram tools | [Client setup](https://iso-topology.beauty/agent/clients) · [MCP reference](https://iso-topology.beauty/agent/MCP) · [Agent skills](skills/README.md) |
| Render diagrams from scripts | [CLI reference](https://iso-topology.beauty/reference/cli) |
| Embed rendering and editing in Go | [Go API](https://iso-topology.beauty/reference/api) · [Package reference](https://pkg.go.dev/github.com/NexusFox88/iso-topology) |
| Author the full scene | [YAML reference](https://iso-topology.beauty/reference/dsl-yaml) · [Agent recipes](https://iso-topology.beauty/agent/RECIPES) |

## Build with us

Bring a real system, a reproducible scene or a visual problem worth solving. For a rendering issue, include the source, expected result and a screenshot.

[Contributing](CONTRIBUTING.md) · [Architecture](development/architecture.md) · [Testing](development/testing.md) · [Report an issue](https://github.com/NexusFox88/iso-topology/issues)

Apache-2.0 · [License](LICENSE). Third-party assets and brand marks retain their applicable terms.

[Recorded Codex → Studio → Claude handoff: projects, checks and limits](https://iso-topology.beauty/agent/skill-handoff).
