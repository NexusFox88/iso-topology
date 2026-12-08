<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/wordmark-dark.svg">
    <img src="docs/assets/wordmark-light.svg" alt="iso-topology" width="240" height="50">
  </picture>
</div>

<h1 align="center">Architecture diagrams you can keep editing.</h1>

<p align="center">Turn a system description into an isometric diagram.<br>Refine it with your agent or in Studio, then keep the project with your code.</p>

<p align="center">
  <a href="#let-your-agent-install-and-draw"><strong>Draw your first diagram</strong></a> ·
  <a href="https://iso-topology.mintlify.site/getting-started/01-install">Install</a> ·
  <a href="https://iso-topology.mintlify.site/gallery">Examples</a> ·
  <a href="README.zh-CN.md">简体中文</a>
</p>

[![ClickHouse analytics architecture, rendered from editable YAML](docs/assets/clickhouse-hub.svg)](samples/topology/clickhouse-hub/input.yaml)

<p align="center"><sub>ClickHouse analytics · Rendered by iso-topology · <a href="samples/topology/clickhouse-hub/input.yaml">Complete source</a></sub></p>

**iso-topology turns D2, YAML and JSON into editable 2.5D architecture diagrams.** Use it for a README, a design review or a walkthrough of how your system works. It runs locally, with a CLI, MCP tools for coding agents, a browser-based Studio editor and a Go library.

- **Explain the structure.** Show services, groups and replicas in isometric or top-down views.
- **Make the next change.** Add a queue with your agent, move a node in Studio, and continue from the saved project.
- **Keep it in Git.** Review the source alongside your code and export SVG for your docs.

## Let your agent install and draw

Open your coding agent in a local project folder. It needs terminal and file access. Send this request, replacing the system with your own:

```text
Install iso-topology using the official guide:
https://iso-topology.mintlify.site/getting-started/01-install

Draw a document Q&A system: document import, chunking and indexing;
then retrieval and an answer with citations for each user question.
Inspect the diagram and save an SVG plus an editable .isotopo.json
project in this folder. Give me links to both files.
```

Open the returned SVG to see the diagram. Keep the project for your next edit. Your agent can use the CLI directly; [MCP setup](https://iso-topology.mintlify.site/agent/clients) is available for clients that support it.

[Step-by-step quickstart](https://iso-topology.mintlify.site/quickstart) · [Agent installation instructions](llms-install.md)

<a id="the-last-mile-in-studio"></a>

## Keep refining the same project

Continue in the same chat:

> Add an answer cache. Show where cache hits bypass retrieval, and keep the existing components.

Then open the saved project in Studio:

```bash
isotopo studio path/to/project.isotopo.json
```

This command assumes native or global npm installation. If your agent used npx, use the full launch command it returns, or follow manual installation below.

![Studio with a diagram, editable source, and local save status](docs/assets/studio.png)

Open the local URL printed in your terminal. Move nodes, rename components and adjust connections. Wait for the save confirmation, then ask your agent to read the saved project before making another change. Export a fresh SVG when you are ready to share it.

[Studio guide](https://iso-topology.mintlify.site/guides/studio) · [Keep manual placement](https://iso-topology.mintlify.site/guides/preserve-diagram-layout) · [Try adding a queue](https://iso-topology.mintlify.site/articles/edit-architecture-diagrams-with-ai)

## Install and connect manually

Already have Node 20+ and system tar? Install the latest version in your terminal:

```bash
npm install -g @nexusfox88/iso-topology@latest
isotopo doctor
```

Then use the `isotopo` commands on this page. Without a global installation, open the agent’s project with `npx --yes --package=@nexusfox88/iso-topology@latest isotopo studio path/to/project.isotopo.json`. Without Node, choose the native installation below.

[Install the native CLI](https://iso-topology.mintlify.site/getting-started/01-install) on macOS, Linux or Windows, then run:

```bash
isotopo doctor
isotopo studio
```

Open the local URL printed in your terminal to edit the starter diagram. If `architecture.yaml` already exists in the current folder, Studio uses that file instead.

The installation guide also covers **npx** and **Go**. To connect Codex, Claude Code, Cursor or another agent, follow [client setup](https://iso-topology.mintlify.site/agent/clients).

## Or start with five lines

Save as `scene.d2`:

```d2
user: User { shape: person }
api: API Gateway
db: Database { shape: cylinder }
user -> api: HTTPS
api -> db: query
```

Render it with the installed CLI:

```bash
isotopo render scene.d2 ./out
isotopo serve scene.d2
```

The image is `out/topology.svg`. Open the local URL from `serve` to edit the source and preview changes. D2 is compact for relationships; use YAML for the full canvas-editing workflow.

[Choose a format](https://iso-topology.mintlify.site/guides/choose-format) · [Publish to a README](https://iso-topology.mintlify.site/getting-started/05-publishing)

## One engine, different visual languages

<table>
  <tr>
    <td width="50%"><a href="samples/topology/duckdb-handdrawn/input.yaml"><img src="docs/assets/duckdb-handdrawn.svg" alt="DuckDB architecture with paper textures and hand-drawn styling"></a></td>
    <td width="50%"><a href="samples/topology/lakehouse-agent/input.yaml"><img src="docs/assets/lakehouse-agent.svg" alt="Lakehouse and AI agent architecture with layered groups"></a></td>
  </tr>
  <tr>
    <td><strong>DuckDB · Paper & ink</strong><br><a href="samples/topology/duckdb-handdrawn/input.yaml">Explore the source →</a></td>
    <td><strong>Lakehouse · Layers & systems</strong><br><a href="samples/topology/lakehouse-agent/input.yaml">Explore the source →</a></td>
  </tr>
</table>

Use groups and layers to explain ownership, icons to identify services, and a shared theme to keep the diagram consistent. Switch to a top-down view for dense connections.

[Explore the gallery](https://iso-topology.mintlify.site/gallery) · [Style a diagram](https://iso-topology.mintlify.site/guides/styling) · [Export SVG, PNG or PDF](https://iso-topology.mintlify.site/getting-started/05-publishing)

## Build with it

| You want to… | Start here |
| --- | --- |
| Integrate rendering or editing | [Go API](https://iso-topology.mintlify.site/reference/api) · [Go reference](https://pkg.go.dev/github.com/NexusFox88/iso-topology) |
| Automate a diagram pipeline | [CLI reference](https://iso-topology.mintlify.site/reference/cli) |
| Connect an agent | [MCP reference](https://iso-topology.mintlify.site/agent/MCP) · [Agent skills](skills/README.md) · [MCP listing on Glama](https://glama.ai/mcp/servers/NexusFox88/iso-topology) |
| Learn the scene format | [YAML reference](https://iso-topology.mintlify.site/reference/dsl-yaml) · [Recipes](https://iso-topology.mintlify.site/agent/RECIPES) |

## Contribute

Issues, reproducible scenes, and pull requests are welcome. Include the source,
expected result, and a screenshot when reporting a visual problem. Run
`go test ./...` before submitting code; golden SVG fixtures detect rendering changes.

[Development guide](CONTRIBUTING.md) · [Test coverage](development/testing.md#public-statement-coverage) · [Report an issue](https://github.com/NexusFox88/iso-topology/issues) · [Documentation](https://iso-topology.mintlify.site/)

Apache-2.0 · [License](LICENSE). Third-party assets and brand marks retain their applicable terms.
