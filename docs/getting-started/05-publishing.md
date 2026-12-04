---
title: "Add an architecture diagram to your GitHub README"
sidebarTitle: "README diagrams & export"
description: "Create a GitHub README architecture diagram without installing anything. Edit a service template, download SVG and YAML, and keep the diagram current in Git."
keywords: ["GitHub README architecture diagram", "editable architecture diagram template", "SVG diagram for README", "architecture diagram YAML"]
canonical: "https://iso-topology.mintlify.site/getting-started/05-publishing"
"og:title": "A system map for your README — iso-topology"
"og:description": "Open a template, make one edit, and take an SVG plus editable source into your repository. No account or installation."
"og:image": "https://iso-topology.mintlify.site/assets/readme-starter.png"
---

Give someone a map of your project before asking them to read the code. Start with
**Client → API → Database**, replace the names with yours, and put the result in
your README. You keep both the image and its editable source.

<Card title="Make your README diagram" icon="arrow-up-right-from-square" href="https://nexusfox88.github.io/iso-topology/?example=service&task=readme&utm_source=docs&utm_medium=task&utm_campaign=readme-first-export">
  Open the service template in your browser. No account, installation, or AI assistant required.
</Card>

![A small service architecture: Client sends a request to API, and API connects to Database.](/assets/readme-starter.png)

[Get the editable YAML](/assets/readme-starter.yaml) · [View the full-size SVG](/assets/readme-starter.svg)

## 1. Make the example yours

The playground opens the same three-component service as the template above.
Select **API** under **Component**, change **Label** to your service name, and
choose **Apply label**. Check that the preview shows your new name and that both
arrows still express the relationships you intend.

Try **Top-down** if that view is clearer for your README. This is a small logical
example, not a diagram discovered from your repository. Remove or change any
component that does not belong to your system.

## 2. Export the image and its source

Under the preview, choose **Download SVG** and **Save editable YAML**. Your browser
downloads `architecture.svg` and `architecture.yaml`.

Both exports use the current successfully rendered source. If you edit again,
export both files again; the earlier downloads do not update themselves. The
playground disables exports while the preview is stale or the source is invalid.

## 3. Add the diagram to your README

Put both files in a `docs/` folder at the root of your repository:

```text
README.md
docs/
  architecture.svg
  architecture.yaml
```

Add this to the root `README.md`, or use **Copy Markdown** in the playground:

```markdown
![Service architecture](docs/architecture.svg)
```

Replace the alt text with a short description of your system. Commit the README,
SVG, and YAML together, then open the README on GitHub and check the image.
If your README lives in another folder, adjust the relative image path accordingly.

## 4. Keep the next change editable

Return to the playground, choose **Open file**, and select your saved
`architecture.yaml`. Change a label or connection, export again, and replace the
two files in your repository. Keeping the YAML is what makes the next revision
editable; uploading the SVG alone does not restore the source. YAML stores the
architecture. To preserve the current layout as well, choose **Save project** in
the source panel and keep `architecture.isotopo.json`; use **Open file** to reopen
that project. A fresh layout from YAML can differ from a saved project.

For a local editor, [install the CLI](/getting-started/01-install), then run:

```bash
isotopo serve docs/architecture.yaml
```

To create a fresh designed SVG from the same architecture source:

```bash
isotopo design docs/architecture.yaml ./out
```

Copy `out/topology.svg` to `docs/architecture.svg`. For ongoing maintenance,
[automate the render in GitHub Actions](#keep-a-readme-diagram-current-with-ci).
CI can keep your YAML and SVG aligned; a reviewer still needs to check whether the
YAML describes the application correctly.

## Is this the right tool for your README?

Use this workflow when you want an isometric or top-down illustration and an
editable source file in Git. If a simple diagram rendered directly from a Markdown
code block already meets your needs, that may be less work. [Compare the available
diagram workflows](/guides/open-source-architecture-diagram-tools).

The browser playground runs locally in the tab and makes no model calls. The engine is downloaded once when the workspace opens. It accepts YAML up to 40 nodes /
64 KiB and does not support external image URLs. Use [local Studio](/guides/studio)
for the broader editing workflow. A diagram is not saved into your repository
until you download and commit it.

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
