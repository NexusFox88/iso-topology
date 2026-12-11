---
title: "An agent can discover, repair, and inspect its diagram"
sidebarTitle: "Agent workflow"
description: "A concrete agent workflow with MCP tools, structured feedback, source continuity, and visual verification."
---

iso-topology gives an agent the information needed for its **next action**: supported fields before writing, located diagnostics after validation, revised YAML after repair, and visual artifacts before delivery.

For code-derived diagrams, start with the [repository evidence workflow](../guides/architecture-diagrams-from-code.md). For client and model boundaries, read [local rendering and data](../guides/local-rendering-and-data.md).

## Start a new diagram with measured design

1. Translate the requested architecture into stable IDs, component types and every
   stated relationship. Keep source comments and user edits. Do not infer extra
   services just to improve composition.
2. Call `iso_design` with `purpose: "overview"`, `"explanation"` or `"deployment"`
   and an explicit artifact directory. Omit geometry for automatic content sizing.
   Use structured rows/tables only on supported box-family shapes.
3. Read `defects`, `content_fits[].composition`, `display` and `readability` from
   the response/report. Inspect the actual SVG or a rasterized image. A zero exit
   status is not visual approval; estimated fonts still require visual review.
4. For a layout concern, try one `reflow: true` at the same intended display width.
   A second attempt needs a specific diagnosed source constraint to change;
   repeating identical requests is not a search strategy. Accept only a result without new per-object
   content loss, body overlap or routing failure. Do not shorten or delete facts
   to clear diagnostics. Preserve the previous accepted project if no candidate
   improves it, and report the specific remaining issue.
5. Deliver `project.isotopo.json`, SVG and unchanged source. On the next user edit,
   read the latest saved project, keep IDs, and submit its state as `previous`.
   Add the requested cache/service or change the actual `content.header` when a
   structured heading is used. Recheck the changed area and unaffected regions.

This is an engine/tool workflow; the browser does not call a language model.
Natural-language interpretation belongs to the connected Agent. Purpose sets a
reading budget, not permission to summarize away nodes or edges.

## The complete loop

```mermaid
flowchart LR
  A[Discover capabilities] --> B[Author YAML]
  B --> C[Validate and evaluate]
  C --> D[Repair supported defects]
  D --> E[Use returned DSL]
  E --> F[Render and inspect]
  F -->|Needs revision| B
  F --> G[Deliver SVG and source]
```

| Stage | MCP tool | Useful feedback |
| --- | --- | --- |
| Design and continue | `iso_design` | Drawing, current source, layout state and project for the next revision. |
| Customize a node | `iso_node_appearance` | Discover and edit supported node appearance fields. |
| Discover | `iso_capabilities` | Shapes, primitives, fields, enums and themes from the engine. |
| Check | `iso_validate` | Issue severity, source path and suggestions where available. |
| Assess | `iso_evaluate` | Layout and composition observations to guide the next edit. |
| Revise | `iso_repair` | Repaired YAML, change status and fixes; inspect before accepting. |
| Render | `iso_render` | File paths for SVG, HTML preview and source copy. |
| See | `iso_snapshot` | PNG path for visual review; requires a rasterizer. |
| Focus | `iso_preview` | A selected node, group or edge as SVG. |

## Why this works well for agents

**A discoverable contract.** Query the running binary instead of guessing field names from an old example. The generated schema supports validation in other tools.

**Actionable feedback.** An issue can locate a field such as `nodes.scene.parts[2].shape` and suggest `cylinder`. Layout feedback describes geometric problems; the agent can revise a specific object.

**An editable result.** Source repair returns YAML that can become the next input. The text is suitable for review and version control. Keep IDs stable across iterations.

**A visual check.** A score cannot prove that a person will understand a diagram. Open the PNG, or use a local SVG viewer. Preview a crowded edge without repeatedly examining the entire scene.

**A local, reusable engine.** CLI, MCP and the Go library expose the drawing pipeline. The engine does not require an account. AI-client hosting and data handling are separate.

## The same loop from a terminal

Save the [starter YAML](../assets/first-diagram.yaml) as `input.yaml`, then run each stage and inspect its result:

```bash
isotopo capabilities --section quickstart
isotopo validate input.yaml
isotopo evaluate input.yaml
isotopo repair input.yaml --compose --write
isotopo render --report input.yaml ./out
isotopo snapshot input.yaml ./out
isotopo preview input.yaml ./detail.svg api
```

On CLI 0.23.8 and later, `capabilities --section quickstart` returns a complete valid starter document and the bounded workflow. `capabilities` without a section retains the full inventory. The agent authors the document; users can start by describing their system.

`repair --write` changes the source; keep a baseline first. `validate` returns 0 for clean, 2 for warnings, and 3 for errors. Render warnings do not necessarily produce a nonzero exit code. Treat each command's contract separately.

Watch the [65-second source handoff demonstration](../guides/edit-ai-generated-diagrams.mdx) and download all four source stages to reproduce an editor-to-agent continuation.

For architecture-first generation and stable placement, follow the [complete create-and-revise example](../guides/ai-architecture-diagram-workflow.md). It uses `iso_design` and carries `layout_state` into the next call. For manual edits, [handoff the saved project](../guides/preserve-diagram-layout.md). The source-only workflow below does not carry generated layout history.

## A reliable handoff

Return the editable source path, SVG path, and a brief account of what was checked. Include remaining warnings. When snapshot generation is unavailable, say so and keep the SVG available for human inspection.

### Continue after a human edit

Choose one authoring file, such as `diagrams/first-architecture/input.yaml`.
`topology.yaml` is an output copy, so keep the authoring path explicit in each handoff.

1. Let the human finish editing in Studio and confirm the saved file contains the change.
2. Read the authoring file from disk before the next tool call; do not reuse stale DSL from conversation history.
3. Validate and render the latest source, then inspect the exported SVG before returning it.

For example, if a human renames `API Gateway` to `Public API`, the next agent edit
should preserve that label while adding a cache. Saving in Studio updates the
source, while publishing the updated SVG requires another render.

Use the same engine revision, source and resources for reproducible output. External images, fonts, renderer revisions and PNG backends can affect results. Repair is bounded and preserves some explicit routing intent; it is not a global layout guarantee.

[Connect your first agent](../getting-started/00-onboarding.md) · [MCP arguments](./MCP.md) · [CLI contracts](../reference/cli.md)
