---
title: "Why isometric architecture diagrams?"
sidebarTitle: "Why isometric?"
description: "When to use isometric diagrams as code, how D2 and YAML layouts differ, and the tradeoffs of the renderer."
---

[What is iso-topology? CLI, MCP and Studio](/concepts/what-is-iso-topology) · [Draw editable 2.5D cloud diagrams with an agent](/guides/agent-isometric-cloud-architecture)


Isometric architecture diagrams use depth to distinguish groups, replicas and
layers. iso-topology generates these diagrams from version-controlled text, so
you can revise the architecture without redrawing every shape.

## When the extra dimension helps

- **Groups:** a shared platform can represent a cluster, service boundary or data tier.
- **Replicas:** stacked shapes make multiple instances visible.
- **Presentation:** face colors, icons and reusable styles provide a visual vocabulary
  for documentation and design reviews.

Depth also creates occlusion. A tall node can hide another node or a connector.
Use validation, visual inspection and the optional top-down projection to check
that the result communicates the relationships you intended.

## Choose a source format

| Input | How placement works | When to use it |
|---|---|---|
| D2 | Dagre or ELK lays out a graph before translation | Start with nodes and edges |
| YAML | Automatic container layouts, relative placement, or explicit world coordinates | Control groups, geometry, themes and connectors |
| JSON | The same composition model as YAML | Generate scenes from another program |

YAML and JSON support `layout` modes such as `auto`, `row`, `column`, `grid` and
`ring`. Relative `place` constraints describe relationships between parts.
Explicit coordinates and connector waypoints remain available when you need them.
See [YAML and JSON](../reference/dsl-yaml.md) for the exact fields.

All three inputs become a shared document model. The isometric and top-down
renderers use the scene's layout and styles, but produce different projections.

## Keep the source with the architecture

The DSL is the editable record. Commit it alongside the project; optionally commit
SVG output too. Generated SVG lets readers view the diagram without installing the
renderer, while the source lets reviewers inspect changes to nodes and relationships.

[Studio](../guides/studio.md) provides a local visual editor for source and canvas
adjustments. [MCP tools](../agent/MCP.md) let an agent discover supported fields,
validate a candidate, evaluate its layout and render it. These tools provide
feedback, not a guarantee that an architecture is correct or every diagram is readable.

## Tradeoffs

- **Fixed projection:** this is 2.5D isometric or top-down output, not a freely
  navigable 3D scene with perspective.
- **A defined geometry model:** built-in shapes and parameterized custom polygon
  paths cover supported cases. See the generated [capabilities](../agent/CAPABILITIES.md)
  for the current catalog; adding a new rendering behavior may require Go changes.
- **Static deliverables:** exported SVG is a static diagram. Studio's editing
  interactions are separate from the exported image.
- **Bounded automatic repair:** explicit routing intent is protected, and some
  geometric observations remain unresolved. Inspect output before publishing.
- **Runtime dependencies:** core SVG generation is local Go code. PNG/PDF export
  uses additional rendering tools, described in [publishing](../getting-started/05-publishing.md).

For the current interfaces and limitations, see [Features and limits](./features-and-limits.md).
