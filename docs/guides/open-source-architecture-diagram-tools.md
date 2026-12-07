---
title: "Open-source architecture diagram tools: choose a workflow"
sidebarTitle: "Choose a diagram tool"
description: "Choose a tool for editable cloud diagrams, Terraform views, agent-and-canvas editing, or isometric illustrations. Try a saved-project edit before adopting it."
---

Start with the file your team needs after the picture is finished. A Terraform-derived deployment view, a canvas you can rearrange, and an isometric illustration have different editing needs.

For an editable isometric cloud diagram, try iso-topology. For diagrams derived from Terraform, evaluate TerraVision. For a shared canvas with agent tools, look at OpenFlowKit or draw.io with drawio-skill. The table below explains what you would keep and how you would make the next change.

This guide is written by the iso-topology maintainers. Linked product documentation was checked on December 7, 2026; the worked example below was run with iso-topology. [中文](../zh/guides/open-source-architecture-diagram-tools.md).

## Start with the work, then choose the tool

| Your task | Candidate and editing workflow | What to keep and test |
|---|---|---|
| Create an isometric illustration for a README or design review | **[iso-topology](../concepts/features-and-limits.md)**: your agent uses CLI or MCP; you can refine the result in local Studio. | Save the `.isotopo.json` project and source. Reopen it after a manual edit, then ask the agent for another change. Export SVG for the document. |
| Draw the infrastructure described by Terraform | **[TerraVision](https://github.com/patrickchugh/terravision)**: Terraform-to-diagram CLI and MCP workflows for cloud diagrams. | Use a representative module with your actual network boundaries. Its setup includes Graphviz and Git; the Terraform workflow also needs Terraform. |
| Have an agent write YAML and render cloud-service diagrams locally | **[archdraw](https://github.com/No1Joon/archdraw)**: YAML-to-SVG/PNG CLI, with schema and JSON validation reports. | Keep the YAML. Test service-icon resolution, nested groups and the changed connection; the renderer itself makes no LLM calls. |
| Continue editing in draw.io | **[drawio-skill](https://github.com/Agents365-ai/drawio-skill)**: an agent skill with CLI workflows, incremental sync and an optional MCP server. | Retain the `.drawio` model. Try its documented sync workflow after a manual move; prepare the draw.io desktop CLI for its export workflow. |
| Let a person and an agent edit the same open canvas | **[OpenFlowKit](https://github.com/openflowkit/openflowkit)**: visual canvas, text inputs and live MCP editing. | Test saving and reopening the canvas, then a second agent edit. Check the supported import/export formats for your document destination. |
| Keep text diagrams directly in Markdown documentation | **[Mermaid](https://mermaid.js.org/intro/)**: text definitions rendered by the documentation host or CLI. | Keep the source with the document. Check the host's supported syntax and version before choosing a diagram type. |

For other tasks, [D2](https://d2lang.com/tour/intro/) provides a declarative graph language and CLI; [Diagrams](https://diagrams.mingrammer.com/docs/getting-started/installation) uses Python and Graphviz; [Structurizr DSL](https://docs.structurizr.com/dsl) maintains C4 models. [Excalidraw](https://github.com/excalidraw/excalidraw) is a canvas option for informal design discussions.

## Isometric illustration or movable 3D scene?

An isometric view can give a small architecture diagram depth while keeping a single reading angle. The following iso-topology example uses AWS service icons on neutral bases. Its arrows show application flow; it does not describe subnet placement.

![Isometric AWS application with ALB, ECS API and worker, SQS, RDS and ElastiCache](/assets/aws-agent/after.png)

[Open full-size SVG](/assets/aws-agent/after.svg) · [Download editable project](/assets/aws-agent/after.isotopo.json)

iso-topology exports a fixed isometric or top-down projection. Studio lets you edit the diagram; changing the drawing is separate from rotating a 3D camera.

If the presentation needs freely rotating viewpoints or animated 3D scenes, [iCraft Editor](https://github.com/gantFDT/icraft) documents those capabilities. Check its [current license](https://github.com/gantFDT/icraft/blob/main/LICENSE): it is marked proprietary and commercial, so it does not meet an open-source requirement simply because it has a public GitHub repository.

For a dense dependency map, try a flat view as well. Read the arrows and labels at the size they will occupy in the final document. The [Mermaid and isometric examples](/articles/mermaid-to-isometric-architecture-diagrams) keep components, relationships and colors comparable across both views.

## Evaluate the next edit, not only the first screenshot

Use one small change to test your shortlist:

1. Draw Client → API → Worker, with API and Worker connected to a database. Save the editable file.
2. Rename Worker to Jobs using the editing method your team will use day to day.
3. Give that saved revision to the agent. Ask it to insert a queue between API and Jobs, keeping unrelated nodes and connections.
4. Reopen the result. Check the rename, the two new connections and any manual placement you wanted to retain.
5. Export at the intended reading size, inspect the arrows, and reproduce the output from the saved files.

The [AWS walkthrough](/guides/agent-isometric-cloud-architecture) provides both project revisions, the exact source diff and the steps for trying this in iso-topology. In our Studio handoff check, the manual rename survived the CLI queue insertion, and Studio reopened the revised project with seven nodes and seven connections. The downloadable comparison keeps the Worker label in both pictures so the queue is the visible change.

Record setup effort, changes to unrelated content, editing friction and export dependencies. The [maintainer-run comparison](../agent/evaluation.md) preserves separate iso-topology, Mermaid and D2 tasks, versions and artifacts; it is a useful starting point for your own trial.

## When the starting point is code or infrastructure

If you need the drawing to reflect a repository, decide which files establish each component and connection. A tool's Terraform parser and an agent reading Terraform to author a diagram are different workflows. iso-topology's [code-to-diagram guide](./architecture-diagrams-from-code.md) uses the latter: the agent reads the evidence and authors the diagram source. Rechecking that evidence is part of the next architecture change.

For the isometric example above, start with the [AWS agent request and installation steps](/guides/agent-isometric-cloud-architecture). To try the editing workflow with a smaller application, use [the queue example](/articles/edit-architecture-diagrams-with-ai). Both leave you with a project you can keep modifying.
