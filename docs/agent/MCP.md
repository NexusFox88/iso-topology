---
title: "Generate architecture diagrams with MCP"
description: "Generate editable architecture diagrams through local MCP tools. Connect your existing agent, keep editable projects, and inspect rendering diagnostics."
---

New configurations share usage statistics by default. Set `ISOTOPO_TELEMETRY=0` before first use or run `isotopo telemetry disable` to keep reporting off. [Privacy settings](/privacy)

Check the [tool parameter tables](/reference/mcp-tools) or [send a validation request](/reference/examples).

Connect `isotopo-mcp` to let your agent create diagrams, inspect them and continue editing saved projects. Start with the setup below, then follow the [create-and-revise example](/guides/ai-architecture-diagram-workflow).

For supported setup commands, see [agent integrations](/agent/clients). For recorded client runs, see [workflow evaluation](./evaluation.md).

New to the tool? Start with the [AI quickstart](../getting-started/00-onboarding.md). For the rationale and complete loop, see [the agent workflow](./workflow.md).

## Did the edit change anything else?

Ask your agent to open both saved projects and pass their **contents** as `before` and `after` to `iso_review`. Keep the baseline read-only. Without a rule you get a comparison. To check a specific change, also pass the contents of the approved [rule file](https://github.com/NexusFox88/iso-topology/blob/main/tools/diagram_review/rules/replica.json) as `expect`.

> Move reporting reads to the replica in a copy. Check that order writes still go to the primary. Show me the changed endpoints and any routes you couldn't check. If the copy fails, fix it and check again with the same rule.

Read `structuredContent` or its JSON text equivalent. A `violation` or `unverified` result is a completed tool call. Only `pass` meets the stated rule. Bad arguments return a tool error. The tool accepts no filesystem paths and saves no files. [Walk through the reporting change](/articles/verify-architecture-diagram-changes).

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

`isotopo setup <client>` registers supported clients or prints their import configuration; see [all integrations](/agent/clients). Automatic registration runs `doctor` first to verify local launch, MCP initialization and required tool discovery. It does not invoke a model or spend API credits. After setup, start a new chat and check that the connected tools appear in your client.

### Node / npx without global installation

```bash
claude mcp add --scope project isotopo -- npx --yes @nexusfox88/iso-topology@latest
codex mcp add isotopo -- npx --yes @nexusfox88/iso-topology@latest
# Cline CLI (VS Code extension uses its MCP settings panel)
cline mcp install isotopo -- npx --yes @nexusfox88/iso-topology@latest
```

Node 20+ and system tar are required. The first launch downloads the matching release and verifies pinned hashes; download messages go to stderr, leaving MCP stdout clean. Run the same package with `isotopo doctor` once before connecting a client with a short startup timeout.

For another local stdio client, merge this entry into its MCP configuration, preserving existing servers:

```json
{
  "mcpServers": {
    "isotopo": {
      "command": "npx",
      "args": ["--yes", "@nexusfox88/iso-topology@latest"]
    }
  }
}
```

The configuration above follows `latest`. [Download a release-pinned configuration](https://github.com/NexusFox88/iso-topology/releases/latest/download/mcp-config.json) when reproducibility is required. On Windows, use `npx.cmd` if the host cannot resolve `npx`. If the host does not inherit your shell PATH, use the absolute path to that executable. This starts a local process; it is not a remote HTTP endpoint.

The package default starts the MCP server. Use `npx --yes --package=@nexusfox88/iso-topology@latest isotopo doctor` for a health check, or replace `doctor` with `studio` to open the editor. The [release tarball](https://github.com/NexusFox88/iso-topology/releases/download/v0.36.0/iso-topology-0.36.0.tgz) and native setup remain available.

### Agent skill

```bash
npx --yes skills@latest add NexusFox88/iso-topology --skill draw-iso-diagram
```

Choose your client and installation scope in the installer. For a reproducible skill revision, install the complete `skills/draw-iso-diagram` directory from a chosen repository commit. Skill instructions can change independently of engine releases. The existing [copy/link installer](https://github.com/NexusFox88/iso-topology/blob/main/skills/README.md) remains available. The installer adds the complete skill folder, including its task references. The skill guides your agent through drawing, repository mapping, continued edits and Studio handoff. It reuses connected MCP tools or an installed CLI; if neither is available, its first-use instructions cover npm and native installation. Installing the skill itself does not install the renderer or configure MCP.

### MCPB desktop bundle

[v0.36.0 MCPB bundle](https://github.com/NexusFox88/iso-topology/releases/download/v0.36.0/iso-topology-mcp-0.36.0.mcpb) · [SHA-256](https://github.com/NexusFox88/iso-topology/releases/download/v0.36.0/mcpb-checksums.txt) · [Registry metadata](https://github.com/NexusFox88/iso-topology/releases/download/v0.36.0/server.json)

The bundle contains the same release's native stdio server for macOS, Linux and Windows on amd64/arm64. A compatible host supplies Node 18+. No Go toolchain or executable download at startup is required. Verify the bundle checksum before importing. Import the bundle through your host’s local-extension installer, then check that the tools appear in a new chat.
{/* distribution:end */}

## Register any local MCP client

Use [client setup](/agent/clients) for automatic registration, client-specific import steps, or a terminal-only workflow. The server is **local stdio**; it is not a hosted HTTP endpoint.

```bash
isotopo setup generic
```

This prints the installed executable's absolute path in a portable `mcpServers` object. Import the entry using your client's configuration editor; configuration wrappers differ across clients. The underlying transport is always stdio, the command is `isotopo-mcp`, and no arguments or environment variables are required.

Initialization supplies the agent with the create → inspect → show → revise → Studio handoff workflow. Use the client's normal approvals. File-reading access is needed to continue from saved projects; terminal access is needed to start Studio for the user. Clients without those tools can render with MCP, but need an explicit file/server handoff.

## Continue after a Studio edit

[Download three saved projects and a replay script](https://nexusfox88.github.io/iso-topology/files/4b08bcb9ce1fe942b436171a9b2e161ed6559a432ba312a25a04067c0c186c33/handoff-v1.zip). The first `iso_design` call writes `project.isotopo.json`. Open that file in [Studio](/guides/studio), move **Operator**, rename **Renderer** to **Label maker** and wait for the save.

Read the file again before the second call. Here is how a Python client can build the arguments for this fixture using the saved revision from the download.

```python
import json
from pathlib import Path

saved = json.loads(Path("studio.isotopo.json").read_text())
args = {
    "format": saved["format"],
    "dsl": saved["source"].replace("label: Submit", "label: Receive", 1),
    "previous": saved["layout_state"],
    "output_dir": "second",
}
```

Call `iso_design` with `args`. Compare `second/project.isotopo.json` with `finish.isotopo.json`. All four connections, the new position and **Label maker** should survive. Repeating the edit from `start.isotopo.json` loses both manual changes.

For a shared project, [check the saved revision in CI](/articles/verify-architecture-diagram-changes) before merging.

### Keep a custom SVG logo

Have a teammate [embed the logo in Studio](/guides/studio#add-your-own-logo).
Keep the node’s `icon` data URI intact when you update `dsl`. Pass the saved
layout as `previous`. [Open the example project](/assets/articles/queue-edit/logo.isotopo.json)
and [compare the next revision](/assets/articles/queue-edit/logo-queued.isotopo.json).
Both files include the API artwork, so another machine can redraw the diagram offline.

## Tools

| Tool | Arguments | Returns |
|---|---|---|
| `iso_motion` | Inline `project` and separate `score` string, `action`, optional `scene` and `projection` | Validate or preview a timeline, propose a hold edit, or return a named artifact. No disk access. |
| `iso_views` | Inline `project` and version 1 `views` YAML text | Check which parts, labels and original connections each audience sees before exporting a bundle. |
| `iso_network` | Physical `inventory` YAML string, optional `trace`, `failure`, `move`, `candidate` | Trace a path to the gateway, propose a port move or verify the entire candidate against a trusted ticket. Returns a cable schedule. |
| `iso_review` | Inline `before` and `after` project objects, optional `expect` | Read-only [project comparison](/reference/cli). With a trusted rule, inspect `status`, `violations`, `unverified` and the original `report`. |
| `iso_design` | `dsl` (required), `format`, `output_dir`, `purpose`, `width`, `previous`, `reflow` | SVG, source, report, layout-state and portable `project.isotopo.json` paths, plus `layout_state`. Pass the accepted state as `previous` with the next source revision to preserve placement. |
| `iso_node_appearance` | `action: list\|inspect\|build\|apply\|reset` (required); other arguments depend on the action | Lists optional presets and the recipe/assembly references, inspects saved appearances, builds an asset, or applies/resets a target node's appearance. `apply` also accepts a native `assembly` object instead of an asset or executable modeling recipe. Apply/reset return a rendered project and layout state. Use only when custom node styling is requested; reuse saved assets during ordinary edits. |
| `iso_capabilities` | `section: quickstart\|motion\|full` (optional) | Start with `quickstart`: a complete YAML example and a bounded workflow. Omitted or `full` returns the existing complete inventory (shapes, primitives, style keys). |
| `iso_validate` | `dsl` (required), `format: yaml\|d2\|json` | JSONPath-located issues with `suggest` fixes; `isError: true` when any issue is severity `error`. |
| `iso_evaluate` | `dsl` (required), `format` | layout scorecard JSON — edge crossings, node overlaps, edge-through-node tunnelling, bends, overall readability score — from three views (`readability`, `iso`, `plan`), plus a `composition` block (balance / alignment / spacing rhythm / aspect / hero dominance / accent-hue discipline, each 0–1 with located findings). Aim for 0 crossings / 0 tunnels, then raise `composition.score` by acting on its findings. |
| `iso_repair` | `dsl` (required), `format: yaml`, `compose: bool` | auto-fixes the DSL and returns the REPAIRED source: label occlusions, node overlaps, low-contrast labels; `compose: true` additionally snaps off-track parts onto neighbours' alignment tracks (bounded moves, never creates overlaps). YAML only; continue the session with the returned `dsl`. |
| `iso_render` | `dsl` (required), `format`, `output_dir` (optional) | validates first (refuses on errors), then writes `topology.svg`, `topology.html`, source copy, and per-element `nodes/<id>.{svg,yaml}`; returns the file paths. Omitting `output_dir` uses a fresh temp dir. |
| `iso_snapshot` | `dsl` (required), `format`, `output_dir` (optional) | render + rasterize to a rasterized `topology.png` (viewport == viewBox, no trim) for visual self-review — LOOK at the image before delivering. Uses resvg / ImageMagick / headless Chrome, whichever is installed. |
| `iso_preview` | `dsl` (required), `selectors` (required), `format`, `projection: \|top`, `output_dir` (optional) | crops ONE node / group / `edge:N` and returns its SVG markup, so an agent can inspect a single element up close. `projection: top` gives the flat plan view. |

## Adjust a pause without editing the diagram

Call `iso_capabilities` with `section: motion` to get a starter score, supported effects, states and input limits. Replace the example endpoints with a directed connection from the saved project.

Give the agent the project and score. Ask it to run `iso_motion` with `action: validate`, then `preview` at `at_ms: 4400`. Read the returned timeline to identify the track and step that reach the check node.

For the SQL example, send `action: edit` with `change: {"track":"query-path","step":3,"hold_ms":1500}`. Supply `project_sha256` and `motion_sha256` from validation alongside the exact same project and score. The step index is local to this track in that score revision. The edge itself binds by directed endpoints. The tool returns a proposed score and the previous and current pause durations. A missing `hold_ms` starts at zero. Editing inserts or replaces the decimal value while keeping the surrounding comments.

For a revision replay, use `iso_motion` with `action: changes`, inline saved `baseline` and `project` objects and optional `expect` rules. Omit the score and hashes for this read-only comparison. Ask for `steps.txt` to inspect the order. The `review` field preserves violations, including when the replay renders successfully.

After reviewing the change, use the returned score and hashes with `action: export`. Choose `diagram.motion.svg`, `diagram.svg`, `player.html`, `steps.txt` or `manifest.json` as `artifact`. Save `artifact.data` in your workspace. Stale hashes and ambiguous endpoints stop the request. A changed project must be validated again.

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
`tools/list`, `tools/call`; `notifications/cancelled` can discard pending `iso_review` and `iso_motion` responses. Other tools finish in submission order.
Resources and prompts are not implemented — the capability surface
is deliberately tools-only for now.

## Try a complete diagram

After registration, ask your client:

> Use isotopo to draw User → API Gateway → Database. First inspect the capabilities,
> validate the source, then render an SVG. Inspect the image and report remaining diagnostics and
> the output path.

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

`iso_design` accepts optional `reading_views: true` for dense diagrams. It keeps
the full overview and editable project, and adds same-source detail SVGs plus a
coverage index under `reading/`. Inspect `reading_coverage.complete` and any
uncovered original node IDs/connection indexes before handing off. Detail views
are supplemental output; they do not edit or simplify the architecture.
