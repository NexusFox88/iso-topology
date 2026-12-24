---
title: Sample sources
description: Find example scenes and individual shapes in the golden-tested fixture collection.
---

## One network project, two projections

[Download the leaf-spine project](https://iso-topology.beauty/assets/solutions/fabric.isotopo.json). Use `isotopo render --projection top` for the flat topology and `--projection iso` for the same network in 2.5D. [Run both commands and compare two proposed edits in Git](https://github.com/NexusFox88/iso-topology/tree/main/samples). [Inspect the two views](https://iso-topology.beauty/solutions/data-center-network).

## Source fixtures

Generated from `samples/*/*/input.*` header comments — run
`go run ./tools/gen-docs` to refresh. Every fixture is a
golden-tested, copy-paste-ready example; `expected.svg` next to
each input is the rendered output.

Reading order for agents: start with the fixture whose
description matches your task, imitate its structure, then check
[`RECIPES.md`](./RECIPES.md) for the primitive-level grammar.

## samples/node

| Fixture | Demonstrates |
|---|---|
| [`array2d`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/array2d/input.yaml) | (no header comment) |
| [`array3d`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/array3d/input.yaml) | (no header comment) |
| [`circle`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/circle/input.yaml) | circle — the iso sphere: one ball with equator shading and a top label. |
| [`cloud`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/cloud/input.yaml) | cloud — free-form rounded outline for external systems; no per-face palette. |
| [`cloud-styled`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/cloud-styled/input.yaml) | cloud-styled — the cloud's style surface: a top-face icon (box-family anchor/scale semantics on the inscribed content rect) plus linear gradients on the … |
| [`composite`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/composite/input.yaml) | composite — a stat card built from three primitives sharing one bbox. |
| [`custom-path`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/custom-path/input.yaml) | (no header comment) |
| [`cylinder`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/cylinder/input.yaml) | cylinder — the database/queue primitive: elliptical top, curved side wall. |
| [`effect-pipeline`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/effect-pipeline/input.yaml) | (no header comment) |
| [`faces-demo`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/faces-demo/input.yaml) | (no header comment) |
| [`group`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/group/input.yaml) | group — a low-extrusion translucent substrate that wraps nested parts. |
| [`hexprism`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/hexprism/input.yaml) | (no header comment) |
| [`iso-text`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/iso-text/input.yaml) | iso_text — flat text panel (near-zero extrusion); good for titles and captions. |
| [`person`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/person/input.yaml) | person — human actor: sphere head tangent to a hemispherical dome body. |
| [`person-effects`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/person-effects/input.yaml) | person-effects — the person shape speaking the box family's style vocabulary: a body gradient (topGradient shades both dome halves; left/ rightGradient … |
| [`prism-walls`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/prism-walls/input.yaml) | prism-walls — v3.12 showcase: the prism family speaks the box's wall vocabulary. |
| [`rack`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/rack/input.yaml) | (no header comment) |
| [`rectangle`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/rectangle/input.yaml) | rectangle — the bread-and-butter iso box: three faces, top label, extrusion h. |
| [`wedge`](https://github.com/NexusFox88/iso-topology/blob/main/samples/node/wedge/input.yaml) | (no header comment) |

## samples/topology

| Fixture | Demonstrates |
|---|---|
| [`ai-platform`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/ai-platform/input.yaml) | ai-platform: maintained architecture example with matte materials. |
| [`auto-flow`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/auto-flow/input.yaml) | (no header comment) |
| [`bodyocc-hidden-node`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/bodyocc-hidden-node/input.yaml) | WS-H demo — body-vs-body occlusion, the "node fully hidden" class. |
| [`bodyocc-partial-shadow`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/bodyocc-partial-shadow/input.yaml) | WS-H demo — body-vs-body occlusion, the partial-burial class. |
| [`cjk-screen-label`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/cjk-screen-label/input.yaml) | cjk-screen-label — regression golden for rune-aware text metrics. |
| [`clickhouse-hub`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/clickhouse-hub/input.yaml) | clickhouse-hub: maintained architecture example with matte materials. |
| [`data-fabric`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/data-fabric/input.yaml) | data-fabric: maintained architecture example with matte materials. |
| [`depthsort-author-order`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/depthsort-author-order/input.yaml) | depthSort acceptance 2 — author order deliberately reversed. |
| [`depthsort-cross-group`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/depthsort-cross-group/input.yaml) | depthSort acceptance 1 — cross-group projection overlap. |
| [`devtool-pipeline`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/devtool-pipeline/input.yaml) | devtool-pipeline: maintained architecture example with matte materials. |
| [`duckdb-handdrawn`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/duckdb-handdrawn/input.yaml) | DuckDB — classic hand-drawn data architecture (sketch / whiteboard feel). |
| [`eval-route-mixed`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/eval-route-mixed/input.yaml) | eval-route-mixed — WS-E evaluation fixture: one scene that draws all three connector routings (orthogonal / straight / bezier). |
| [`group-content`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/group-content/input.yaml) | (no header comment) |
| [`lakehouse-agent`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/lakehouse-agent/input.yaml) | lakehouse-agent: maintained architecture example with matte materials. |
| [`langchain-app`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/langchain-app/input.yaml) | langchain-app: maintained architecture example with matte materials. |
| [`microservice`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/microservice/input.d2) | microservice — minimal .d2 auto-layout path: person → services → database. |
| [`node-design-system`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/node-design-system/input.yaml) | A procedural design system. |
| [`plan-view-2d`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/plan-view-2d/input.yaml) | 2D top-down (plan) view — projection declared in the scene's own canvas, so `isotopo render` and the golden test both render it flat. |
| [`platform-board`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/platform-board/input.yaml) | platform-board: maintained architecture example with matte materials. |
| [`rag-pipeline`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/rag-pipeline/input.yaml) | rag-pipeline: maintained architecture example with matte materials. |
| [`repair-route-crossing`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/repair-route-crossing/input.yaml) | WS-G demo — the routing actuator's CROSSING class. |
| [`repair-route-tunnel`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/repair-route-tunnel/input.yaml) | Historical routing-repair demonstration. |
| [`structured-nodes`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/structured-nodes/input.yaml) | Content supplies the dimensions; the engine chooses every position. |
| [`technical-system`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/technical-system/input.yaml) | Shapes carry architectural roles; geometry and material come from one system. |
| [`theme-clean-light`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/theme-clean-light/input.yaml) | (no header comment) |
| [`theme-clickhouse-dark`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/theme-clickhouse-dark/input.yaml) | (no header comment) |
| [`theme-handdrawn-paper`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/theme-handdrawn-paper/input.yaml) | (no header comment) |
| [`theme-navy-glass`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/theme-navy-glass/input.yaml) | (no header comment) |
| [`training-compute`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/training-compute/input.yaml) | training-compute: maintained architecture example with matte materials. |
| [`vpc-boundary`](https://github.com/NexusFox88/iso-topology/blob/main/samples/topology/vpc-boundary/input.yaml) | (no header comment) |
