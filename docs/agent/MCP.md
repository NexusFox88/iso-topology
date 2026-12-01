---
title: "Generate architecture diagrams with MCP"
description: "Connect a tool-using agent to the local diagram engine over stdio."
---

`isotopo-mcp` exposes the agent loop as Model Context Protocol tools
over stdio, so Claude Code / Claude Desktop / Cursor / any MCP client
can draw isometric diagrams without shelling out to the CLI.

New to the tool? Start with the [AI quickstart](../getting-started/00-onboarding.md). For the rationale and complete loop, see [the agent workflow](./workflow.md).

## Install

```bash
go install github.com/MarkovWangRR/iso-topology/cmd/isotopo-mcp@main
```

Core SVG generation runs locally in Go. The optional PNG snapshot tool needs an external rasterizer such as resvg. These docs track `main`; pin a tested revision for repeatable results.

## Register

**Claude Code:**

```bash
claude mcp add isotopo -- isotopo-mcp
```

**Claude Desktop / generic MCP client** — add to the client's MCP
config (e.g. `claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "isotopo": {
      "command": "isotopo-mcp"
    }
  }
}
```

(Use the absolute path from `which isotopo-mcp` if your client
doesn't inherit `$GOPATH/bin` on PATH.)

## Tools

| Tool | Arguments | Returns |
|---|---|---|
| `iso_capabilities` | — | the full machine-readable DSL inventory (shapes, primitives, style keys). Call once per session before emitting DSL. |
| `iso_validate` | `dsl` (required), `format: yaml\|d2\|json` | JSONPath-located issues with `suggest` fixes; `isError: true` when any issue is severity `error`. |
| `iso_evaluate` | `dsl` (required), `format` | layout scorecard JSON — edge crossings, node overlaps, edge-through-node tunnelling, bends, overall readability score — from three views (`readability`, `iso`, `plan`), plus a `composition` block (balance / alignment / spacing rhythm / aspect / hero dominance / accent-hue discipline, each 0–1 with located findings). Aim for 0 crossings / 0 tunnels, then raise `composition.score` by acting on its findings. |
| `iso_repair` | `dsl` (required), `format: yaml`, `compose: bool` | auto-fixes the DSL and returns the REPAIRED source: label occlusions, node overlaps, low-contrast labels; `compose: true` additionally snaps off-track parts onto neighbours' alignment tracks (bounded moves, never creates overlaps). YAML only; continue the session with the returned `dsl`. |
| `iso_render` | `dsl` (required), `format`, `output_dir` (optional) | validates first (refuses on errors), then writes `topology.svg`, `topology.html`, source copy, and per-element `nodes/<id>.{svg,yaml}`; returns the file paths. Omitting `output_dir` uses a fresh temp dir. |
| `iso_snapshot` | `dsl` (required), `format`, `output_dir` (optional) | render + rasterize to a rasterized `topology.png` (viewport == viewBox, no trim) for visual self-review — LOOK at the image before delivering. Uses resvg / ImageMagick / headless Chrome, whichever is installed. |
| `iso_preview` | `dsl` (required), `selectors` (required), `format`, `projection: \|top`, `output_dir` (optional) | crops ONE node / group / `edge:N` and returns its SVG markup, so an agent can inspect a single element up close. `projection: top` gives the flat plan view. |

## The loop, MCP-shaped

1. `iso_capabilities` → learn the DSL surface.
2. Emit YAML following the positioning rules in
   [PROMPT_TEMPLATE.md](./PROMPT_TEMPLATE.md) (or install the
   [`draw-iso-diagram` skill](https://github.com/NexusFox88/iso-topology/blob/main/skills/draw-iso-diagram/SKILL.md),
   which encodes them).
3. `iso_validate` → apply `suggest` values until `issues` is empty.
4. `iso_evaluate` → fix layout until `crossings` and `tunnels` are 0, then
   act on `composition.findings` (balance / alignment / color) to lift
   `composition.score` where it helps communicate the architecture. Scores are observations, not a publishing certificate.
5. `iso_repair` (compose: true) → inspect the returned `dsl` and diagnostics.
   Repair is conservative and may leave unresolved defects or explicit routes unchanged.
6. `iso_render` → read back `output_dir/topology.svg`.
7. `iso_snapshot` → LOOK at the PNG before delivering — visual self-review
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
