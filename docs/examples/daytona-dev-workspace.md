---
title: "Daytona development workspace"
description: "Restore a workspace, run a process and share a preview."
sidebarTitle: "Daytona workspace"
mode: "wide"
---

[Use with your agent](/guides/start-from-gallery#daytona-dev-workspace) · [Editable template](/assets/gallery/daytona-dev-workspace.yaml) · [Full SVG](/assets/cases/daytona-dev-workspace.svg) · [PNG](/assets/cases/daytona-dev-workspace.png)

![Daytona development workspace: Restore a workspace, run a process and share a preview.](/assets/cases/daytona-dev-workspace.svg)

## Read the architecture

A snapshot supplies the starting workspace. The agent uses the SDK to manage files and processes; the repository feeds a process session and tests. A running app exposes port 3000. A signed preview gives a reviewer access to that port, while test artifacts are collected separately.

Use a signed preview for sharing access: it is port-specific and expires. The standard preview token is sandbox-wide and should stay with the application that manages the sandbox. The diagram shows a development workflow, rather than Daytona's internal control plane.

Source: [Daytona preview URLs](https://www.daytona.io/docs/en/preview/). This example was reviewed against the public documentation on December 8, 2026.

## Visual construction

Pale ceramic surfaces, dark captions and cyan side faces give this workspace a brighter industrial treatment. Warm modules mark lifecycle inputs and external outputs. The hexagonal test module and raised process body make the two branches easy to distinguish.

The figure is rendered from editable source with iso-topology. See [materials and themes](/reference/dsl-theme) and [node geometry](/reference/shapes-geometry) to adapt the treatment.

## Make the next change

Paste the [case-specific request](/guides/start-from-gallery#daytona-dev-workspace) into your coding agent. It includes installation, the source download and a concrete edit:

> Adapt the workspace to our repository and development command. Keep process execution, tests, artifacts and a signed preview as separate operations. Retain the pale cyan ceramic surfaces and warm external modules.

Or [install the CLI](/getting-started/01-install), download the template above and run:

```bash
isotopo validate daytona-dev-workspace.yaml
isotopo render daytona-dev-workspace.yaml ./out-daytona-dev-workspace
isotopo serve daytona-dev-workspace.yaml
```

Review the SVG, save the edited source and reopen the project before exporting your final image. [Studio editing](/guides/studio) explains how to continue with the saved file.

[Explore code execution and chart results with E2B](/examples/e2b-code-lab).

[Explore all architecture cases](/gallery) · [Start from a template](/guides/start-from-gallery)