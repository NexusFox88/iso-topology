---
title: "Top-down or isometric: choose by what readers need to see"
sidebarTitle: "Why isometric?"
description: "Compare the same editable report-service model in top-down and isometric views. Check the work path, failure branch, labels and boundaries before choosing a projection."
---

Choose a projection after deciding what the reader needs to find. A top-down
view can make a path easy to follow; an isometric view can distinguish platforms
and layers. Both need readable labels and unambiguous arrows. [中文](../zh/concepts/why-isometric.md).

## Compare the same model

These two drawings use the reviewed report-service proposal from
[designing before Terraform](../guides/design-architecture-before-terraform.md).
Their sources contain the same six components, five edges, labels, colors and authored
positions. Only `canvas.projection` changes, from `iso` to `top`. The projected
shapes, routes and output bounds consequently differ. The current plan renderer
uses flat boxes, shared dark arrowheads and its own label sizing; it also omits
the isometric annotation above Client. Both drawings remain **unimplemented
proposals**. This compares native projections with identical source settings,
not pixel-identical typography or arrow shapes.

### Top-down

![Top-down view of the report proposal, with a normal work path and a failed-jobs branch](../assets/proposal-queue-reviewed-top.svg)

[Editable source](../assets/proposal-queue-reviewed-top.yaml) · [Full SVG](../assets/proposal-queue-reviewed-top.svg) · [PNG](../assets/proposal-queue-reviewed-top.png)

### Isometric

![Isometric view of the same report proposal, with identical components and relationships](../assets/proposal-queue-reviewed.svg)

[Editable source](../assets/proposal-queue-reviewed.yaml) · [Full SVG](../assets/proposal-queue-reviewed.svg) · [PNG](../assets/proposal-queue-reviewed.png)

## Try three reading tasks

View both at the size you will use in a document or slide. Ask a colleague to
answer these without your explanation:

At 320px wide, the plan preview's labels are too small for comfortable reading.
Open the full SVG for inspection; use a larger figure or a more focused view in
the final document. A visible arrow alone is not a readability pass.

| Task | Correct answer in both views | What to inspect |
| --- | --- | --- |
| Follow a successful job | Client → Report API → Queue → Worker → Reports | Every arrowhead and label stays visible along the path |
| Locate work that still fails after retries | Worker → Failed jobs, the orange branch | The branch is distinguishable and its destination is readable without relying on color alone |
| Find the API's VPC or the worker's availability zone | Those boundaries are not specified | Neither depth nor proximity should be mistaken for an infrastructure boundary |

The retry condition comes from the accompanying proposal, not from arrow
geometry. This small example has no platforms or stacked replicas, so it gives
isometric depth little additional information to convey. If the top-down view
is easier for your readers to follow, use it. These are inspection tasks, not
results from a timed user study or evidence that one projection is universally
faster to read.

For a deployment question, start with a [deployment view](../guides/choose-architecture-view.md)
that actually models hosts and instances. For a sequence question, show ordered
interactions. Changing a camera angle adds neither of those meanings.

## Make the choice on your own project

Open the latest saved project in [Studio](../guides/studio.md) and use the
**Iso / Plan** switch to inspect both projections. Ask your agent to export
both versions with identical content and styling. Keep a project copy before
changing the saved projection.

Check at the intended display size: can you read the labels, trace each path,
and identify the modeled boundaries? If both views are crowded, separate the
questions into focused views before trying more decoration. If one view has a
hidden arrow or ambiguous crossing, adjust placement or routing and inspect
both exports again.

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

Use [Studio](../guides/studio.md) for canvas and source adjustments, or [MCP tools](../agent/MCP.md) to let your agent validate and revise the drawing. To try a layered system, follow the [cloud architecture walkthrough](/guides/agent-isometric-cloud-architecture).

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
