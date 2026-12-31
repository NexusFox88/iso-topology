---
title: "Add an architecture diagram to your GitHub README"
sidebarTitle: "README diagrams & export"
description: "Edit a local diagram in Studio, export SVG, and keep its source beside the image in Git."
keywords: ["GitHub README architecture diagram", "editable architecture diagram template", "SVG diagram for README", "architecture diagram YAML"]
canonical: "https://iso-topology.beauty/getting-started/05-publishing"
"og:title": "A system map for your README — iso-topology"
"og:description": "Edit in local Studio and keep an SVG plus editable source in your repository."
"og:image": "https://iso-topology.beauty/assets/readme-starter.png"
---

Keep a picture of your architecture beside its editable source. This workflow uses the installed CLI and local Studio. If this is your first diagram, complete the [local quickstart](/quickstart) first.

[Download the service example YAML](/assets/readme-starter.yaml) · [View its SVG](/assets/readme-starter.svg)

The optional example depicts a client, an application API and a database. These are objects in the drawing, not services or API credentials needed to use iso-topology. You can instead use your own saved YAML.

![A sample service with three connected components.](/assets/readme-starter.png)

## 1. Make the example yours

Save the downloaded source as `architecture.yaml` in your working folder. With the [CLI installed](/getting-started/01-install), run:

```bash
isotopo studio architecture.yaml
```

Open the local URL printed in the terminal. Select a node and change **Display name** in **Properties**; press Enter to apply it. Check the label and connections. Accepted edits save back to `architecture.yaml`; confirm **Auto-saved to file** before continuing.

The **2.5D Isometric / Top view** control changes the preview. Choose the view that suits your documentation, and review the diagram before exporting.

## 2. Export the image and its source

Choose **Export → SVG image**. Save or rename the download as `architecture.svg`. Keep the current `architecture.yaml` beside it. For a portable source-and-layout copy, follow [the Studio project workflow](/guides/studio#keep-automatic-layout-through-edits); **Export → Project file** is available when a project is open.

After another edit, export the SVG again. Saving source does not update an earlier exported image. Exports wait for the latest accepted preview; fix an invalid draft before publishing.

## 3. Add the diagram to your README

Put the source and SVG in a `docs/` folder at the root of your repository:

```text
README.md
docs/
  architecture.svg
  architecture.yaml
```

Add this to the root `README.md`:

```markdown
![Service architecture](docs/architecture.svg)
```

Replace the alt text with a description of your system. Commit the README, SVG and YAML together, then check the image on GitHub. If the README lives elsewhere, adjust the relative image path.

## 4. Keep the next change editable

From the repository root, reopen the saved source:

```bash
isotopo studio docs/architecture.yaml
```

Make the next edit and export a new SVG to replace `docs/architecture.svg`. Retain a project file if you want to carry its layout state into the next session; open it with `isotopo studio path/to/project.isotopo.json`. SVG alone cannot restore an editable project.

To create a fresh designed SVG from the source instead:

```bash
isotopo design docs/architecture.yaml ./out
```

Copy `out/topology.svg` to `docs/architecture.svg`. A fresh design can differ from a manually edited composition. [Automate the render in GitHub Actions](#keep-a-readme-diagram-current-with-ci) when the source should drive publication; still review the meaning of the architecture and the exported drawing.

## Is this the right tool for your README?

Use this workflow for an isometric or top-down drawing with editable source in Git. If a Markdown diagram already meets your needs, [compare the available workflows](/guides/open-source-architecture-diagram-tools). Studio runs locally; publishing to GitHub is a separate action that you control.

## Other export formats and destinations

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

If a reviewer needs to trace a line through a crossing, [send an offline reader with both views](/guides/share-a-diagram) alongside the image.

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

Try renaming API in the source, inspect the PR artifact, then merge and check the updated README. This reference repository is maintained by the iso-topology project.
