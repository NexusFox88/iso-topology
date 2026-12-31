<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/wordmark-dark.svg">
    <img src="docs/assets/wordmark-light.svg" alt="iso-topology" width="240" height="50">
  </picture>
</div>

<h1 align="center">Architecture diagrams that live with your code.</h1>

Draw architecture diagrams in VS Code or Cursor. Let your coding agent edit the same project, trace connections in plan view, review the changes in Git and present the result in 2.5D.

<p align="center">
  <a href="https://marketplace.visualstudio.com/items?itemName=NexusFox88.iso-topology"><strong>Install in VS Code</strong></a> ·
  <a href="https://nexusfox88.github.io/iso-topology/?example=replica">Try an edit online</a> ·
  <a href="https://iso-topology.beauty/guides/embed">Build into my app</a> ·
  <a href="#let-your-agent-draw">Draw with an agent</a> ·
  <a href="#install-it-yourself">Install the CLI</a> ·
  <a href="https://iso-topology.beauty/evaluation">Reviewer kit</a> ·
  <a href="https://iso-topology.beauty/gallery">Gallery</a> ·
  <a href="https://iso-topology.beauty/">Docs</a> ·
  <a href="README.zh-CN.md">简体中文</a>
</p>

## From a first sketch to a design review

Start by [connecting an API to a cache](https://iso-topology.beauty/integrations/vscode). The desktop extension includes the renderer. Open the [two-node project](docs/assets/editor/orders-cache.isotopo.json) to edit it offline, or choose **Start a Diagram** to draw from scratch.

As the system grows, the on-call engineer needs to trace inputs and the design team needs the big picture. In this ClickHouse project, select **ClickPipes** in **Preview with Source** to find its YAML. Check five external connections in **Plan**, then export **Isometric** from the same revision.

[![ClickPipes selected beside its YAML in the VS Code desktop extension](docs/assets/editor/clickhouse-hero.png)](https://iso-topology.beauty/articles/clickhouse-two-views)

[Open the ClickHouse project](docs/assets/plates/clickhouse.isotopo.json) · [29-second drawing demo](https://iso-topology.beauty/assets/editor/orders-cache.mp4) · [Review an alert branch in Cursor](https://iso-topology.beauty/integrations/cursor) · [Embed in Obsidian](https://iso-topology.beauty/integrations/obsidian)

**Already have a dependency graph?** Draw the two hops into [PaymentService](https://iso-topology.beauty/guides/embed#eventcatalog) or trace a [Quarkus request to H2](https://iso-topology.beauty/guides/embed#quarkus) across both views.

## Review a cable move

| [Trace C17 in plan view](docs/assets/office-network/office-network-flat.svg) | [Brief the team in 2.5D](docs/assets/office-network/office-network.svg) |
|:---:|:---:|
| [![The orange line connects Access B to Build 02. Access A still feeds Rack A.](docs/assets/office-network/office-network-flat.png)](docs/assets/office-network/office-network-flat.svg) | [![Build 02 sits between the racks. Its only cable now runs to the green switch on the left.](docs/assets/office-network/office-network.png)](docs/assets/office-network/office-network.svg) |

**Can you catch a wrong port?** Both proposals connect Build 02 to Access B. Only one uses jack B08. [Compare the two drawings offline](https://github.com/NexusFox88/iso-topology-diagrams-example/releases/download/office-c17-preview.1/Trace-C17.zip) or [make the change in VS Code and Obsidian](https://github.com/NexusFox88/iso-topology-diagrams-example/blob/main/office-wiring/try.md).

[Review the change](https://iso-topology.beauty/solutions/office-network) · [Editable project](docs/assets/office-network/office-network.isotopo.json) · [Watch the move](https://iso-topology.beauty/assets/office-network/c17.mp4) · [CLI lab ZIP](https://nexusfox88.github.io/iso-topology/files/1f2bbc9ea7dda5ba0e81aebb45a63b24794092c28365143e5fe2c0a5cec934ce/office-network.zip)

[Trace a leaf-spine failure](https://iso-topology.beauty/solutions/data-center-network) · [Editable project](docs/assets/solutions/fabric.isotopo.json) · [Replay both edits in GitHub Actions](https://github.com/NexusFox88/iso-topology-diagrams-example/tree/main/network-review)

**Which checkout can stay open?** [Review a switch migration](https://iso-topology.beauty/articles/switch-migration-wiring-diagram). Give operations a wiring diagram and the store manager a 2.5D view from the same revision.

## Try an edit in your browser

Drag a service, change a connection and compare both views of the same project.

[AWS](https://nexusfox88.github.io/iso-topology/aws/) · [Azure](https://nexusfox88.github.io/iso-topology/azure/) · [Google Cloud](https://nexusfox88.github.io/iso-topology/gcp/) · [Office network](https://nexusfox88.github.io/iso-topology/network/)

[Trace a write across AWS Availability Zones](https://iso-topology.beauty/guides/agent-isometric-cloud-architecture). Follow API B to the writer in the [plan](docs/assets/solutions/aws-dual-az-plan.svg), then find the boundary it crosses in the [isometric view](docs/assets/plates/aws-dual-az.svg). [Open the shared project](docs/assets/plates/aws-dual-az.isotopo.json).

**[Move reporting reads to a replica](https://nexusfox88.github.io/iso-topology/?example=replica)** · [Starting project](docs/assets/read-routing/primary.isotopo.json)

Select **Read from Replica**. [Compare the two routes](https://iso-topology.beauty/guides/open-source-architecture-diagram-tools) and check that Orders still writes to Primary.

**[Rename an AWS service](https://nexusfox88.github.io/iso-topology/?example=aws)** · [Starting project](docs/assets/aws-agent/before.isotopo.json)

Change **API / ECS** to **Orders**, click **Apply label** and download the project. [Put Amazon SQS between Orders and the worker](https://iso-topology.beauty/guides/agent-isometric-cloud-architecture). In the [finished diagram](docs/assets/aws-agent/orders-queued.isotopo.json), all six original nodes keep their positions.

[Compare plan and isometric views of one AWS deployment](https://iso-topology.beauty/solutions/aws-multi-az). Follow the write from API B across zones.

<a id="let-your-agent-install-and-draw"></a>

## Let your agent draw

Use the [same drawing skill](https://iso-topology.beauty/agent/skill) in Codex, Claude Code, Cursor, Pi or OpenCode. [Check how your agent finds it](https://iso-topology.beauty/agent/compatibility).

Open your project folder in a coding agent with terminal and file access. Paste this request, or [install the drawing skill](#give-your-agent-a-diagramming-skill) for repeated use.

```text
Use iso-topology. If needed, install it following
https://iso-topology.beauty/getting-started/01-install

Draw a 2.5D diagram of a background job system. A client calls the API.
The API uses Redis and Postgres and sends jobs directly to a worker.
The worker writes results to Postgres. Leave room for a queue.

Inspect the diagram and report any layout warnings. Save jobs.svg and
jobs.isotopo.json here. Show me the SVG and how to open the project in Studio.
```

Using Claude Code? [Move one read to a replica](https://nexusfox88.github.io/claude-code-architecture-diagrams/) or [clone the example](https://github.com/NexusFox88/claude-code-architecture-diagrams) and run `/move-reads`. The check rejects writes to the replica and verifies that four other routes stay put.

Starting with code? [Watch Claude Code trace a Python label printer](https://iso-topology.beauty/guides/claude-code-architecture-diagram). The function `render_label()` writes an SVG and inserts a row into SQLite. Both arrows in the [editable diagram](docs/assets/claude-code/start.isotopo.json) should start at the renderer.

[Resume a diagram in a fresh session](https://iso-topology.beauty/guides/claude-code-architecture-diagram#continue-from-a-saved-cloud-diagram). Move a reporting query to a replica without losing the name and position you chose in Studio. Start with the [project saved in Studio](docs/assets/read-routing/studio.isotopo.json).

### Install it yourself

Run these commands in a terminal with Node.js 20+ and system `tar`. For a native binary, follow the [macOS, Linux or Windows instructions](https://iso-topology.beauty/getting-started/01-install).

```bash
npm install -g @nexusfox88/iso-topology@latest
isotopo doctor
```

Your agent can now run the CLI. For a local stdio MCP connection, use `npx --yes @nexusfox88/iso-topology@latest` in your [client configuration](https://iso-topology.beauty/agent/clients).

### Give your agent a diagramming skill

The optional `draw-iso-diagram` skill guides your agent through layout, inspection and edits. Run this in your project folder, choose the agent and installation scope, then start a new session.

```bash
npx skills add NexusFox88/iso-topology-skills --skill draw-iso-diagram
```

Start your request with “Use draw-iso-diagram.” The skill uses an available MCP server or CLI and includes setup instructions if the renderer is missing.

[First edit with the skill](https://iso-topology.beauty/agent/skill) · [Skill source](skills/draw-iso-diagram/SKILL.md) · [Agent installation guide](llms-install.md)

<a id="the-second-edit-is-part-of-the-workflow"></a>

## Add a queue without moving the other services

[Insert the queue in your browser](https://nexusfox88.github.io/iso-topology/?example=queue), or open the [five-node project](docs/assets/articles/queue-edit/before.isotopo.json) locally.

> Open the saved project. Replace API → Worker with API → Queue → Worker. Keep the existing node IDs and positions. Save a new project and SVG, then show me the diff.

[![The direct API to Worker connection becomes two connections through Queue. The five original nodes stay in place.](docs/assets/articles/queue-edit/comparison.png)](https://iso-topology.beauty/articles/edit-architecture-diagrams-with-ai)

In this example, the queue fits in the gap between API and Worker. All five original positions match, and reopening the [revised project](docs/assets/articles/queue-edit/after.isotopo.json) reproduces the SVG byte for byte. The [render report](docs/assets/articles/queue-edit/verification.json) flags one route-clearance warning.

[Replay the queue edit](https://iso-topology.beauty/articles/edit-architecture-diagrams-with-ai) · [Review the source diff](docs/assets/articles/queue-edit/change.diff)

Already using draw.io? [Check a queue insertion with the source build](integrations/drawio-review/).

<a id="the-last-mile-in-studio"></a>
<a id="take-the-controls-when-the-details-matter"></a>

## Edit the saved project in Studio

Open the project from the first prompt in the local editor. Substitute the filename of any project you downloaded.

```bash
isotopo studio jobs.isotopo.json
```

![Local Studio with the diagram canvas, source, inspector and issue list](docs/assets/studio.png)

Drag a node or reroute an arrow. Studio saves changes to the file you opened. Wait for the save confirmation, then ask your agent to read that file before its next edit.

- [Follow a Codex → Studio → Claude Code handoff](https://iso-topology.beauty/agent/skill-handoff). After a manual rename and drag, the next agent kept the **Trace store** label and position.
- [Use your own logos](https://iso-topology.beauty/examples/custom-logos). In the Kite delivery example, replace the dispatch logo in Studio. The [finished project](docs/assets/kite/kite.isotopo.json) embeds all seven SVGs so a teammate can reopen it offline without the artwork folder.

[Studio guide](https://iso-topology.beauty/guides/studio) · [Share an offline review](https://iso-topology.beauty/guides/share-a-diagram) · [Preserve manual placement](https://iso-topology.beauty/guides/preserve-diagram-layout) · [Recorded Codex session](https://iso-topology.beauty/agent/skill-session)

<a id="give-the-system-a-visual-structure"></a>

## Who needs the drawing?

| Task | Working example |
|---|---|
| Explain why two zones share a single writer | [Two PowerPoint slides and the AWS project](https://iso-topology.beauty/solutions/aws-multi-az) |
| Check a switch shutdown and print the installer’s port list | [Two 42U racks and an offline replay](https://iso-topology.beauty/guides/switch-shutdown) · [Wrong-port PR](https://github.com/NexusFox88/iso-topology-diagrams-example/pull/5) |
| Keep a checkout overview and the detailed write path in sync | [Five views of one payment project](https://iso-topology.beauty/guides/keep-diagram-views-consistent) |
| Ask an agent to add Redis and catch a stale service diagram | [Preserve 24 positions and 27 routes](https://iso-topology.beauty/guides/add-cache-without-reflow) |

## More editable diagrams

[Compare the same RAG pipeline in Mermaid and iso-topology](https://iso-topology.beauty/articles/mermaid-to-isometric-architecture-diagrams) · [RAG source](docs/assets/articles/mermaid-isometric/02-rag.yaml)

<a id="an-agent-application-component-by-component"></a>

### LangChain and LangGraph

[![LangGraph runtime connected to models, tools, retrieval and LangSmith](docs/assets/langchain-app.svg)](docs/assets/langchain-app.svg)

Follow the solid lines from the runtime to the tools it calls. The dashed line connects LangSmith to the runtime it observes.

[Edit the LangChain example](https://iso-topology.beauty/examples/langchain-agent-architecture) · [YAML](samples/topology/langchain-app/input.yaml) · [SVG](docs/assets/langchain-app.svg)

<a id="a-data-warehouse-with-a-different-visual-voice"></a>

### DuckDB analytics

[![Hand-drawn DuckDB diagram showing data sources, ingestion, transformation, BI and AI clients](docs/assets/duckdb-handdrawn.svg)](docs/assets/duckdb-handdrawn.svg)

Which tools write data, and which ones query it? Start at DuckDB and follow the arrows to each group.

[Adapt the DuckDB example](https://iso-topology.beauty/examples/duckdb-analytics-ecosystem) · [YAML](samples/topology/duckdb-handdrawn/input.yaml) · [SVG](docs/assets/duckdb-handdrawn.svg) · [Style a diagram](https://iso-topology.beauty/guides/styling)

## Keep the diagram with the work

Commit the project alongside the SVG. In a pull request, [check the write path in GitHub Actions](https://iso-topology.beauty/articles/verify-architecture-diagram-changes) and inspect the rendered arrows. A valid diagram can still send a write to the wrong database.

For text-based workflows, [choose between YAML, JSON and D2](https://iso-topology.beauty/guides/choose-format). YAML supports the full Studio canvas. SVG rendering runs locally. [PNG export](https://iso-topology.beauty/getting-started/05-publishing) requires a rasterizer.

<details>
<summary><strong>Render a five-line D2 file</strong></summary>

Save the following as `scene.d2`.

```d2
user: User { shape: person }
api: API Gateway
db: Database { shape: cylinder }
user -> api: HTTPS
api -> db: query
```

Run these commands with the CLI installed.

```bash
isotopo render scene.d2 ./out
isotopo serve scene.d2
```

Open `out/topology.svg`, or the local URL printed by `serve` to edit the source and preview changes.

</details>

## Build it into your workflow

| Workflow | Entry point |
| --- | --- |
| Connect a coding agent | [Quickstart](https://iso-topology.beauty/quickstart) · [Client setup](https://iso-topology.beauty/agent/clients) · [MCP reference](https://iso-topology.beauty/agent/MCP) · [Agent skills](skills/README.md) |
| Render diagrams from scripts | [First render](https://iso-topology.beauty/guides/cli-quickstart) · [CLI reference](https://iso-topology.beauty/reference/cli) |
| Embed rendering and editing in Go | [Go API](https://iso-topology.beauty/reference/api) · [Package reference](https://pkg.go.dev/github.com/NexusFox88/iso-topology) |
| Author the full scene | [YAML reference](https://iso-topology.beauty/reference/dsl-yaml) · [Agent recipes](https://iso-topology.beauty/agent/RECIPES) |

## Optional usage statistics

Usage reporting is **off by default**. Run `isotopo telemetry preview` to see a sample without sending anything. Use `isotopo telemetry enable` to opt in for the CLI, local MCP server and local Studio on this account. Check with `isotopo telemetry status`.

Each event contains a random installation ID, CLI/MCP/Studio operation, outcome, release version, OS family and CPU architecture. Studio counts server starts and successful saves, including autosaves. No diagram content, prompts, arguments, paths, error messages or account details are sent. The Go library, SDK bridge and exported files do not report usage.

Cloudflare receives the connection IP and forwards only [allowlisted operations](cmd/internal/telemetry/events.json) and the fields above to PostHog US. The relay replaces the IP with a fixed placeholder and disables geolocation and person profiles. Events with the same ID can be linked over time.

- `isotopo telemetry disable` removes the local ID. `isotopo telemetry reset` rotates it if enabled. Neither deletes past events.
- Set `ISOTOPO_TELEMETRY=0`, `DO_NOT_TRACK=1`, `DNT=1` or `CI=true` to suppress reporting for a process. Environment variables alone cannot opt you in.
- The CLI hands one event to a short-lived copy of itself through a private pipe. It exits after delivery or within 12 seconds. A transient failure can trigger one retry with the same random event UUID. There is no resident service or queue on disk.

## Build with us

For rendering issues, please include the smallest diagram that reproduces the problem, a screenshot and the result you expected.

[Contributing](CONTRIBUTING.md) · [Architecture](CONTRIBUTING.md#navigate-the-repository) · [Testing](CONTRIBUTING.md#before-submitting) · [Report an issue](https://github.com/NexusFox88/iso-topology/issues)

Apache-2.0 · [License](LICENSE). Third-party assets and brand marks retain their applicable terms.
