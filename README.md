<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/wordmark-dark.svg">
    <img src="docs/assets/wordmark-light.svg" alt="iso-topology" width="240" height="50">
  </picture>
</div>

<h1 align="center">Describe your architecture.<br>Let your agent draw it.</h1>

<p align="center">Give your coding agent one prompt to install and draw.<br>Keep iterating in chat, or fine-tune in Studio.</p>

<p align="center">
  <a href="#let-your-agent-install-and-draw"><strong>Get the install-and-draw prompt</strong></a> ·
  <a href="https://iso-topology.mintlify.site/quickstart#first-time-install-iso-topology">Install manually</a> ·
  <a href="https://iso-topology.mintlify.site/gallery">Explore examples</a> ·
  <a href="README.zh-CN.md">简体中文</a>
</p>

[![ClickHouse analytics architecture, rendered from editable YAML](docs/assets/clickhouse-hub.svg)](samples/topology/clickhouse-hub/input.yaml)

<p align="center"><sub>ClickHouse analytics · Rendered by iso-topology · <a href="samples/topology/clickhouse-hub/input.yaml">Complete source</a></sub></p>

**iso-topology is an open-source architecture-diagram tool for your existing coding agent.** The agent installs the tool, creates the source, and renders the result. You describe the system, see a diagram, and keep refining it. Editable projects and SVG stay beside your code.

## Let your agent install and draw

In a local project or diagram folder, send this request in **your agent’s chat**. It needs access to local commands and files. Replace the architecture description with your own.

```text
Install iso-topology on this computer and use it to draw a document
Q&A system: import documents, chunk and index them; retrieve relevant
content for a user's question and produce an answer with citations.
Official installation guide:
https://iso-topology.mintlify.site/getting-started/01-install
Complete the installation checks, draw and inspect the result, and
save the image and editable project in this folder. Give me an image
link I can open. Do not stop at installation instructions or source code.
```

**Expect an image link you can open, plus an editable project.** You do not need to configure MCP or write YAML first; the agent can use the CLI directly. Use your existing agent’s model account and its normal local-tool approvals. The example components are drawing subjects, not services you need to deploy.

[Complete quickstart](https://iso-topology.mintlify.site/quickstart) · [Prefer to install it yourself?](https://iso-topology.mintlify.site/quickstart#first-time-install-iso-topology)

## Keep refining the same project

Continue in the same chat:

> Add an answer cache and show where cache hits bypass retrieval. Keep the existing components and update the saved diagram.

For a hands-on adjustment:

> Open this diagram in local Studio so I can adjust it myself.

Open the local link your agent returns. Drag nodes, edit names, or adjust connections. Wait for **Auto-saved to file**, then return to your agent:

> Read the project saved by Studio again. Keep my name and position changes, then add an observability component and update the image.

[Watch the 65-second source handoff](https://iso-topology.mintlify.site/guides/edit-ai-generated-diagrams) — actual agent runs and browser captures, with all four source stages to download.

## Install and connect manually

Prefer to run the commands yourself? Follow **[manual installation and setup](https://iso-topology.mintlify.site/quickstart#first-time-install-iso-topology)**: run the macOS / Linux or Windows installer, then connect your existing agent. Native installation needs no Go toolchain.

- **Keep your client:** Codex, Claude Code, Cursor, Gemini CLI and more have setup instructions. A generic local MCP configuration and a CLI path cover other agents. [All integrations](https://iso-topology.mintlify.site/agent/clients).
- **Choose another installation method:** [Native archives, version-pinned npx package, and Go installation](https://iso-topology.mintlify.site/getting-started/01-install).
- **Use Studio on its own:** after installation, run `isotopo studio`. It creates a starter only when `architecture.yaml` is absent and preserves existing files.

## Or start with five lines

Save as `scene.d2`:

```d2
user: User { shape: person }
api: API Gateway
db: Database { shape: cylinder }
user -> api: HTTPS
api -> db: query
```

After installing the CLI through the manual route above:

```bash
isotopo render scene.d2 ./out
isotopo serve scene.d2
```

Open `out/topology.svg` for the result, or the local URL printed by `serve` to
edit the source and preview changes. D2 is a concise starting point; choose YAML
for the full visual-editing and repair workflow.

The README and docs follow `main`; `@latest` selects the newest tag and may lag.
Pin a tested revision for repeatable builds. [Installation and PATH help](https://iso-topology.mintlify.site/getting-started/01-install).

## The last mile, in Studio

```bash
isotopo serve diagrams/architecture/input.yaml
```

![Studio with a diagram, editable source, and local save status](docs/assets/studio.png)

Move nodes, edit labels and styles, adjust connections, and compare isometric
and top-down views. The source remains the document you take back to your agent.

**Local edits auto-save.** Studio saves parseable, nonempty changes to the bound
file. Keep a Git checkpoint before experimenting, and render again to refresh an
existing export. Ask your agent to reread the saved file before its next edit.

[Studio guide](https://iso-topology.mintlify.site/guides/studio) ·
[Source and save behavior](https://iso-topology.mintlify.site/concepts/source-and-layout)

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

Compose with shapes, groups, relative placement, and automatic layouts. Style with
themes, semantic roles, icons, per-face fills, and explicit connector routes.
Switch to a top-down projection when a dense diagram needs a clearer view.

[Browse the gallery](https://iso-topology.mintlify.site/gallery) ·
[Choose a format](https://iso-topology.mintlify.site/guides/choose-format) ·
[Features and limits](https://iso-topology.mintlify.site/concepts/features-and-limits)

SVG rendering runs locally without a browser. PNG snapshots and PDF conversion
need external tools. Diagnostics help improve a drawing; they do not certify the
system's architecture. Inspect the result before publishing.

## Build with it

| You want to… | Start here |
| --- | --- |
| Integrate rendering or editing | [Go API](https://iso-topology.mintlify.site/reference/api) · [Go reference](https://pkg.go.dev/github.com/NexusFox88/iso-topology) |
| Automate a diagram pipeline | [CLI reference](https://iso-topology.mintlify.site/reference/cli) |
| Connect an agent | [MCP reference](https://iso-topology.mintlify.site/agent/MCP) · [Agent skills](skills/README.md) |
| Learn the scene format | [YAML reference](https://iso-topology.mintlify.site/reference/dsl-yaml) · [Recipes](https://iso-topology.mintlify.site/agent/RECIPES) |

## Contribute

Issues, reproducible scenes, and pull requests are welcome. Include the source,
expected result, and a screenshot when reporting a visual problem. Run
`go test ./...` before submitting code; golden SVG fixtures detect rendering changes.

[Development guide](CONTRIBUTING.md) · [Report an issue](https://github.com/NexusFox88/iso-topology/issues) · [Documentation](https://iso-topology.mintlify.site/)

Apache-2.0 · [License](LICENSE). Third-party assets and brand marks retain their applicable terms.
