---
title: "Design a scene"
description: "Design architecture diagrams through content, shape families, measured layout and repeatable edits."
---

Start with architecture: components, groups and relationships. Use
[`isotopo design`](../reference/cli.md)
or MCP `iso_design` to let the engine measure content and compare routed layouts.
Keep the returned layout state with the source for subsequent edits.

![An architecture-only three-node diagram using the default design workflow](../assets/default-design.svg)

[Open at full size](../assets/default-design.svg) · [Complete source](../assets/default-design.yaml).
Reproduce it with `isotopo design default-design.yaml out`. This source has no
coordinates, geometry sizes, theme or layout tuning.

## Give every visual choice a job

**Silhouette conveys type.** Services can use low rectangular panels, storage a
cylinder, gateways a prism and compute a rack. Use a shared family proportion;
let the content measurer grow a node when it needs more room. A new label should
not require manually tuning every width, depth or height.

**Faces convey structure.** Top and side tones follow consistent lighting.
Rounded and sharp nodes use the same material rules. Optional inset, divider,
slots and indicator details use normalized coordinates on an actual face and
clip to its contour. Reuse these details in presets rather than drawing decorative
SVG over a node; the real silhouette still determines connection and selection.

**Content takes priority.** A title, short body rows or a small table can live in
the node. Use `content.header`, `content.rows` or `content.cells` where supported;
rectangle and square are useful information panels. Group captions and horizontal
screen labels serve different reading needs. Inspect long names, Chinese text and
font fallback at the final display size. An explicit fixed box can still overflow.

**Emphasis needs a reason.** Architecture does not require one oversized hero.
Peers should read as peers. Use stroke weight, silhouette and a restrained accent
for a real distinction; planned state can use dashed strokes as well as color.
Reuse a small palette so emphasis stays consistent across the scene.

## Choose a reading use

`isotopo design --purpose overview architecture.yaml out` targets a README at
960px. `explanation` starts at 1280px; `deployment` starts at 1600px and gives
automatic candidates more routing room. These are display budgets, not commands
to invent or remove architecture. `--width` overrides the budget. Studio and the
[locally built browser editor](/guides/local-browser-build) expose the same **Diagram use** choice; projects retain the use and
width across edits, undo and reopening. Changing use does not imply reflow.

## Hand off a diagram someone else can edit

[Try the editable review examples](/guides/share-a-diagram). Trace the return from a test run and switch views without losing the selected connection.

For an automatically placed isometric diagram, try a reading layout at the width your readers will see.

```sh
isotopo design --readable --width 960 architecture.yaml preview
isotopo serve preview/project.isotopo.json
```

Check the arrows and captions in Studio. Save the project, then open the filename menu and choose **Check and export revision**. Studio writes a sibling folder ending in `.exports`. You can also publish a local revision from the command line.

```sh
isotopo design --deliver preview/project.isotopo.json releases
```

Open `releases/current.json` to find the latest successful directory. Share that directory together. `read.html` lets a reader follow a connection at full size on a phone. Copy `project.isotopo.json` to your working folder before editing so the exported revision stays intact. A blocked export leaves the previous directory and pointer in place.

Choose **Recompose for reading** in Studio to try this layout on a copy. Undo restores the previous composition. For a new diagram without a specified width or purpose, `--readable` uses 960 px up to 14 parts and 1600 px above that. Explicit icons win. Set `icon: ""` on a part to leave its face clear.

In `read.html`, select a connection and step from its source to its destination. When each directed link has a matching plan route, **Plan** switches views without losing your selection. Press Escape to return to the overview. Keep `plan.svg` and `topology.svg` beside the reader when sharing offline.

For a design review, add `--review-title "Order processing" --review-summary "Trace the handoff to inventory."` to the delivery command. The separate `review.svg` includes a key for labeled dashed connections present in the drawing. The plain SVG stays unchanged. In MCP, use `review_title` and `review_summary`.

For a review against an agreed inventory, add `--expect-graph expected.json`. Use the `graph` object in a previous manifest as the format reference. Check the intended change independently. Each node has an ID, parent if grouped, label, shape and optional resolved icon URI. Each edge keeps both endpoints including ports, its label and arrow. Duplicate links count separately. Without that file the check covers the submitted source and drawing only. Inspect the result at the target width, especially after changing fonts.

For a new isometric scene with at least three links, `isotopo design` and MCP `iso_design` can choose the reading layout automatically. Leave positions, ports and bends open to let the engine place them. A saved layout or explicit routing takes precedence.

Grouped scenes support up to 32 parts including groups and 48 links in this layout. A new, ungrouped scene with 21–64 parts can use up to 96 links in automatic mode. Try the [nine-link monitoring example](/guides/share-a-diagram) to see how two paths cross.

For a second edit, pass the saved project with `--state`. In MCP, pass the returned layout as `previous` with the updated source. Use `deliver: true` to check a revision and optionally supply `expected_graph`. Try `--reflow` in a separate directory if you want a new arrangement.

## Design a grouped Data + AI system

The example below keeps all 18 components and 20 relationships: event ingestion,
a retrieval-augmented agent service, and an evaluation feedback loop. Its source
contains no coordinates, dimensions, routing waypoints or theme overrides.

![Ingestion, agent service and evaluation feedback, laid out automatically](../assets/data-ai-feedback.svg)

[Open the full-size SVG](../assets/data-ai-feedback.svg) · [Architecture source](https://github.com/NexusFox88/iso-topology/blob/main/docs/assets/data-ai-feedback.yaml)

Ask your agent:

```text
Use the Data + AI example to create a deployment diagram at 1600px.
Keep every component and relationship. Save the SVG and editable project.
Then add an Audit component connected to Traces, using the saved project
as the starting point. Inspect labels, arrows and crossings, and reopen
that project to verify the edit.
```

To reproduce the initial diagram manually:

```bash
curl -fsSL https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/data-ai-feedback.yaml -o data-ai-feedback.yaml
isotopo design --purpose deployment --width 1600 data-ai-feedback.yaml out/data-ai
isotopo studio out/data-ai/project.isotopo.json
```

Automatic design compares group arrangements and the routes they actually
produce. It can remove shared empty margins and take a bounded detour to avoid
a crossing. It keeps explicit positions, dimensions and routing constraints.
Ordinary node materials and silhouettes remain the default; advanced node
appearance is a separate, optional choice.

Read the diagram at its intended width. A 320px or 576px thumbnail is useful for
recognizing the structure, but cannot make all 18 labels readable. Open the SVG
or zoom in Studio. The report's display measurements help distinguish a compact
preview from a readable publication size; they are not a guarantee for every
architecture or set of constraints.

### Override typography without replacing the theme

A partial override such as `theme: {text: {size: 28}}` keeps the default design
palette, materials and node proportions. Add `orient: screen` for horizontal
labels. Named themes and explicit node styles still take precedence. Larger
text can change measured dimensions and the selected arrangement, so inspect
the result again rather than assuming a font change is layout-neutral.

Keep the returned project for later edits. Changing a label with the same ID
preserves identity; inserting or removing a component can require local repair.
[See the edit–save–reopen workflow](./preserve-diagram-layout.md).

## Give body content a readable surface

Unthemed `design` chooses a shallow top information panel for box-family nodes
with structured content and no authored geometry or content layout. Short labels,
storage cylinders and queue silhouettes keep their own forms. The original
`render` path and explicit `content.layout: faces` retain side-face rows.
For an authored theme, request `content.layout: panel` explicitly:

```yaml
content:
  layout: panel
  header: Order service
  rows:
    - POST /orders
    - Publishes OrderCreated
    - 'Owner: Commerce'
```

The panel measures its title, rows, icons and content-proportional table columns
before layout. Text keeps its requested size; inherited width and depth expand
instead of silently shrinking the font. Authored line breaks and row/cell colors
remain. Explicit geometry and manual icon positions remain constraints and can
still overflow. Structured rows and tables require a box-family node: do not put
body rows on a cylinder and assume they rendered; use a short storage label and
an adjacent information node when detailed notes are needed.

![Two services with measured information panels](../assets/content-services.svg)

[Read at full size](../assets/content-services.svg) · [Architecture source](../assets/content-services.yaml).
The source contains no dimensions or positions. At 576px and below, use the
full-size view to read body text.

![An API table and a distinct storage silhouette](../assets/content-table.svg)

[Read at full size](../assets/content-table.svg) · [Architecture source](../assets/content-table.yaml).

## Reuse a node family

The `technical` theme exposes `instrument`, `compute`, `planned` and `emphasis`
presets. Its family dimensions are available through `theme.shapeGeoms`.
Author dimensions take precedence over role dimensions, then family dimensions.
Containers retain their content-driven sizing.

```yaml
theme: {use: technical}
nodes:
  scene:
    shape: composite
    parts:
      - {id: api, shape: rectangle, preset: instrument, label: API}
      - {id: worker, shape: rectangle, preset: compute, label: Worker}
      - {id: store, shape: cylinder, preset: planned, label: Storage}
    connectors:
      - {from: api, to: worker, routing: orthogonal}
      - {from: worker, to: store, routing: orthogonal}
```

An explicit `technical` theme uses its authored theme defaults. Unthemed
`isotopo design` uses the versioned `technical-v1` workflow profile, with compact
solids and a larger text budget. They are intentionally distinct contracts.

![Six procedural node families](../assets/node-design-system.svg)

[Inspect the node families at full size](../assets/node-design-system.svg).
The gallery uses the shared technical theme; it has no hand-positioned nodes.

![Structured headers, rows and table cells on node faces](../assets/structured-nodes.svg)

[Read the structured nodes at full size](../assets/structured-nodes.svg).
At narrow widths this is an overview; open the SVG for the body text. The same
measured content determines the node dimensions before layout.

## Preserve architecture while improving composition

Use real `group` or `boundary` containers for declared modules. Omit their width
and depth when they should wrap children. Use `auto` for graph-driven arrangement;
choose row, column, grid or ring only when that structure conveys meaning.
Never delete an edge or replace it with an invented group relationship to raise a
quality score. A separate overview can simplify a graph if its scope is explicit.

Orthogonal routing provides a consistent isometric direction grammar. Straight
and polyline routes remain useful when deliberately selected. Keep explicit ports,
waypoints and elevation semantics; an apparent shortcut must not change what an
edge connects to. Prefer a better layout to a long detour around misplaced nodes.

## Check the artifact and the next edit

1. Inspect `report.json` for hidden text, body occlusion, tunnels, overlaps,
   crossings and excessive bends. `connector-space` identifies an arrow with too
   little straight approach at the requested display width. It is a design
   preference, separate from visibility checks; unresolved body coverage remains
   explicit. `content-word-break`, `content-fragmentation`, `content-tower`, `content-weight` and
   `composition-aspect` identify reading/composition concerns. `content-missing`
   flags unsupported or incomplete text output. These do not authorize dropping
   information. `content_fits[].composition` records authored/rendered line counts;
   `display` records the actual viewport aspect and final font scale. Review the
   actual SVG too.
2. Check the intended page width: 960px for detailed reading, 576px for narrow
   documentation and 320px for overview. If labels become too small, offer a full
   size view or split the information; do not claim the overview is fully readable.
3. Add a node, lengthen a name and delete a node with the previous layout state.
   An enlarged group may move to clear neighboring groups while keeping its
   existing children in their local arrangement. Check that unrelated regions
   remain stable and new routes do not cut through
   existing objects. Save and reopen the source/state pair.
4. Use explicit reflow when the structure needs recomposition. Locked placements
   remain constraints; a successful command does not guarantee a global optimum.

The [node gallery](https://github.com/NexusFox88/iso-topology/tree/main/samples/topology/node-design-system)
and [structured-content example](https://github.com/NexusFox88/iso-topology/tree/main/samples/topology/structured-nodes)
show reusable source. Their exact appearance also depends on the chosen display width.

Grouped diagrams also report `group-caption-route` when a submitted polyline stroke crosses group caption ink outside known body-covered spans. Design candidates prefer to remove that conflict before optimizing movement or wire length. Curves and experimental depth clipping are outside this observation’s scope; visual review remains necessary.
