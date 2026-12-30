---
title: "Build and refine a diagram from YAML"
sidebarTitle: "Drawing basics"
description: "Start with three nodes, arrange them, inspect a route and publish a readable drawing."
---

Use D2 for a short graph, YAML for hands-on editing and source repair, or JSON for generated data. For a new design run `isotopo design input.yaml out`. Keep `project.isotopo.json` with the SVG so you can continue from the accepted layout.

![Default design without explicit coordinates](/assets/default-design.svg)

[Source](/assets/default-design.yaml) · [Reusable node families](/assets/node-design-system.svg) · [Structured content](/assets/structured-nodes.svg)

## Start with a complete file

Save the [three-node example](/assets/first-diagram.yaml) as `input.yaml`.

```bash
isotopo render input.yaml ./out
isotopo serve input.yaml
```

Edit a label, wait for the save and reopen the file. For a larger example start with a [gallery project](/gallery).

## Pick a layout

| Intent | Declaration |
|---|---|
| Follow the graph | `layout: {mode: auto}` |
| Arrange a row | `layout: {mode: row, gap: 2}` |
| Build a grid | `layout: {mode: grid, cols: 3}` |
| Place a central hub first | `layout: {mode: ring}` |
| Pin a relationship | `place: {rightOf: api, gap: 2}` |

Give a group its own parts and let it grow around them. Gaps are measured in grid units.

## Connect and style the parts

Connect stable IDs. Use `orthogonal` along the isometric axes and try `orthogonal2` for obstacle avoidance. Manual ports and waypoints constrain automatic repair. At the same height, automatic endpoints allow clear straight or single-turn paths. Inspect the [microservices example](/examples/microservices).

Use theme defaults and named presets for peers. Keep labels short and give each silhouette a consistent meaning.

## Check before publishing

Save a copy before using `--write`.

```bash
isotopo validate input.yaml
isotopo evaluate input.yaml
isotopo repair input.yaml --compose --write
isotopo render --report input.yaml ./out
isotopo snapshot input.yaml ./out
```

## Make the text readable

Choose overview, explanation or deployment to set the reading width. Project files retain the purpose and width after edits. Use `content.layout: panel` for a readable body or `faces` for side-face content. Explicit sizes take precedence. Place detailed notes next to a cylinder to keep its silhouette.

![Measured service panels](/assets/content-services.svg)

[Full SVG](/assets/content-services.svg) · [YAML](/assets/content-services.yaml)

At 576 pixels or less, use the image as an overview and open the full SVG for details. Try a longer label and one new node before accepting the result.

[Formats](/guides/choose-format) · [Layout](/guides/layout) · [Theme](/reference/dsl-theme) · [Export](/getting-started/05-publishing)
