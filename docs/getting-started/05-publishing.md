---
title: "Export and publish a diagram"
sidebarTitle: "Export and publish"
description: "Publish static SVG, create PNG snapshots, and keep the editable source with the image."
---

Keep the source and deliver the format your reader needs. SVG is the native vector output; PNG is useful when the destination does not accept SVG.

<span id="markdown-github-/-notion-/-obsidian" />
<span id="html" />
<span id="docs-sites-mkdocs-/-docusaurus-/-mintlify" />

## SVG for documentation and websites

```bash
isotopo render input.yaml ./out
```

Open `out/topology.svg` and inspect it. Reference it from Markdown:

```markdown
![Service architecture](./out/topology.svg)
```

For HTML, use `<img src="out/topology.svg" alt="Service architecture" />`. Commit the source alongside the image so architecture changes remain reviewable.

<span id="slides" />

## PNG for slides and visual review

```bash
isotopo snapshot input.yaml ./out
```

The snapshot command writes `topology.png` through an installed rasterizer. Inspect the error message if none is available. A straightforward macOS setup is `brew install resvg`; on other systems install a supported rasterizer through its official distribution.

Studio's PNG export uses the browser and captures the current rendered view. CLI snapshot and browser export are different rendering paths; inspect the result at its intended size.

Slide tools differ in SVG support. Use PNG when direct SVG import is unavailable, or verify the imported vector image in your destination application.

## PDF through an external converter

There is no native `isotopo export-pdf` command. With Inkscape installed:

```bash
inkscape out/topology.svg --export-type=pdf --export-filename=out/topology.pdf
```

Check fonts and effects in the resulting PDF. External converters have their own installation and rendering behavior.

<span id="per-element-embeds" />

## Per-element images

The render directory contains `nodes/<id>.svg` for individual parts. Use these in a tutorial when you need to explain one service without repeating the entire architecture.

<span id="llm-context" />
<span id="re-rendering-after-editing" />
<span id="next" />

## Keep editing

The renderer writes a source copy as `topology.yaml`, `topology.d2` or `topology.json`. Keep your authored source in a stable location, then render it again after changes.

`topology.html` is a static preview when opened from disk. Run `isotopo serve input.yaml` for live editing. In serve mode, source edits automatically save to the bound input; the exported SVG itself remains static.

[Output files](../reference/output-layout.md) · [Quality checks](../guides/quality.md) · [Studio](../guides/studio.md)

## Keep a README diagram current with CI

The [working CI example repository](https://github.com/NexusFox88/iso-topology-diagrams-example)
keeps `architecture.yaml` beside `docs/architecture.svg`. Its workflow builds a
pinned renderer, renders every source change and uploads the SVG for pull-request
review. On `main`, it commits the regenerated image so the README follows the
source. Fork pull requests never push changes; protected branches may require a
normal reviewed commit instead of the bot update.

Try renaming API in the source, inspect the PR artifact, then merge and check the
updated README. This maintainer-created reference demonstrates the workflow; it
is not evidence of adoption by another project.
