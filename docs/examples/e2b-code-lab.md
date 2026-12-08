---
title: "E2B code execution lab"
description: "Run agent code inside a sandbox and collect results."
sidebarTitle: "E2B sandbox"
mode: "wide"
---

[Use with your agent](/guides/start-from-gallery#e2b-code-lab) · [Editable template](/assets/gallery/e2b-code-lab.yaml) · [Full SVG](/assets/cases/e2b-code-lab.svg) · [PNG](/assets/cases/e2b-code-lab.png)

![E2B code execution lab: Run agent code inside a sandbox and collect results.](/assets/cases/e2b-code-lab.svg)

## Read the architecture

The host agent calls the Code Interpreter SDK. Code executes inside the E2B sandbox, using its packages and working files. The template determines the starting environment. The result platform contains returned charts and files that the host can collect.

The sandbox boundary is the important division: the host selects work, the sandbox executes it, and the host handles results. Package tiles represent an environment, not independently deployed workers. Define the sandbox lifecycle and any file upload/download operations when adapting this view.

Source: [E2B documentation](https://docs.e2b.dev/). This example was reviewed against the public documentation on December 8, 2026.

## Visual construction

An amber translucent floor encloses a tall execution module, a package array and layered files. Cool blue host and result modules sit outside it. Only side faces and the enclosure use transparency on file stacks, keeping their top captions crisp.

The figure is rendered from editable source with iso-topology. See [materials and themes](/reference/dsl-theme) and [node geometry](/reference/shapes-geometry) to adapt the treatment.

## Make the next change

Paste the [case-specific request](/guides/start-from-gallery#e2b-code-lab) into your coding agent. It includes installation, the source download and a concrete edit:

> Add a dataset upload and a generated chart to this E2B workflow. Keep agent orchestration outside the sandbox and code, packages, shell and working files inside. Preserve the amber glass containment floor.

Or [install the CLI](/getting-started/01-install), download the template above and run:

```bash
isotopo validate e2b-code-lab.yaml
isotopo render e2b-code-lab.yaml ./out-e2b-code-lab
isotopo serve e2b-code-lab.yaml
```

Review the SVG, save the edited source and reopen the project before exporting your final image. [Studio editing](/guides/studio) explains how to continue with the saved file.

[Explore a repository-to-preview workflow with Daytona](/examples/daytona-dev-workspace).

[Explore all architecture cases](/gallery) · [Start from a template](/guides/start-from-gallery)