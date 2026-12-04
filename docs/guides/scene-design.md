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
Neon, decorative glows, purple gradients and filler platforms are not defaults.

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
   explicit. Review the actual SVG too.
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
