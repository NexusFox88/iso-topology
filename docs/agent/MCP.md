---
title: "Generate architecture diagrams with MCP"
description: "Generate editable architecture diagrams through local MCP tools. Connect your existing agent, keep editable projects, and inspect rendering diagnostics."
---

[What is iso-topology? CLI, MCP and Studio](/concepts/what-is-iso-topology) · [Draw editable 2.5D cloud diagrams with an agent](/guides/agent-isometric-cloud-architecture)


For a complete example, [create and revise a service diagram with an agent](/guides/ai-architecture-diagram-workflow), then [keep manual layout edits across revisions](/guides/preserve-diagram-layout).


Use **iso-topology as an MCP architecture diagram generator** when your agent needs editable YAML and local SVG output. `isotopo-mcp` exposes nine tools over stdio for discovery, automatic design, validation, evaluation, repair, rendering and inspection. It supplies drawing tools, not an LLM or a hosted agent.

Claude Code and Codex CLI have been exercised in the [recorded workflows](./evaluation.md). Other stdio-compatible clients can use the generic configuration below; that is configuration guidance, not evidence of a tested end-to-end workflow in every client.

New to the tool? Start with the [AI quickstart](../getting-started/00-onboarding.md). For the rationale and complete loop, see [the agent workflow](./workflow.md).

## Architecture-first design

For new diagrams, use `iso_design` with `dsl` and `format`. The result includes
SVG/source/report paths, a portable `project.isotopo.json`, and `layout_state`. With the next source revision, pass
that state as `previous`; use `reflow: true` to recompose unlocked nodes.
Open the project with `isotopo studio --background <path>/project.isotopo.json` for local Studio editing. Save source/state pairs for undo and reopen. `width` is the intended display width
in pixels (default 960). Explicit author placements and styles remain constraints.

Inspect `readability`, `display`, final issues and the actual SVG. A successful
call does not certify a perfect layout. The `display` report measures transformed
font em size, not all aspects of legibility. The lower-level `iso_render` tool
remains available for directly authored rendering without design-state selection.

{/* distribution:start */}
## Install and check

Install both native executables using [Installation](/getting-started/01-install), then run:

```bash
isotopo setup --list
# No client assumption: print portable stdio MCP configuration
isotopo setup generic
```

`isotopo setup <client>` registers supported clients or prints their import configuration; see [all integrations](/agent/clients). Automatic registration runs `doctor` first to verify local launch, MCP initialization and required tool discovery. It does not invoke a model or spend API credits. Client registration alone does not prove a model successfully called the tools; inspect the connected tools in your client.

### Node / npx without a Go installation

```bash
claude mcp add --scope project isotopo -- npx --yes --package=https://github.com/NexusFox88/iso-topology/releases/download/v0.23.0/iso-topology-0.23.0.tgz isotopo-mcp
codex mcp add isotopo -- npx --yes --package=https://github.com/NexusFox88/iso-topology/releases/download/v0.23.0/iso-topology-0.23.0.tgz isotopo-mcp
```

Node 20+ and system tar are required. The first launch downloads the matching release and verifies pinned hashes; download messages go to stderr, leaving MCP stdout clean. Run the same package with `isotopo doctor` once before connecting a client with a short startup timeout.

### Agent skill

```bash
npx skills add NexusFox88/iso-topology --skill draw-iso-diagram
```

Choose your client and installation scope in the installer. To pin the skill to this release, download its source at tag `v0.23.0` and install the `skills/draw-iso-diagram` directory. The existing [copy/link installer](https://github.com/NexusFox88/iso-topology/blob/main/skills/README.md) remains available. A skill supplies instructions; it does not install the renderer or configure MCP.

### MCPB desktop bundle

[v0.23.0 MCPB bundle](https://github.com/NexusFox88/iso-topology/releases/download/v0.23.0/iso-topology-mcp-0.23.0.mcpb) · [SHA-256](https://github.com/NexusFox88/iso-topology/releases/download/v0.23.0/mcpb-checksums.txt) · [Registry metadata](https://github.com/NexusFox88/iso-topology/releases/download/v0.23.0/server.json)

The bundle contains the same release's native stdio server for macOS, Linux and Windows on amd64/arm64. A compatible host supplies Node 18+. No Go toolchain or executable download at startup is required. Verify the bundle checksum before importing. The release pipeline verifies the unpacked manifest command and publishes matching Registry metadata; this does not certify installation in every desktop host or inclusion in its curated directory.
{/* distribution:end */}

## Register any local MCP client

Use [client setup](/agent/clients) for automatic registration, client-specific import steps, or a terminal-only workflow. The server is **local stdio**; it is not a hosted HTTP endpoint.

```bash
isotopo setup generic
```

This prints the installed executable's absolute path in a portable `mcpServers` object. Import the entry using your client's configuration editor; configuration wrappers differ across clients. The underlying transport is always stdio, the command is `isotopo-mcp`, and no arguments or environment variables are required.

Initialization supplies the agent with the create → inspect → show → revise → Studio handoff workflow. Use the client's normal approvals. File-reading access is needed to continue from saved projects; terminal access is needed to start Studio for the user. Clients without those tools can render with MCP, but need an explicit file/server handoff.

## Tools

| Tool | Arguments | Returns |
|---|---|---|
| `iso_capabilities` | `section: quickstart\|full` (optional) | Start with `quickstart`: a complete YAML example and a bounded workflow. Omitted or `full` returns the existing complete inventory (shapes, primitives, style keys). |
| `iso_validate` | `dsl` (required), `format: yaml\|d2\|json` | JSONPath-located issues with `suggest` fixes; `isError: true` when any issue is severity `error`. |
| `iso_evaluate` | `dsl` (required), `format` | layout scorecard JSON — edge crossings, node overlaps, edge-through-node tunnelling, bends, overall readability score — from three views (`readability`, `iso`, `plan`), plus a `composition` block (balance / alignment / spacing rhythm / aspect / hero dominance / accent-hue discipline, each 0–1 with located findings). Aim for 0 crossings / 0 tunnels, then raise `composition.score` by acting on its findings. |
| `iso_repair` | `dsl` (required), `format: yaml`, `compose: bool` | auto-fixes the DSL and returns the REPAIRED source: label occlusions, node overlaps, low-contrast labels; `compose: true` additionally snaps off-track parts onto neighbours' alignment tracks (bounded moves, never creates overlaps). YAML only; continue the session with the returned `dsl`. |
| `iso_render` | `dsl` (required), `format`, `output_dir` (optional) | validates first (refuses on errors), then writes `topology.svg`, `topology.html`, source copy, and per-element `nodes/<id>.{svg,yaml}`; returns the file paths. Omitting `output_dir` uses a fresh temp dir. |
| `iso_snapshot` | `dsl` (required), `format`, `output_dir` (optional) | render + rasterize to a rasterized `topology.png` (viewport == viewBox, no trim) for visual self-review — LOOK at the image before delivering. Uses resvg / ImageMagick / headless Chrome, whichever is installed. |
| `iso_preview` | `dsl` (required), `selectors` (required), `format`, `projection: \|top`, `output_dir` (optional) | crops ONE node / group / `edge:N` and returns its SVG markup, so an agent can inspect a single element up close. `projection: top` gives the flat plan view. |

## The loop, MCP-shaped

1. `iso_capabilities` with `section: quickstart` → start from the executable example. Request `section: full` only when additional vocabulary is needed.
2. Emit YAML following the positioning rules in
   [PROMPT_TEMPLATE.md](./PROMPT_TEMPLATE.md) (or install the
   [`draw-iso-diagram` skill](https://github.com/NexusFox88/iso-topology/blob/main/skills/draw-iso-diagram/SKILL.md),
   which encodes them).
3. `iso_validate` → correct errors. Warnings do not block SVG rendering.
4. `iso_evaluate` → inspect crossings and tunnels, then
   act on `composition.findings` (balance / alignment / color) to lift
   `composition.score` where it helps communicate the architecture. Scores are observations, not a publishing certificate.
5. `iso_repair` (compose: true) → inspect the returned `dsl` and diagnostics.
   Repair is conservative and may leave unresolved defects or explicit routes unchanged.
6. After at most two focused correction attempts, `iso_render` → read back `output_dir/topology.svg` and report unresolved diagnostics. Preserve requested nodes, edges, IDs, comments and the latest disk edits.
7. `iso_snapshot` (optional, requires a rasterizer) → LOOK at the PNG if generated — visual self-review
   catches what numbers cannot.
8. `iso_preview` (optional) → crop a single node or edge to inspect it
   close up without re-reading the whole scene.

## Protocol notes

Minimal, dependency-free implementation: JSON-RPC 2.0 over
newline-delimited stdio per the MCP spec. Supported methods:
`initialize` (echoes the client's `protocolVersion`), `ping`,
`tools/list`, `tools/call`; notifications are accepted and ignored.
Resources and prompts are not implemented — the capability surface
is deliberately tools-only for now.

## Try a complete diagram

After registration, ask your client:

> Use isotopo to draw User → API Gateway → Database. First inspect the capabilities,
> validate the source, then render an SVG. Report any remaining diagnostics and
> the output path. Do not assume a successful render means the diagram is defect-free.

The client can submit this exact payload to `iso_validate`, then `iso_render`:

```json
{
  "format": "d2",
  "dsl": "user: User { shape: person }\napi: API Gateway\ndb: Database { shape: cylinder }\nuser -> api: HTTPS\napi -> db: query\n"
}
```

These are tool arguments, not a shell command or a client transcript. Render
returns file paths on the machine running `isotopo-mcp`. Inspect the SVG or HTML
preview there. Use `iso_snapshot` only when a supported rasterizer is installed.

For a larger starting point, provide the complete YAML from the
[ClickHouse example](../examples/clickhouse-architecture.md) or
[LangChain example](../examples/langchain-agent-architecture.md). Keep the original
source, inspect each repair, and use the returned source for subsequent calls.

If the server cannot be found, configure its absolute executable path. If a
command or field is missing, check whether the installed tag differs from the
`main` version of these docs. See [features and limits](../concepts/features-and-limits.md).
