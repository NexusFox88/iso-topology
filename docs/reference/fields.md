---
title: "Diagram and motion fields"
sidebarTitle: "Field index"
description: "Check the JSON Schema types, required fields and constraints for diagrams and motion scores."
---

A dot steps into an object, `[]` selects each list item and `*` represents a user-defined key. Required fields apply only within their containing object. A dash means no listed range or enumeration. Use `isotopo validate` as well as schema validation for cross-field rules.

## Diagram

[JSON Schema](/agent/schema/dsl.schema.json)

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `annotations` | `object[]` | No | — |
| `assets` | `object` | No | Portable, content-addressed opaque GLB models. No URLs or external files. Textures, animation and transparent materials are not supported. |
| `canvas` | `object` | No | Document-level backdrop (iso ground grid, solid color, etc.) |
| `nodes` | `object` | Yes | Map of node id → Node. The 'scene' node (or the single node if there's only one) is treated as the topology root and picks up Canvas + Annotations. |
| `theme` | `object` | No | Document-wide default Style plus optional per-shape-type overrides. |

### annotations[]

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `annotations[].anchor` | `string` | Yes | Id of the part the callout points at. |
| `annotations[].bg` | `string` | No | — |
| `annotations[].border` | `string` | No | — |
| `annotations[].color` | `string` | No | — |
| `annotations[].distance` | `number` | No | — |
| `annotations[].fontSize` | `number` | No | — |
| `annotations[].side` | `string` | No | `top`, `right`, `bottom`, `left` |
| `annotations[].text` | `string` | Yes | Multi-line via \n. |

### assets

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `assets.*.data` | `string` | Yes | length ≤ `22369624` |
| `assets.*.format` | `any` | Yes | = `glb` |
| `assets.*.name` | `string` | No | — |
| `assets.*.recipe` | `object` | No | Optional inert authoring source. Rendering uses the embedded GLB and never executes this recipe. |
| `assets.*.recipe.brief` | `string` | No | length ≤ `4096` |
| `assets.*.recipe.code` | `string` | Yes | length ≥ `1` · length ≤ `65536` |
| `assets.*.recipe.format` | `any` | Yes | = `node-craft-v1` |
| `assets.*.recipe.runtime_sha256` | `string` | Yes | — |
| `assets.*.sha256` | `string` | Yes | — |

### canvas

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `canvas.background` | `string` | No | Solid background color (CSS color). |
| `canvas.grid` | `string` | No | Backdrop pattern. iso = diamond rhombus lattice. · `iso`, `dots`, `hatch`, `solid`, `none` |
| `canvas.gridColor` | `string` | No | Pattern stroke / dot color. |
| `canvas.gridStep` | `number` | No | Tile size in world units (default 40). |
| `canvas.iconMode` | `string` | No | Use face for a projected service icon in 2.5D and a planar icon in top view. · `""`, `face`, `upright`, `floating` |
| `canvas.routing` | `string` | No | Opt-in bounded congestion negotiation. Omit to retain ordinary route behavior. · `""`, `negotiated` |
| `canvas.scopes` | `object[]` | No | — |
| `canvas.scopes[].color` | `string` | No | — |
| `canvas.scopes[].hidden` | `boolean` | No | — |
| `canvas.scopes[].id` | `string` | Yes | — |
| `canvas.scopes[].label` | `string` | Yes | — |
| `canvas.scopes[].members` | `string[]` | Yes | items ≥ `1` |
| `canvas.serviceAssets` | `object` | No | Offline image bindings keyed by versioned service reference. |

### nodes.appearance

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `nodes.*.appearance` | `object` | No | Explicit node appearance: an embedded model asset or bounded native parametric assembly. Node semantics, labels and connections remain independent. |
| `nodes.*.appearance.assembly` | `object` | No | — |
| `nodes.*.appearance.assembly.accent` | `string` | No | — |
| `nodes.*.appearance.assembly.color` | `string` | No | — |
| `nodes.*.appearance.assembly.finish` | `string` | No | `matte`, `soft` |
| `nodes.*.appearance.assembly.highlights` | `boolean` | No | — |
| `nodes.*.appearance.assembly.label` | `string` | No | `screen`, `surface` |
| `nodes.*.appearance.assembly.parts` | `object[]` | Yes | items ≥ `1` · items ≤ `32` |
| `nodes.*.appearance.assembly.parts[].align` | `number[]` | No | items ≥ `3` · items ≤ `3` |
| `nodes.*.appearance.assembly.parts[].bevel` | `number` | No | ≥ `0` |
| `nodes.*.appearance.assembly.parts[].color` | `string` | No | — |
| `nodes.*.appearance.assembly.parts[].fixed` | `number[]` | No | items ≥ `3` · items ≤ `3` |
| `nodes.*.appearance.assembly.parts[].id` | `string` | Yes | length ≥ `1` |
| `nodes.*.appearance.assembly.parts[].inset` | `number[]` | No | items ≥ `3` · items ≤ `3` |
| `nodes.*.appearance.assembly.parts[].material` | `string` | No | `body`, `accent`, `inset`, `metal` |
| `nodes.*.appearance.assembly.parts[].parent` | `string` | No | — |
| `nodes.*.appearance.assembly.parts[].repeat` | `object` | No | — |
| `nodes.*.appearance.assembly.parts[].repeat.axis` | `string` | Yes | `x`, `y`, `z` |
| `nodes.*.appearance.assembly.parts[].repeat.count` | `integer` | Yes | ≥ `1` · ≤ `16` |
| `nodes.*.appearance.assembly.parts[].repeat.gap` | `number` | No | ≥ `0` |
| `nodes.*.appearance.assembly.parts[].rotate` | `number` | No | ≥ `-360` · ≤ `360` |
| `nodes.*.appearance.assembly.parts[].shape` | `string` | No | `box`, `cylinder`, `prism` |
| `nodes.*.appearance.assembly.parts[].sides` | `integer` | No | ≥ `3` · ≤ `12` |
| `nodes.*.appearance.assembly.parts[].size` | `number[]` | No | items ≥ `3` · items ≤ `3` |
| `nodes.*.appearance.assembly.shadow` | `boolean` | No | — |
| `nodes.*.appearance.asset` | `string` | No | — |
| `nodes.*.appearance.(1).asset` | `any` | Yes | — |
| `nodes.*.appearance.(2).asset` | `any` | No | = `` |

### nodes.connectors

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `nodes.*.connectors` | `object[]` | No | Directed lines between parts (composite only). |
| `nodes.*.connectors[].arrow` | `string` | No | `none`, `triangle` |
| `nodes.*.connectors[].from` | `string` | Yes | Source part id (or id.anchor for a specific face center). |
| `nodes.*.connectors[].label` | `string` | No | — |
| `nodes.*.connectors[].labelBg` | `string` | No | — |
| `nodes.*.connectors[].labelColor` | `string` | No | — |
| `nodes.*.connectors[].labelFontFamily` | `string` | No | Source Sans Pro opts into embedded font resources, measured multiline labels and continuous inline placement. Unknown fonts/scripts remain estimated. |
| `nodes.*.connectors[].labelFontSize` | `number` | No | Default 13 in iso, 10 in top. |
| `nodes.*.connectors[].labelFontWeight` | `string` | No | Default 600. Embedded font weights: 400, 600, 700; normal and bold aliases. |
| `nodes.*.connectors[].planWaypoints` | `object[]` | No | Plan-only interior XY corners for orthogonal routes. Remove to resume the shared path. · items ≤ `512` |
| `nodes.*.connectors[].planWaypoints[].wx` | `number` | No | — |
| `nodes.*.connectors[].planWaypoints[].wy` | `number` | No | — |
| `nodes.*.connectors[].planWaypoints[].wz` | `number` | No | — |
| `nodes.*.connectors[].routing` | `string` | No | orthogonal bends along iso ground axes (grid-aligned); bezier = soft quadratic arc. · `straight`, `orthogonal`, `orthogonal2`, `bezier` |
| `nodes.*.connectors[].stroke` | `object` | No | — |
| `nodes.*.connectors[].stroke.color` | `string` | No | — |
| `nodes.*.connectors[].stroke.dash` | `string` | No | SVG stroke-dasharray syntax e.g. "4 3". |
| `nodes.*.connectors[].stroke.width` | `number` | No | — |
| `nodes.*.connectors[].to` | `string` | Yes | Destination part id (same syntax). |
| `nodes.*.connectors[].waypoints3d` | `object[]` | No | Explicit interior XYZ world corners for orthogonal/orthogonal2. Omitted coordinates are absolute zero. A nonempty list overrides waypoints, bend and automatic routing; endpoints remain resolved from from/to. · items ≤ `512` |
| `nodes.*.connectors[].waypoints3d[].wx` | `number` | No | — |
| `nodes.*.connectors[].waypoints3d[].wy` | `number` | No | — |
| `nodes.*.connectors[].waypoints3d[].wz` | `number` | No | — |

### nodes.content

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `nodes.*.content` | `object` | No | Structured box-family content. Header replaces the top label; rows occupy the right face; cells form a top-face grid below the header. Authored dimensions remain fixed; inherited shapeGeoms can grow. |
| `nodes.*.content.cellColors` | `string[][]` | No | — |
| `nodes.*.content.cells` | `string[][]` | No | — |
| `nodes.*.content.header` | `string` | No | — |
| `nodes.*.content.layout` | `string` | No | `faces`, `panel` |
| `nodes.*.content.rowColors` | `string[]` | No | — |
| `nodes.*.content.rows` | `string[]` | No | — |

### nodes.geom

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `nodes.*.geom` | `object` | No | — |
| `nodes.*.geom.d` | `number` | No | Iso world Y (depth) extent. |
| `nodes.*.geom.h` | `number` | No | Iso world Z (height) extrusion. |
| `nodes.*.geom.sides` | `integer` | No | Polygon sides (polygon shape only). |
| `nodes.*.geom.w` | `number` | No | Iso world X extent. |

### nodes.gridStep

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `nodes.*.gridStep` | `number` | No | Iso grid step for fossflow-style position: {i, j} placement; also the layout/place cell size. |

### nodes.icon

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `nodes.*.icon` | `string` | No | — |

### nodes.label

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `nodes.*.label` | `string` | No | — |

### nodes.layout

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `nodes.*.layout` | `object` | No | Auto-arrange this container's parts along the iso ground axes — no hand-computed coordinates. On a group, geom.w/d may be omitted (substrate auto-sizes around content). |
| `nodes.*.layout.align` | `string` | No | Cross-axis alignment within each track (default center). · `start`, `center`, `end` |
| `nodes.*.layout.cols` | `integer` | No | Grid mode only. Default ceil(sqrt(n)). |
| `nodes.*.layout.engine` | `string` | No | v5 — scene-root mode auto only: delegate the arrangement to d2's embedded ELK / dagre engine (offline, deterministic, grid-snapped). Prefer elk for dense DAGs; omit for the built-in solver. · `elk`, `dagre` |
| `nodes.*.layout.gap` | `number` | No | Space between children in cells. Default 1. |
| `nodes.*.layout.mode` | `string` | Yes | row = world +x, column = world +y, grid = row-major wrap, ring = first child at the centre with the rest on a circle around it, auto = connector-driven layering of the whole scene (v4.2). · `row`, `column`, `grid`, `ring`, `auto` |
| `nodes.*.layout.padding` | `number` | No | Content inset from container edge in cells. Defaults to gap. |

### nodes.parts

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `nodes.*.parts` | `object[]` | No | Children — only consulted when shape == composite or group. |
| `nodes.*.parts[].appearance` | `object` | No | Explicit node appearance: an embedded model asset or bounded native parametric assembly. Node semantics, labels and connections remain independent. |
| `nodes.*.parts[].appearance.assembly` | `object` | No | — |
| `nodes.*.parts[].appearance.assembly.accent` | `string` | No | — |
| `nodes.*.parts[].appearance.assembly.color` | `string` | No | — |
| `nodes.*.parts[].appearance.assembly.finish` | `string` | No | `matte`, `soft` |
| `nodes.*.parts[].appearance.assembly.highlights` | `boolean` | No | — |
| `nodes.*.parts[].appearance.assembly.label` | `string` | No | `screen`, `surface` |
| `nodes.*.parts[].appearance.assembly.parts` | `object[]` | Yes | items ≥ `1` · items ≤ `32` |
| `nodes.*.parts[].appearance.assembly.parts[].align` | `number[]` | No | items ≥ `3` · items ≤ `3` |
| `nodes.*.parts[].appearance.assembly.parts[].bevel` | `number` | No | ≥ `0` |
| `nodes.*.parts[].appearance.assembly.parts[].color` | `string` | No | — |
| `nodes.*.parts[].appearance.assembly.parts[].fixed` | `number[]` | No | items ≥ `3` · items ≤ `3` |
| `nodes.*.parts[].appearance.assembly.parts[].id` | `string` | Yes | length ≥ `1` |
| `nodes.*.parts[].appearance.assembly.parts[].inset` | `number[]` | No | items ≥ `3` · items ≤ `3` |
| `nodes.*.parts[].appearance.assembly.parts[].material` | `string` | No | `body`, `accent`, `inset`, `metal` |
| `nodes.*.parts[].appearance.assembly.parts[].parent` | `string` | No | — |
| `nodes.*.parts[].appearance.assembly.parts[].repeat` | `object` | No | — |
| `nodes.*.parts[].appearance.assembly.parts[].repeat.axis` | `string` | Yes | `x`, `y`, `z` |
| `nodes.*.parts[].appearance.assembly.parts[].repeat.count` | `integer` | Yes | ≥ `1` · ≤ `16` |
| `nodes.*.parts[].appearance.assembly.parts[].repeat.gap` | `number` | No | ≥ `0` |
| `nodes.*.parts[].appearance.assembly.parts[].rotate` | `number` | No | ≥ `-360` · ≤ `360` |
| `nodes.*.parts[].appearance.assembly.parts[].shape` | `string` | No | `box`, `cylinder`, `prism` |
| `nodes.*.parts[].appearance.assembly.parts[].sides` | `integer` | No | ≥ `3` · ≤ `12` |
| `nodes.*.parts[].appearance.assembly.parts[].size` | `number[]` | No | items ≥ `3` · items ≤ `3` |
| `nodes.*.parts[].appearance.assembly.shadow` | `boolean` | No | — |
| `nodes.*.parts[].appearance.asset` | `string` | No | — |
| `nodes.*.parts[].appearance.(1).asset` | `any` | Yes | — |
| `nodes.*.parts[].appearance.(2).asset` | `any` | No | = `` |
| `nodes.*.parts[].content` | `object` | No | Structured box-family content. Header replaces the top label; rows occupy the right face; cells form a top-face grid below the header. Authored dimensions remain fixed; inherited shapeGeoms can grow. |
| `nodes.*.parts[].content.cellColors` | `string[][]` | No | — |
| `nodes.*.parts[].content.cells` | `string[][]` | No | — |
| `nodes.*.parts[].content.header` | `string` | No | — |
| `nodes.*.parts[].content.layout` | `string` | No | `faces`, `panel` |
| `nodes.*.parts[].content.rowColors` | `string[]` | No | — |
| `nodes.*.parts[].content.rows` | `string[]` | No | — |
| `nodes.*.parts[].geom` | `object` | No | — |
| `nodes.*.parts[].geom.d` | `number` | No | Iso world Y (depth) extent. |
| `nodes.*.parts[].geom.h` | `number` | No | Iso world Z (height) extrusion. |
| `nodes.*.parts[].geom.sides` | `integer` | No | Polygon sides (polygon shape only). |
| `nodes.*.parts[].geom.w` | `number` | No | Iso world X extent. |
| `nodes.*.parts[].icon` | `string` | No | — |
| `nodes.*.parts[].id` | `string` | No | Stable id — referenced by connectors and annotations. |
| `nodes.*.parts[].label` | `string` | No | — |
| `nodes.*.parts[].layout` | `object` | No | Auto-arrange this container's parts along the iso ground axes — no hand-computed coordinates. On a group, geom.w/d may be omitted (substrate auto-sizes around content). |
| `nodes.*.parts[].layout.align` | `string` | No | Cross-axis alignment within each track (default center). · `start`, `center`, `end` |
| `nodes.*.parts[].layout.cols` | `integer` | No | Grid mode only. Default ceil(sqrt(n)). |
| `nodes.*.parts[].layout.engine` | `string` | No | v5 — scene-root mode auto only: delegate the arrangement to d2's embedded ELK / dagre engine (offline, deterministic, grid-snapped). Prefer elk for dense DAGs; omit for the built-in solver. · `elk`, `dagre` |
| `nodes.*.parts[].layout.gap` | `number` | No | Space between children in cells. Default 1. |
| `nodes.*.parts[].layout.mode` | `string` | Yes | row = world +x, column = world +y, grid = row-major wrap, ring = first child at the centre with the rest on a circle around it, auto = connector-driven layering of the whole scene (v4.2). · `row`, `column`, `grid`, `ring`, `auto` |
| `nodes.*.parts[].layout.padding` | `number` | No | Content inset from container edge in cells. Defaults to gap. |
| `nodes.*.parts[].offset` | `object` | No | — |
| `nodes.*.parts[].offset.wx` | `number` | No | — |
| `nodes.*.parts[].offset.wy` | `number` | No | — |
| `nodes.*.parts[].offset.wz` | `number` | No | — |
| `nodes.*.parts[].parts` | `any[]` | No | Nested parts — only honored when shape == group. |
| `nodes.*.parts[].place` | `object` | No | Declarative position relative to a SIBLING part — preferred over offset. rightOf/leftOf pin world x, inFrontOf/behind pin world y (front = toward viewer). Chains solve topologically; offset degrades to a fine-tune delta. |
| `nodes.*.parts[].place.above` | `string` | No | Sibling part id — this part sits flush ON TOP of it (z = its top), centred on its footprint unless x/y are also pinned. |
| `nodes.*.parts[].place.align` | `string` | No | Alignment along the unconstrained axis (default center). · `start`, `center`, `end` |
| `nodes.*.parts[].place.behind` | `string` | No | Sibling part id — -y side. Mutually exclusive with inFrontOf. |
| `nodes.*.parts[].place.gap` | `number` | No | Distance from the sibling's footprint in CELLS (1 cell = gridStep, default 40 world units). Default 1. |
| `nodes.*.parts[].place.gapX` | `number` | No | Overrides gap on the x axis only. |
| `nodes.*.parts[].place.gapY` | `number` | No | Overrides gap on the y axis only. |
| `nodes.*.parts[].place.inFrontOf` | `string` | No | Sibling part id — +y side (toward viewer). |
| `nodes.*.parts[].place.leftOf` | `string` | No | Sibling part id — -x side. Mutually exclusive with rightOf. |
| `nodes.*.parts[].place.rightOf` | `string` | No | Sibling part id — this part sits on its +x side. |
| `nodes.*.parts[].position` | `object` | No | — |
| `nodes.*.parts[].position.i` | `integer` | No | — |
| `nodes.*.parts[].position.j` | `integer` | No | — |
| `nodes.*.parts[].preset` | `string` | No | Name of a theme.presets entry to merge under this part's style. |
| `nodes.*.parts[].shape` | `string` | Yes | `array1d`, `array2d`, `array3d`, `boundary`, `c4-person`, `c4_person`, `callout`, `circle`, `class`, `cloud`, `code`, `composite`, `custom_path`, `cylinder`, `document`, `group`, `hexagon`, `hexprism`, `hierarchy`, `image`, `iso_text`, `octprism`, `oval`, `package`, `page`, `person`, `queue`, `rack`, `rectangle`, `sequence-diagram`, `sequence_diagram`, `sql-table`, `sql_table`, `square`, `step`, `stored-data`, `stored_data`, `text`, `triprism`, `wedge` |
| `nodes.*.parts[].stack` | `object` | No | — |
| `nodes.*.parts[].stack.count` | `integer` | Yes | Total number of layers. · ≥ `1` |
| `nodes.*.parts[].stack.gap` | `number` | No | World-Z step between layers. Defaults to part.geom.h + 4 if omitted. |
| `nodes.*.parts[].style` | `object` | No | Style block (Palette, Stroke, Text, Effects, Faces). |
| `nodes.*.parts[].style.effects` | `object` | No | — |
| `nodes.*.parts[].style.faces` | `object` | No | — |
| `nodes.*.parts[].style.faces.*.details` | `object[]` | No | — |
| `nodes.*.parts[].style.faces.*.details[].count` | `integer` | No | ≥ `0` · ≤ `32` |
| `nodes.*.parts[].style.faces.*.details[].fill` | `string` | No | — |
| `nodes.*.parts[].style.faces.*.details[].h` | `number` | Yes | ≤ `1` |
| `nodes.*.parts[].style.faces.*.details[].kind` | `string` | Yes | `inset`, `divider`, `slots`, `indicator` |
| `nodes.*.parts[].style.faces.*.details[].minSpacing` | `number` | No | Slots only: reduce decorative count to preserve this gap in face-local world units; one slot is the minimum. · ≥ `0` |
| `nodes.*.parts[].style.faces.*.details[].radius` | `number` | No | ≥ `0` · ≤ `0.5` |
| `nodes.*.parts[].style.faces.*.details[].radiusLimit` | `number` | No | Optional radius cap in face-local world units. · ≥ `0` |
| `nodes.*.parts[].style.faces.*.details[].stroke` | `string` | No | — |
| `nodes.*.parts[].style.faces.*.details[].strokeWidth` | `number` | No | ≥ `0` |
| `nodes.*.parts[].style.faces.*.details[].w` | `number` | Yes | ≤ `1` |
| `nodes.*.parts[].style.faces.*.details[].x` | `number` | No | ≥ `0` · ≤ `1` |
| `nodes.*.parts[].style.faces.*.details[].y` | `number` | No | ≥ `0` · ≤ `1` |
| `nodes.*.parts[].style.faces.*.fill` | `object` | No | — |
| `nodes.*.parts[].style.faces.*.strokes` | `object[]` | No | — |
| `nodes.*.parts[].style.palette` | `object` | No | — |
| `nodes.*.parts[].style.stroke` | `object` | No | — |
| `nodes.*.parts[].style.text` | `object` | No | — |

### nodes.preset

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `nodes.*.preset` | `string` | No | Name of a theme.presets entry to merge under this node's style. |

### nodes.shape

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `nodes.*.shape` | `string` | Yes | One of the iso shapes from capabilities. · `array1d`, `array2d`, `array3d`, `boundary`, `c4-person`, `c4_person`, `callout`, `circle`, `class`, `cloud`, `code`, `composite`, `custom_path`, `cylinder`, `document`, `group`, `hexagon`, `hexprism`, `hierarchy`, `image`, `iso_text`, `octprism`, `oval`, `package`, `page`, `person`, `queue`, `rack`, `rectangle`, `sequence-diagram`, `sequence_diagram`, `sql-table`, `sql_table`, `square`, `step`, `stored-data`, `stored_data`, `text`, `triprism`, `wedge` |

### nodes.style

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `nodes.*.style` | `object` | No | Style block (Palette, Stroke, Text, Effects, Faces). |
| `nodes.*.style.effects` | `object` | No | — |
| `nodes.*.style.faces` | `object` | No | — |
| `nodes.*.style.faces.*.details` | `object[]` | No | — |
| `nodes.*.style.faces.*.details[].count` | `integer` | No | ≥ `0` · ≤ `32` |
| `nodes.*.style.faces.*.details[].fill` | `string` | No | — |
| `nodes.*.style.faces.*.details[].h` | `number` | Yes | ≤ `1` |
| `nodes.*.style.faces.*.details[].kind` | `string` | Yes | `inset`, `divider`, `slots`, `indicator` |
| `nodes.*.style.faces.*.details[].minSpacing` | `number` | No | Slots only: reduce decorative count to preserve this gap in face-local world units; one slot is the minimum. · ≥ `0` |
| `nodes.*.style.faces.*.details[].radius` | `number` | No | ≥ `0` · ≤ `0.5` |
| `nodes.*.style.faces.*.details[].radiusLimit` | `number` | No | Optional radius cap in face-local world units. · ≥ `0` |
| `nodes.*.style.faces.*.details[].stroke` | `string` | No | — |
| `nodes.*.style.faces.*.details[].strokeWidth` | `number` | No | ≥ `0` |
| `nodes.*.style.faces.*.details[].w` | `number` | Yes | ≤ `1` |
| `nodes.*.style.faces.*.details[].x` | `number` | No | ≥ `0` · ≤ `1` |
| `nodes.*.style.faces.*.details[].y` | `number` | No | ≥ `0` · ≤ `1` |
| `nodes.*.style.faces.*.fill` | `object` | No | — |
| `nodes.*.style.faces.*.strokes` | `object[]` | No | — |
| `nodes.*.style.palette` | `object` | No | — |
| `nodes.*.style.stroke` | `object` | No | — |
| `nodes.*.style.text` | `object` | No | — |

### theme

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `theme.effects` | `object` | No | Visual modifiers. dropShadow {dx, dy, blur, color}; backglow {color, radius, opacity}; pattern {kind, color, spacing, angle}; wireframe (bool, line-art); grain {intensity, scale} (film-grain noise); faceSplit (bool — rounded boxes only: shade left/right faces independently, needs cornerRadius&gt;0). |
| `theme.palette` | `object` | No | Face fills (top/left/right), each optionally a {from, to, dir} gradient via topGradient/leftGradient/rightGradient. |
| `theme.presets` | `object` | No | Named design-system style presets. Parts reference them with `preset: &lt;name&gt;`; the preset merges between per-shape defaults and the part's own style. |
| `theme.roleGeoms` | `object` | No | — |
| `theme.roles` | `object` | No | — |
| `theme.shapeGeoms` | `object` | No | Geometry defaults per exact shape name. Authored node geometry and roleGeoms win; container sizes remain content-driven. |
| `theme.shapes` | `object` | No | Per-shape-type Style overrides. Keys are iso shape names (rectangle, cylinder, …). |
| `theme.stroke` | `object` | No | Silhouette stroke. |
| `theme.text` | `object` | No | Label typography. |
| `theme.use` | `string` | No | Built-in art direction layered below authored theme values. · `clean-light`, `clickhouse-dark`, `handdrawn-paper`, `navy-glass`, `technical` |

### theme.effects

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `theme.effects.backglow` | `any` | No | see reference/dsl-theme.md |
| `theme.effects.cornerRadius` | `any` | No | see reference/dsl-theme.md |
| `theme.effects.dropShadow` | `any` | No | see reference/dsl-theme.md |
| `theme.effects.faceSplit` | `any` | No | see reference/dsl-theme.md |
| `theme.effects.grain` | `any` | No | see reference/dsl-theme.md |
| `theme.effects.margin` | `any` | No | see reference/dsl-theme.md |
| `theme.effects.opacity` | `any` | No | see reference/dsl-theme.md |
| `theme.effects.pattern` | `any` | No | see reference/dsl-theme.md |
| `theme.effects.wireframe` | `any` | No | see reference/dsl-theme.md |

### theme.palette

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `theme.palette.left` | `any` | No | see reference/dsl-theme.md |
| `theme.palette.leftGradient` | `any` | No | see reference/dsl-theme.md |
| `theme.palette.right` | `any` | No | see reference/dsl-theme.md |
| `theme.palette.rightGradient` | `any` | No | see reference/dsl-theme.md |
| `theme.palette.top` | `any` | No | see reference/dsl-theme.md |
| `theme.palette.topGradient` | `any` | No | see reference/dsl-theme.md |

### theme.presets

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `theme.presets.*.effects` | `object` | No | — |
| `theme.presets.*.faces` | `object` | No | — |
| `theme.presets.*.faces.*.details` | `object[]` | No | — |
| `theme.presets.*.faces.*.details[].count` | `integer` | No | ≥ `0` · ≤ `32` |
| `theme.presets.*.faces.*.details[].fill` | `string` | No | — |
| `theme.presets.*.faces.*.details[].h` | `number` | Yes | ≤ `1` |
| `theme.presets.*.faces.*.details[].kind` | `string` | Yes | `inset`, `divider`, `slots`, `indicator` |
| `theme.presets.*.faces.*.details[].minSpacing` | `number` | No | Slots only: reduce decorative count to preserve this gap in face-local world units; one slot is the minimum. · ≥ `0` |
| `theme.presets.*.faces.*.details[].radius` | `number` | No | ≥ `0` · ≤ `0.5` |
| `theme.presets.*.faces.*.details[].radiusLimit` | `number` | No | Optional radius cap in face-local world units. · ≥ `0` |
| `theme.presets.*.faces.*.details[].stroke` | `string` | No | — |
| `theme.presets.*.faces.*.details[].strokeWidth` | `number` | No | ≥ `0` |
| `theme.presets.*.faces.*.details[].w` | `number` | Yes | ≤ `1` |
| `theme.presets.*.faces.*.details[].x` | `number` | No | ≥ `0` · ≤ `1` |
| `theme.presets.*.faces.*.details[].y` | `number` | No | ≥ `0` · ≤ `1` |
| `theme.presets.*.faces.*.fill` | `object` | No | — |
| `theme.presets.*.faces.*.strokes` | `object[]` | No | — |
| `theme.presets.*.palette` | `object` | No | — |
| `theme.presets.*.stroke` | `object` | No | — |
| `theme.presets.*.text` | `object` | No | — |

### theme.roleGeoms

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `theme.roleGeoms.*.d` | `number` | No | Iso world Y (depth) extent. |
| `theme.roleGeoms.*.h` | `number` | No | Iso world Z (height) extrusion. |
| `theme.roleGeoms.*.sides` | `integer` | No | Polygon sides (polygon shape only). |
| `theme.roleGeoms.*.w` | `number` | No | Iso world X extent. |

### theme.roles

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `theme.roles.*.effects` | `object` | No | — |
| `theme.roles.*.faces` | `object` | No | — |
| `theme.roles.*.faces.*.details` | `object[]` | No | — |
| `theme.roles.*.faces.*.details[].count` | `integer` | No | ≥ `0` · ≤ `32` |
| `theme.roles.*.faces.*.details[].fill` | `string` | No | — |
| `theme.roles.*.faces.*.details[].h` | `number` | Yes | ≤ `1` |
| `theme.roles.*.faces.*.details[].kind` | `string` | Yes | `inset`, `divider`, `slots`, `indicator` |
| `theme.roles.*.faces.*.details[].minSpacing` | `number` | No | Slots only: reduce decorative count to preserve this gap in face-local world units; one slot is the minimum. · ≥ `0` |
| `theme.roles.*.faces.*.details[].radius` | `number` | No | ≥ `0` · ≤ `0.5` |
| `theme.roles.*.faces.*.details[].radiusLimit` | `number` | No | Optional radius cap in face-local world units. · ≥ `0` |
| `theme.roles.*.faces.*.details[].stroke` | `string` | No | — |
| `theme.roles.*.faces.*.details[].strokeWidth` | `number` | No | ≥ `0` |
| `theme.roles.*.faces.*.details[].w` | `number` | Yes | ≤ `1` |
| `theme.roles.*.faces.*.details[].x` | `number` | No | ≥ `0` · ≤ `1` |
| `theme.roles.*.faces.*.details[].y` | `number` | No | ≥ `0` · ≤ `1` |
| `theme.roles.*.faces.*.fill` | `object` | No | — |
| `theme.roles.*.faces.*.strokes` | `object[]` | No | — |
| `theme.roles.*.palette` | `object` | No | — |
| `theme.roles.*.stroke` | `object` | No | — |
| `theme.roles.*.text` | `object` | No | — |

### theme.shapeGeoms

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `theme.shapeGeoms.*.d` | `number` | No | Iso world Y (depth) extent. |
| `theme.shapeGeoms.*.h` | `number` | No | Iso world Z (height) extrusion. |
| `theme.shapeGeoms.*.sides` | `integer` | No | Polygon sides (polygon shape only). |
| `theme.shapeGeoms.*.w` | `number` | No | Iso world X extent. |

### theme.shapes

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `theme.shapes.*.effects` | `object` | No | — |
| `theme.shapes.*.faces` | `object` | No | — |
| `theme.shapes.*.faces.*.details` | `object[]` | No | — |
| `theme.shapes.*.faces.*.details[].count` | `integer` | No | ≥ `0` · ≤ `32` |
| `theme.shapes.*.faces.*.details[].fill` | `string` | No | — |
| `theme.shapes.*.faces.*.details[].h` | `number` | Yes | ≤ `1` |
| `theme.shapes.*.faces.*.details[].kind` | `string` | Yes | `inset`, `divider`, `slots`, `indicator` |
| `theme.shapes.*.faces.*.details[].minSpacing` | `number` | No | Slots only: reduce decorative count to preserve this gap in face-local world units; one slot is the minimum. · ≥ `0` |
| `theme.shapes.*.faces.*.details[].radius` | `number` | No | ≥ `0` · ≤ `0.5` |
| `theme.shapes.*.faces.*.details[].radiusLimit` | `number` | No | Optional radius cap in face-local world units. · ≥ `0` |
| `theme.shapes.*.faces.*.details[].stroke` | `string` | No | — |
| `theme.shapes.*.faces.*.details[].strokeWidth` | `number` | No | ≥ `0` |
| `theme.shapes.*.faces.*.details[].w` | `number` | Yes | ≤ `1` |
| `theme.shapes.*.faces.*.details[].x` | `number` | No | ≥ `0` · ≤ `1` |
| `theme.shapes.*.faces.*.details[].y` | `number` | No | ≥ `0` · ≤ `1` |
| `theme.shapes.*.faces.*.fill` | `object` | No | — |
| `theme.shapes.*.faces.*.strokes` | `object[]` | No | — |
| `theme.shapes.*.palette` | `object` | No | — |
| `theme.shapes.*.stroke` | `object` | No | — |
| `theme.shapes.*.text` | `object` | No | — |

### theme.stroke

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `theme.stroke.color` | `any` | No | see reference/dsl-theme.md |
| `theme.stroke.dash` | `any` | No | see reference/dsl-theme.md |
| `theme.stroke.width` | `any` | No | see reference/dsl-theme.md |

### theme.text

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `theme.text.boxBg` | `any` | No | see reference/dsl-theme.md |
| `theme.text.boxBorder` | `any` | No | see reference/dsl-theme.md |
| `theme.text.color` | `any` | No | see reference/dsl-theme.md |
| `theme.text.family` | `any` | No | see reference/dsl-theme.md |
| `theme.text.orient` | `any` | No | see reference/dsl-theme.md |
| `theme.text.size` | `any` | No | see reference/dsl-theme.md |
| `theme.text.weight` | `any` | No | see reference/dsl-theme.md |

## Motion

[JSON Schema](/agent/schema/motion.schema.json)

For `pulse`, `progress`, `level`, `stack`, `sweep`, `state`, `lift`, `build`, `focus`, each step requires `node` and `duration_ms`. Omit `from`, `to` and `speed`. Other effects require `from` and `to`. Omit `node` and set exactly one of `duration_ms` and `speed`. The tables list unconditional requirements within each object.

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `scenes` | `scene[]` | Yes | items ≥ `1` · items ≤ `16` |
| `version` | `integer` | Yes | = `1` |

### scene

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `duration_ms` | `integer` | Yes | ≥ `200` · ≤ `120000` |
| `id` | `string` | Yes | — |
| `projection` | `string` | No | `iso`, `top` |
| `repeat` | `integer` | No | ≥ `-1` · ≤ `100` |
| `summary` | `string` | Yes | length ≥ `1` · length ≤ `240` |
| `title` | `string` | Yes | length ≥ `1` · length ≤ `240` |
| `tracks` | `track[]` | Yes | items ≥ `1` · items ≤ `32` |

### step

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `caption` | `string` | Yes | length ≥ `1` · length ≤ `240` |
| `chapter` | `string` | No | length ≥ `1` · length ≤ `240` |
| `color` | `string` | No | — |
| `duration_ms` | `integer` | No | ≥ `1` · ≤ `120000` |
| `face` | `string` | No | `top`, `left`, `right` |
| `from` | `string` | No | length ≥ `1` |
| `from_pct` | `integer` | No | ≥ `0` · ≤ `100` |
| `hold_ms` | `integer` | No | ≥ `0` · ≤ `120000` |
| `lift` | `integer` | No | ≥ `0` · ≤ `800` |
| `node` | `string` | No | length ≥ `1` |
| `result` | `string` | No | `ok`, `retry`, `failed` |
| `speed` | `integer` | No | ≥ `1` · ≤ `5000` |
| `state` | `string` | No | `waiting`, `degraded`, `failed`, `recovered`, `unknown`, `ready`, `draining` |
| `to` | `string` | No | length ≥ `1` |
| `to_pct` | `integer` | No | ≥ `0` · ≤ `100` |

### track

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `batch` | `integer` | No | ≥ `1` · ≤ `12` |
| `color` | `string` | No | — |
| `effect` | `string` | Yes | `dot`, `ring`, `diamond`, `cube`, `trace`, `dashes`, `pulse`, `progress`, `level`, `stack`, `sweep`, `state`, `lift`, `build`, `focus` |
| `id` | `string` | Yes | — |
| `size` | `integer` | No | ≥ `4` · ≤ `48` |
| `spacing_ms` | `integer` | No | ≥ `1` · ≤ `10000` |
| `start_ms` | `integer` | No | ≥ `0` · ≤ `119999` |
| `steps` | `step[]` | Yes | items ≥ `1` · items ≤ `128` |
| `tail_ms` | `integer` | No | ≥ `0` · ≤ `500` |
| `timeout_ms` | `integer` | No | ≥ `1` · ≤ `120000` |
| `wait_for` | `string[]` | No | items ≤ `31` |
