---
title: "Style labels, icons, and themes"
sidebarTitle: "Themes, labels and icons"
description: "Create a coherent diagram with a shared palette, reusable presets, and readable labels."
---

Choose one accent color and one visual focus. Apply shared styles through the theme, then override only the parts that need emphasis.

## Change the whole palette

In the [read replica project](/assets/read-routing/replica.isotopo.json), follow the green reporting read independently from the purple write and replication paths. Check that labels still distinguish the two roles without color.

The [complete starter](../assets/first-diagram.yaml) uses this theme:

```yaml
theme:
  palette: {top: "#EBEDFF", left: "#8298E1", right: "#B1BFF7"}
  stroke: {color: "#253F7F", width: 1.6}
  text: {family: Source Sans Pro, weight: "600", size: 30, color: "#172951"}
```

Replace those colors together, render, and inspect text contrast. The documentation site's theme does not control the diagram's canvas.

## Reuse a preset

```yaml
theme:
  presets:
    service:
      palette: {top: "#FFFFFF", left: "#DCE4DE", right: "#B8CDC1"}
      stroke: {color: "#52635B", width: 1}
```

This is a theme fragment. Reference it on a part with `preset: service`. Use one preset for repeated services and a separate local style for the core component.

## Add a meaningful icon

Set `icon: "iso://glyph/cpu"` on a part, or select a reference from the [icon catalog](../agent/ICONS.md). Built-in assets are bundled. Remote image URLs may require network access; local files are embedded during rendering.

Keep labels short. For longer descriptions, use screen-oriented text or annotations rather than shrinking every label. Inspect the exported image at the size readers will actually see.

## Understand overrides

Theme defaults, per-shape defaults, semantic roles, presets, and local styles participate in resolution. Consult the [theme reference](../reference/dsl-theme.md) for the full cascade. An unset value can inherit; it does not always mean a feature is disabled.

[Scene design](./scene-design.md) explains composition, hierarchy, and restrained effects.

## Try the project locally

Save the starter as `first-diagram.yaml` and check the result at the intended reading width.

```bash
isotopo render first-diagram.yaml preview
```

## Try a change on a copy

<a id="edit-databricks"></a>

**Databricks** · [`databricks.isotopo.json`](/assets/plates/databricks.isotopo.json)

Give Unity Catalog a stronger outline than the compute nodes.

<a id="edit-snowflake"></a>

**Snowflake** · [`snowflake.isotopo.json`](/assets/plates/snowflake.isotopo.json)

Make the approved views stand out from the reporting clients.
