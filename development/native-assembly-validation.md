# Native assembly validation

The optional `appearance.assembly` path adds bounded local geometry to existing
appearances. Ordinary nodes and authoritative imported meshes keep their existing
rendering and layout contracts. Saved executable recipe metadata stays inert.

## Reproduce

```sh
go run ./tools/bench-native-appearance -out tmp/native-assembly-review -width 960
```

The benchmark applies the same three generic recipes in authored node order to
three complete Data + AI graphs. It does not write positions, change labels or
ports, delete graph objects, or identify services by name. Source, full SVG,
portable project, observed report and per-object reading coverage are retained.
The standalone vocabulary example demonstrates capabilities; it is not the
complex-graph acceptance test.

## Acceptance contract

- Ordinary-node goldens and old imported-model regressions remain unchanged.
- Native dimensions recompile proportions, fixed thickness, insets and repeats.
  Invalid assemblies and invalid edits fail without overwriting the source.
- Mesh surfaces, physical docking and visibility share the same triangles.
  Convex coverage merges must preserve holes and disconnected islands. Cached
  geometry is copied on read; actual geometry/material values participate in keys.
- Coplanar native parts use authored paint order within numerical depth tolerance.
  Shadow samples account for receiver-plane slope; a convex object must not cast
  striped shadows on its own exposed surface.
- Matte and soft finishes, highlights and local surface shadows are independent
  of physical docking. Material-only edits retain accepted positions.
- A detail view requires known text metrics, a minimum 12px font em at the target
  width, a bounded displayed height, and no unresolved coverage or critical
  visibility defect. Coverage includes original connection indexes, including
  parallel edges. A false `complete` value must be surfaced, never hidden.
- Saving and reopening must retain source, layout state, graph identities and
  the render. Studio's existing resize, pan, undo/redo and save flows remain.

## What this does not claim

A readable detail bundle does not certify the dense overview at 960px. Existing
whole-graph crossings, tunnels and small text remain separately reported; the
complete overview and project are never replaced with a simplified graph.

Native assembly parts are bounded solid convex primitives, not a general CSG
language. Surface shadows are within a node, not scene-wide ground shadows.
Native geometry is an embedded lossless raster in SVG; labels and connections
remain vector. Unknown font metrics, global annotations and unsupported face
content do not receive a false readability certificate. Structured face tables
continue to use ordinary shapes. Imported GLB materials are not rewritten by
native finish settings.

## Recorded release-candidate results (2026-12-12)

At 960px, generic rich assemblies retained all 20/20/19 atomic nodes and
25/27/28 connections in agent-runtime, streaming-lakehouse and disaggregated-
inference. Complete same-source reading coverage used 22/26/25 detail views.
These counts describe coverage, not a compact presentation claim.

Both the basic and rich native assembly variants passed sequential rename, width
and material edits on the same three graphs. Material changes moved no nodes;
saving/reopening moved no nodes; final reading coverage stayed complete. Real
Studio editing, undo/redo and refresh retained 19 nodes and 28 connections. The
existing Studio regression suite passed 85/85 checks. A real stdio MCP client
produced the complete graph, unchanged source, portable project and a complete
reading bundle through `iso_design`.

Native-rich full overviews still reported crossings/tunnels (12/4, 2/1, 18/4 in
these candidates). They are not marked readable at 960px. Whole-graph routing is
an independent remaining improvement; no objects or defects were suppressed to
certify the supplemental details. Runtime figures from concurrent local runs
are observations, not a p95 performance guarantee.
