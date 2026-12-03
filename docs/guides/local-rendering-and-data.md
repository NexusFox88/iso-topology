---
title: "Local architecture diagrams: offline use and data boundaries"
sidebarTitle: "Local rendering and data"
description: "Understand what stays local in the CLI, Studio, browser playground and MCP workflow, including external assets, model clients and exported files."
---

iso-topology renders diagram source locally without an account or model API key. That does not make every surrounding workflow offline: downloading tools, loading the hosted playground, using external image URLs, or calling a hosted model introduces separate network activity. [Read in Chinese](../zh/guides/local-rendering-and-data.md).

## Which part handles the source?

| Entry point | Where the diagram is processed | Network or persistence boundary |
|---|---|---|
| `isotopo render` | The local Go process parses and renders the supplied document. | Install the binary and required resources first. Custom HTTP images can introduce external requests. |
| `isotopo serve` | The local server and browser provide Studio. | The server binds to `localhost`; parseable edits save to the bound input file. Do not treat the editing session as a temporary preview. |
| Hosted browser playground | A Web Worker runs the Go/WASM engine in the tab. | The browser downloads the app and engine. Diagram source is not uploaded by the playground; supported assets are bundled. Export files to retain your work. |
| Local MCP server | A local process receives tool calls through standard input/output. | The AI client chooses what context and tool results it sends to its model provider. Local MCP transport does not determine that client's policy. |
| Published SVG, YAML or feedback | Wherever you deliberately publish or send the files. | A public repository, article or GitHub issue makes the submitted material available to its readers. |

These are implementation boundaries, not a compliance certification or a promise about third-party clients, browser extensions or hosting providers.

## Can I draw without an LLM API key?

Yes. Write the source yourself, use Studio, or try the [browser playground](https://nexusfox88.github.io/iso-topology/). Rendering, source validation and geometric diagnostics do not require model inference. An optional agent can author or modify the source, but its credentials and hosting belong to the selected agent environment.

If your requirement is that application code never reaches a hosted model, choose and configure the code-reading environment accordingly. Connecting a local drawing tool to a cloud model does not by itself meet that requirement.

## What is needed for offline use?

For a local SVG workflow, prepare the installed renderer, source and resources before disconnecting. Use bundled icons or resources whose availability you have checked. Inspect custom image references rather than assuming a local YAML file contains everything needed to display the result.

```bash
isotopo render architecture.yaml ./out
```

Core SVG rendering does not require a browser. [PNG snapshots](../getting-started/05-publishing.md) require a supported external rasterizer, and PDF conversion uses external tooling. Fonts and the destination SVG viewer can affect appearance, so check the actual output you plan to deliver.

The hosted playground is an installation-free trial, not a guaranteed offline-installed application. Its initial compressed engine download is approximately 9 MB, and it supports YAML up to 40 nodes / 64 KiB. Do not rely on a browser cache as an offline deployment contract.

## What should I retain or share?

Keep your authoring source for subsequent edits, and export SVG for readers. If an agent needs to continue after a Studio edit, have it read the saved file again. A stale copy from the conversation may overwrite newer decisions.

Before publishing a sample or a troubleshooting issue, inspect the content being shared: service labels, internal hostnames, custom asset URLs, comments and source copies can all contain information beyond the visible picture. Share a reduced reproduction when that is sufficient to explain the problem.

For private team use, keep the source and exports in the storage location chosen by the team. The tool does not decide repository visibility or override the sharing policy of your documentation platform.

[Features and limits](../concepts/features-and-limits.md) · [MCP setup](../agent/MCP.md) · [Export and publish](../getting-started/05-publishing.md)
