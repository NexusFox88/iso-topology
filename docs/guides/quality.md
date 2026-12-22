---
title: "Validate, repair, and inspect a diagram"
sidebarTitle: "Validate and repair"
description: "Use structural checks, layout observations, bounded YAML repair, and visual review before publishing."
---

Use validation to find source problems, evaluation to understand layout, and a rendered image to judge communication. Each answers a different question.

## 1. Validate the source

```bash
isotopo validate input.yaml
```

Read each issue's severity, path and suggested correction. Exit 0 means no issues, 2 means warnings, and 3 means errors. Warnings can still indicate something a reader will find confusing.

## 2. Evaluate the layout

```bash
isotopo evaluate input.yaml
```

Review crossings, overlaps, tunnelling and composition findings. Open the affected region in the rendered image to decide whether it needs more room, a different route or a shorter label.

## 3. Repair supported defects

Keep your source under version control or make a copy, then:

```bash
isotopo repair input.yaml --compose --write
```

Source repair supports YAML. Review the changes and unresolved observations. Explicit waypoints and some geometric cases limit automatic repair. Continue with the revised source.

## 4. Inspect the actual output

```bash
isotopo render --report input.yaml ./out
isotopo snapshot input.yaml ./out
```

The snapshot needs a supported rasterizer. Open `topology.png` and inspect label fit, connections, arrow direction, and grouping at the intended display size. If rasterization is unavailable, open the SVG in a browser.

For a closer view of a part named `api`:

```bash
isotopo preview input.yaml ./api.svg api
```

A clean diagram can still send writes to the wrong database. [Check a proposed route against an approved project in CI](/articles/verify-architecture-diagram-changes) before publishing it.

## When you are ready to publish

Confirm that the diagram tells the intended story, the current source is saved, and remaining warnings are understood. A static SVG does not carry Studio's editing controls. See [publishing](../getting-started/05-publishing.md) and the [diagnostic contracts](../reference/diagnostics.md).
