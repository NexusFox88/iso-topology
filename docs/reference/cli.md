---
title: "CLI reference"
description: "Commands, flags, output files, and exit codes for isotopo."
---

[Run the first example](/reference/examples) or find an option in the [CLI parameter index](/reference/options).

iso-topology has two faces: a CLI (`isotopo`) and a Go library
([NexusFox88/iso-topology](https://github.com/NexusFox88/iso-topology)). Both expose the same
rendering pipeline.

## CLI

Use `isotopo doctor` to check your installation, `isotopo version` to identify the build and `isotopo setup --list` to see client configurations. For a local editor, start `isotopo studio --blank new.yaml`.

| Command | Purpose |
|---|---|
| `setup CLIENT --print` | Inspect the proposed client settings before applying them. |
| `cloud official` · `cloud search QUERY` · `cloud template NAME` | Discover service icons and starting diagrams. |
| `cloud index` · `cloud check` · `cloud diff` · `cloud install` | Build, inspect, compare and install icon packs. |
| `cloud audit` · `cloud extract` · `cloud insert` | Check service references or reuse groups across diagrams. |
| `appearance list` · `appearance build` · `appearance apply` | Choose, create or replace a node appearance. |
| `bridge < request.json` | Pass a JSON request on standard input. |

### `isotopo design` — architecture-first drawing and stable edits

```bash
isotopo design [--state layout-state.json] [--purpose overview|explanation|deployment] [--width 960] [--readable] [--reflow] <input> <output-dir>
isotopo design --deliver [--expect-graph FILE] [--review-title TEXT [--review-summary TEXT]] <project.isotopo.json> <output-dir>
```

Use `--readable` on an automatic isometric scene to size labels and route connections for your target width. To [share an offline review](/guides/share-a-diagram), run `--deliver` on the saved project. Open `current.json` for the checked revision. The export includes `read.html` and adds a separate `review.svg` when you supply a title.

Supply nodes and relationships in YAML, JSON or D2. The design workflow measures
content, evaluates a bounded set of layouts after routing, and applies the
`technical-v1` presentation when no theme is supplied. Explicit themes, dimensions,
placements, layout rules, ports and waypoints remain authoritative.

The output contains `topology.svg`, an unchanged `source.yaml` (or `.json` / `.d2`),
`layout-state.json`, `report.json`, and `project.isotopo.json`. It does not rewrite the input. Unlike
`render`, it does not produce node fragments or an HTML editor.

```bash
isotopo design architecture.yaml out
# Edit architecture.yaml, retaining stable IDs, then reuse the accepted state:
isotopo design --state out/layout-state.json architecture.yaml next
# Deliberately recompose unlocked nodes:
isotopo design --state next/layout-state.json --reflow architecture.yaml reflowed
```

The portable project contains the original source and its accepted layout state:

```bash
isotopo serve out/project.isotopo.json
isotopo design out/project.isotopo.json reopened
```

Studio opens browser-downloaded `.isotopo.json` files too. In project mode,
node drags update layout state, undo/redo restores both source and state, and
Save now/autosave atomically writes the pair. New nodes continue using automatic
layout. **Recompose** reorganizes unlocked nodes. Source export contains only
the architecture; **Project** export retains the layout as well.

Save the source and state together for undo or reopening. State version 1 records
parent-local world positions and dimensions, keyed by escaped stable ID paths,
plus optional `purpose`, `display_width` and the selected `presentation`. Older
version-1 files remain valid. Keep the returned state intact: the engine retains
its accepted word-sizing policy on reopen and stable edits; reflow can reconsider it.
A position's `locked: true` survives reflow; explicit newly authored coordinates
take precedence. Locks do not freeze dimensions or a parent group's position.
Duplicate or missing part IDs, unknown state versions and invalid geometry fail
with an error. Stale state entries for deleted parts disappear on the next save.

Choose `--purpose` for the intended reader.

| Purpose | Default width | Use for |
|---|---|---|
| `overview` | 960 px | A system overview (default) |
| `explanation` | 1280 px | Walking through one path |
| `deployment` | 1600 px | More room for routing and deployment details |

Purpose and width
are retained in project state. Changing purpose selects its default width unless
an explicit `--width` overrides it. `--width` accepts 160–10000 pixels.
A purpose change does not discard stable positions or imply `--reflow`.
`report.json` includes `display`: font em after submitted SVG transforms and
viewport scaling, the smallest lines, and a recommended width against a 12px
compressed-em design target. This measures size, not glyph ink, contrast, clipping
or font fallback. Partial observations remain explicitly partial.

Exit 0 means artifacts were generated, not that every visual issue is solved.
Inspect the report and actual SVG. Bounded search may leave defects in crowded,
constrained or complex graphs. Exit 1 means parsing, validation, state or I/O failed.
The Go entry point is `DesignScene(doc, DesignOptions{Previous: &state})`; the MCP
tool is `iso_design` with the previous `layout_state` passed as `previous`.
The [locally built browser editor](/guides/local-browser-build) uses the same engine and exports a Project JSON containing
source and layout state; opening that file restores its composition.

### `isotopo review` — compare two saved projects

Run this when someone hands back an edited diagram. Keep both original files.
The command reads each project, replays its saved layout in memory and writes
a report to stdout. It leaves both files untouched.

```sh
isotopo review before.isotopo.json after.isotopo.json
isotopo review before.isotopo.json after.isotopo.json --json > review.json
```

Use version 1 projects with a single composite scene and stable part IDs.
If your installed CLI lacks `review`, run `go build -o ./isotopo ./cmd/isotopo`
from a checkout of main and use `./isotopo`.

| JSON field | What to check |
| --- | --- |
| `nodes` | Added or removed ID paths, changed fields and moves in saved parent-local XYZ coordinates. Explicit source placement can mask a saved move in the picture. |
| `connections` | Added and removed directed connections, preserved count and changed fields. A new port replaces a connection. A label change keeps its identity. |
| `routes` | Path changes on preserved connections, unchanged count and unverified matches. New connections have no baseline. |
| `project_fields` | Changed settings such as the theme, canvas or layout history. |
| `before` and `after` | Diagnostics for each replay. An existing warning can remain even with an empty diff. |

Empty change lists are omitted. Use `routes.changed` to find a detour.
`length` measures the pre-clip XY track in diagram units. Curves use sampled
length and have zero elbow bends. `world_changed` compares those tracks.
`drawing_changed` compares the submitted stroke after clipping and removes
the viewport offset. The same length can describe two different paths.

Review `routes.unverified` before accepting an edit. This includes ambiguous
parallel connections and missing geometry, including top-down views without
isometric tracks. A different design purpose or display width also marks
the routes unverified. Use the same settings for both projects.
The [queue walkthrough](/articles/edit-architecture-diagrams-with-ai) includes
a reproducible detour.

Exit 0 means the comparison ran, even if a route changed or needs inspection.
Invalid arguments, unreadable files and unsupported projects exit 2.

### `isotopo import jaeger` for offline trace reviews

Use Node.js 22 or newer. List requests in file order, then export one to a new directory. See [Share a Jaeger trace](/integrations/jaeger) for file formats and privacy checks.

```bash
isotopo import jaeger trace.json --list
isotopo import jaeger trace.json --trace 1 --out review
```

### `isotopo network` for rack and cable inventories

Start with [two 42U cabinets](/guides/switch-shutdown) or the [complete source](https://github.com/NexusFox88/iso-topology/blob/main/network/testdata/office.yaml). Give the file a `.network.yaml` suffix to open the network editor with `isotopo studio`.

```sh
isotopo network schedule current.network.yaml
isotopo network trace current.network.yaml C03
isotopo network impact current.network.yaml device:access_a
isotopo network move current.network.yaml C17 access_a:A08 access_b:B08 > candidate.yaml
isotopo network verify current.network.yaml candidate.yaml C17 access_a:A08 access_b:B08
isotopo network render current.network.yaml handoff --focus C17 --failure device:access_a
```

- Inventory version 1 uses `racks`, `devices`, `cables` and a switch or router ID as `root`. Each device has a unique ID, name, kind, rack ID, bottom U, height and named ports. Panels pair every port exactly once. Cable ends use `device:port`. A port accepts one cable.
- `schedule` prints CSV. `trace` follows a cable through explicit panel pairs. `impact` accepts one `device:`, `rack:`, `cable:` or `domain:` failure. A device with a surviving path can still lose redundancy if another cable now becomes a single point of failure.
- `move` writes the updated inventory to stdout. Keep the original file. `verify` compares every parsed field against one approved move and returns a nonzero status on a mismatch.
- `render` writes an offline viewer and matching drawings to a new directory. Add `--move C17 access_a:A08 access_b:B08` for a staged move. Add `--check` to verify the exact output set.

### `isotopo drift` for resource identities

```sh
isotopo drift proposed.isotopo.json bindings.yaml --kubernetes cluster.yaml --terraform values.json
```

Use either or both inputs with [version 1 bindings](/guides/add-cache-without-reflow). Bind resource IDs to existing part IDs or put a written reason under `ignore`. The report counts matches, ignored IDs and skipped objects. Exit codes are 0 for a match, 1 for drift and 2 for invalid input.

Kubernetes inputs are rendered documents or a v1 List. Supported kinds are Service, Deployment, StatefulSet, DaemonSet, Ingress, Job and CronJob. Omitted namespaces use `default`. Terraform inputs are `terraform show -json` format 1.x. The checker follows managed resource addresses through child modules. No resource values appear in the report. These checks do not validate traffic, security settings or live state.

### Audience-specific exports

Add `--views views.yaml` to `isotopo bundle`. The [checkout exercise](/guides/keep-diagram-views-consistent) shows five views. A version 1 specification holds up to twelve named views with projections, selected parts, collapsed siblings, labels, positions or styles. Inspect the manifest for the relationship between visible and original edges.

### `isotopo bundle` — deliver both projections

```bash
isotopo bundle project.isotopo.json out
isotopo bundle project.isotopo.json out --check
```

Choose a new or empty directory. The bundle contains the saved project, `iso.svg`, `top.svg`, a reading guide and `manifest.json` with hashes, tool version, directed endpoints and diagnostics for each projection. `--check` regenerates the expected files from your trusted input and compares their bytes. Repeat the export options on the same version and platform, including the rasterizer if applicable.

| Option | Result |
| --- | --- |
| `--png` | Add a PNG of each full view. Install resvg first. |
| `--from edge --to lane2` | Add two highlighted SVGs for a unique directed path. Use node IDs. |
| `--edges 1,4` | Select an ordered sequence of zero-based connection numbers in this exact revision. Check the ports in the manifest after editing. |
| `--note "Check the second register"` | Include a short handoff note. |

[Try this with the store project](/guides/keep-diagram-views-consistent). A project may contain sensitive comments or embedded artwork. Review the source and note before distributing a bundle.

### `isotopo verify` — check an approved change

Give the command two version 1 projects and a separate JSON rule. From a repository checkout, build the local CLI and check the switch migration.

```sh
go build -o ./isotopo ./cmd/isotopo
./isotopo verify docs/assets/solutions/store-current.isotopo.json docs/assets/solutions/store-pilot.isotopo.json --expect tools/diagram_review/rules/store.json --json
```

The [store rule](https://github.com/NexusFox88/iso-topology/blob/main/tools/diagram_review/rules/store.json) replaces exactly one directed connection. Its ports matter. Repeated entries count separately. Omitted change lists must stay empty. A minimal `{"version":1}` asks for no changes.

| Rule | Meaning |
| --- | --- |
| `nodes.add` and `nodes.remove` | Arrays of stable node ID paths. For nested nodes, use the escaped paths shown by `review`. Check the returned `added_nodes` details separately. A new ID alone cannot establish a component's intended behavior. |
| `nodes.labels` | Map an existing ID path to its new label, for example `{"check":"Compile"}`. A different value or an omitted rename fails. |
| `connections.add` and `connections.remove` | Each item has `from` and `to` exactly as shown by `review`. Changing ports removes one connection and adds another. |
| `preserve.positions` | Defaults to true. Set false to allow coordinate changes. Locks, styles and project settings are still checked. |
| `preserve.routes` | Defaults to true. Set false to allow rerouting. Ambiguous parallel edges still lack a unique match for their attributes. |

Exit **0** means `pass`. Exit **1** means `violation`, even if some paths also lack evidence. Exit **2** means `unverified` or an input error. For a completed check, `--json` includes `status`, `violations`, `unverified` and the original `report`. A malformed file or rule produces an error on stderr. Existing clearance warnings remain in the report. Review the drawing before accepting it.

Keep the rule and baseline on the trusted branch. The [reporting example](/articles/verify-architecture-diagram-changes) shows the difference between reviewing an edit and approving it.

### `isotopo render` — produce SVG + embed assets

```
isotopo render [--layout dagre|elk] [--projection iso|top] [--readable] [--theme <name>] [--no-repair] [--report] <input> <output-dir>
```

| Argument | Meaning |
|---|---|
| `--layout dagre` | default; natural-bend polyline edges |
| `--layout elk` | orthogonal right-angle edges with obstacle avoidance |
| `--projection iso` | default; 2.5D isometric view |
| `--projection top` | flat top-down **plan view** — footprints + orthogonal edges, height dropped (good for reading the layout/flow). Overrides `canvas.projection`. |
| `--readable` | use upright screen labels, contrast chips, and a padding floor where the document has not supplied its own settings |
| `--theme <name>` | apply a built-in design system; inspect available names under `themes` in `isotopo capabilities` |
| `--no-repair` | skip the automatic projection-repair pass |
| `--report` | write the repair report to `report.json` in the output directory |
| `<input>` | path to `.yaml`, `.json`, or `.d2` (or `-` for stdin) |
| `<output-dir>` | directory to write `topology.{svg,html,…}` and `nodes/<id>.{svg,html,yaml}` |

The `--layout` flag is consulted only for `.d2` input (YAML/JSON
use their own container layout and placement declarations). The projection can also be set per-document
with `canvas.projection` (see [DSL/YAML](./dsl-yaml.md)). Output structure
is documented in [OUTPUTS.md](../reference/output-layout.md).

`render` runs the full validator first (issues go to stderr) and returns
command-specific exit codes, so an agent can gate on `render`
alone without a separate `validate` step:

| Exit code | Meaning |
|---|---|
| 0 | rendered a non-empty scene with no validation errors (warnings may have printed) |
| 3 | validation **errors** were present, **or** the document produced no scene (empty `topology.svg`) |
| 1 | I/O or parse failure (message on stderr) |

Warnings alone do **not** fail the render. On a code-3 result the
(partial or empty) output is still written for inspection — it is simply
no longer reported as success.

Examples:

```bash
# .d2 with dagre auto-layout
isotopo render scene.d2 ./out

# .d2 with ELK orthogonal routing
isotopo render --layout elk scene.d2 ./out-elk

# YAML composite
isotopo render scene.yaml ./out

# Stream a generated DSL through stdin
gen-dsl | isotopo render - ./out
```

### `isotopo capabilities` — discover supported features

```
isotopo capabilities
```

Emits a JSON document describing the live feature contract, including:

| Key | Contents |
|---|---|
| `version` | capability contract version (not the CLI release version) |
| `workflows` | high-level CLI/MCP/Go entry points, design profile and state version |
| `inputs` | accepted file extensions and what they mean |
| `layouts` | layout engines for `.d2` |
| `shapes` | every shape name and its aliases |
| `primitives` | composition primitives (group, stack, annotation, …) with one-line syntax |
| `style_keys` | every field inside `palette` / `stroke` / `text` / `effects` |
| `themes` | available built-in design systems |
| `enums` | accepted values for fields with a closed vocabulary |

Designed for agents to read once at startup so they can generate
valid DSL without consulting source code. Example:

```bash
isotopo capabilities | jq '.shapes[].iso_name'
# "circle", "cloud", "composite", "cylinder", "group", …

isotopo capabilities | jq '.primitives[] | {name, syntax}'
```

### `isotopo validate` — structural check before render

```
isotopo validate <input>
```

Parses the input and runs structural validation: unknown shape names,
annotation anchors that don't resolve, connector references to
missing parts, unknown canvas grid modes, etc.

It also runs geometry/quality lints, including a **plan-view footprint
collision** check: after solving layout, every node and group is projected to
its top-down (x, y, w, d) footprint, and any two that **touch, cross, or cover**
one another are warned — except a child sitting inside its own group (legitimate
containment) and stack replicas. This catches `place`/`offset` values that make
boxes or group slabs collide in the flat plan view, which the 3-D cross-container
lint (it requires height overlap too) and the same-container sibling check (it
ignores mere touching) would miss.

Two more geometry lints:
- **label occlusion** — warns when a node sits over a group label or `iso_text`
  title in the rendered view. The renderer silently lifts an occluded group label
  on top, so this surfaces the defect as feedback instead of swallowing it.
- **container fit** — warns when a child's effective footprint exceeds 90% of a
  **fixed-size** group/boundary on either axis (it bursts the slab). Auto-sized
  containers grow to wrap their children, so they're exempt. Effective dims honour
  per-shape render floors (e.g. a cloud is measured at its drawn 200×140), so a
  cloud crammed into a small fixed group is caught.
- **rounded side band** — warns when a solid `palette.right` that is clearly
  different from `palette.left` is set on a **rounded** part (cornerRadius ≥ 6,
  including the default-rounded group slab). The rounded renderer collapses the
  two side walls into one band driven by top + left and never reads the solid
  right, so that colour is silently dropped. Normal same-hue iso shading is below
  the distance threshold and stays quiet; set `cornerRadius: 0` for distinct
  left/right faces.

Emits JSON of issues:

```json
{
  "issues": [
    {
      "severity": "error",
      "path": "nodes.scene.parts[2].shape",
      "message": "unknown shape \"cilinder\"",
      "suggest": "cylinder"
    }
  ]
}
```

| Exit code | Meaning |
|---|---|
| 0 | clean — no issues |
| 2 | warnings only — will render but probably not as intended |
| 3 | errors — render will likely fail or produce broken output |

In an agent loop:

```bash
isotopo validate scene.yaml > /tmp/issues.json
if [ "$?" = "3" ]; then
    # Apply suggestions, re-emit DSL, re-validate
    ...
fi
isotopo render scene.yaml ./out
```

A valid connector can point to the wrong service. To compare endpoints with a reviewed project, [run the separate Python checker in CI](/articles/verify-architecture-diagram-changes).

### `isotopo evaluate` — score the auto-layout connection quality

```bash
isotopo evaluate <input> [output-dir]
```

Measures how reasonable the layout's wiring is, from the flat top-down
geometry (true world x,y — the iso projection skews distance/angle, so
crossings and lengths can't be measured there). Prints a JSON scorecard
to stdout; with an `output-dir`, also writes `plan.svg` with problems
marked in **red**.

The report has two halves — `plan` (the plan view's preview router) and
`iso` (the **engine's real routes**, parsed from the rendered SVG) — so
you can see both the achievable and the actual quality:

| Metric | Meaning (lower is better) |
|---|---|
| `crossings` | edge–edge crossings between non-adjacent edges |
| `edges_through_nodes` | edges tunnelling an unrelated node footprint |
| `backward_edges` | edges running against the dominant flow |
| `node_overlaps` | overlapping node footprints |
| `total_bends` / `total_edge_len` / `max_edge_len` | route complexity |
| `flow_axis` | inferred dominant flow (`vertical`\|`horizontal`\|`none`) |

z-stacked scenes are handled: a part on another z-floor, a shared
substrate both endpoints sit on, or a flat decoration (`h ≤ 2`) is not
counted as an obstacle.

```bash
# scorecard only
isotopo evaluate scene.yaml | jq '.iso'

# scorecard + annotated plan.svg with crossings/tunnelling in red
isotopo evaluate scene.yaml ./out
```

Library equivalents: `EvaluatePlan` / `EvaluateIso` / `RenderPlanAnnotated`
(see [API reference](./api.md)).

### `isotopo repair` — inspect or persist automatic fixes

```bash
isotopo repair scene.yaml
isotopo repair scene.yaml --write
isotopo repair scene.yaml --compose --write
```

Without `--write`, this prints a fix report without modifying the input. With
`--write`, it persists supported fixes while preserving comments. `--compose`
also enables bounded alignment snapping. Exit code `0` means no repairs were
found; `2` means repairs were found, including when they were written.

`render` applies its automatic repair pass to the rendered document by default.
Use `--no-repair` to inspect the authored scene without that pass, or `--report`
to save a report of what changed. Review the output: automatic repair does not
guarantee that every possible layout problem has been resolved.

### `isotopo snapshot` — rasterize a scene

```bash
isotopo snapshot scene.yaml ./out
```

Writes `topology.png` using the SVG viewBox as its viewport. This requires `resvg`
or ImageMagick. It accepts `--no-repair` and `--report`, like `render`.

### `isotopo preview` — render a subset

```bash
isotopo preview scene.yaml ./selection.svg api db
```

Select nodes by ID, a container and its children, or a connector such as
`edge:0`. The subset is laid out and cropped independently. Use `-` as the
output path to write SVG to stdout.

## `isotopo serve` — the Studio

The interactive page has a name and its own guide: **[isotopo Studio](../guides/studio.md)** — feature tour, design rationale, endpoints, and how it is tested. Quick reference below.

```bash
isotopo serve scene.yaml          # default port 8731
ISOTOPO_PORT=9000 isotopo serve scene.yaml
```

Serves the interactive viewer at `http://localhost:8731`:

- the source editor provides line numbers, indentation, and a resizable pane.
  Nonempty, parseable changes automatically save to the bound input file;
  rejected edits remain in the editor. Keep a Git checkpoint before experimenting.
  [Saving and source ownership](../concepts/source-and-layout.md) explains the contract.
- hovering a node in the SVG highlights its source block; the filetab
  shows the absolute source path with a copy-path button
- scroll to zoom, Alt-drag or middle-drag to pan, double-click empty canvas to reset
- edits re-render automatically (debounced) or with Cmd/Ctrl+Enter;
  validation errors show under the editor with fix suggestions, and
  the canvas keeps the last good render (with a badge) while the
  source is broken
- `↓ SVG` / `↓ PNG` export whatever the canvas currently shows —
  unsaved edits included — as `<name>.svg` / `.png` (2x);
  `Source` downloads a copy in the current source format
- `Browse nodes` opens the per-part gallery, served live from the
  current file content

Endpoints, for tooling: `GET /` viewer · `GET /topology.svg` fresh
render of the file on disk · `GET /nodes/_index.html` and
`/nodes/<id>.svg|.yaml|.html` gallery · `POST /api/render` renders the
posted source, returns `{"svg", "issues"}` · `GET /api/ping` health.

The same interactive page is written to `out/topology.html` by
`isotopo render`; opened as a static file it supports viewing and downloads.
Live rendering, visual editing, and file synchronization require `isotopo serve`.

## Go library

The CLI is a thin wrapper over the Go engine. The full library API —
parsing, rendering, the stateless **edit** contract (`ApplyOp` /
`EditOp`), types, and the `yamledit` / `iso25d` sub-packages — lives in
the single **[API reference](./api.md)**.

## `isotopo motion`

Extract a [walkthrough](/guides/animate-a-path). Validate the two files, then export to an empty directory. Select a scene by ID with `--scene` for a multi-scene score. Pass `--json` for a timing report and machine-readable validation problems. Exit code 1 indicates an invalid drawing, score or failed render. Usage and file access errors return 2.

```bash
isotopo motion validate project.isotopo.json story.motion.yaml --json
isotopo motion changes before.isotopo.json project.isotopo.json replay --expect expect.json
isotopo motion export project.isotopo.json story.motion.yaml demo --projection iso --frames 150,4400
isotopo motion export project.isotopo.json story.motion.yaml film --video mp4 --cover 4400 --captions
isotopo motion export project.isotopo.json story.motion.yaml loop --video gif --size 800x450 --fps 10 --loop
```

`changes` compares two saved revisions. It needs no motion score. It includes the original projects, `before.svg`, `diagram.svg` and the unmodified comparison in `review.json`. The optional `--expect` adds a rule check. The exit status reports whether the replay was created. Use `isotopo verify` as the merge gate, including for a rejected change that can still be replayed. If both removal and addition make a node identity ambiguous, inspect the two revisions in Studio instead.

Only video export needs `resvg` and `ffmpeg` on PATH. MP4 uses H.264 at 1920×1080 and 30 fps by default. GIF defaults to 800×450 at 10 fps. Use an integer rate dividing 100 for GIF. Its 256-color palette can lose gradient detail. The exporter reports an uncompressed estimate before encoding. Each file covers one traversal, with optional looping for GIF. `--cover` selects a PNG frame in milliseconds. `--background '#FFFFFF'` sets the surrounding canvas. `--captions` reserves space below the diagram for up to four simultaneous short captions.

Maximum output is 3,600 frames and 128 MiB per video. Use even dimensions. The largest sizes are 3840×2160 for MP4 and 1280×720 for GIF. Interrupting encoding discards staged output. To share a presentation without video dependencies, omit the video options.
